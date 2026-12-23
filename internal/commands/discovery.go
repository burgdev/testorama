// discovery.go — the zero-config half of the run/watch/upload family
// (change add-run-autodiscovery): project autodiscovery (flag > env >
// [cli] settings > git repo name > cwd basename), the results-dir
// discovery walker for `testo run` without -d, and the [cli] env-file
// (KEY=VALUE properties + {KEY} refs in ref/title templates —
// volume-watcher parity semantics).
package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/config/cfgfile"
)

// Discovery timing (spec: ~1s cadence, ≤60s walk budget).
const (
	// discoveryTick is the walk cadence while hunting for a results dir.
	discoveryTick = time.Second
	// discoveryBudget bounds the WHOLE discovery (first walk to last):
	// an adapter that has not written a single fresh result file within
	// a minute of the run starting will not latch (pin with -d).
	discoveryBudget = 60 * time.Second
	// discoveryPostExit is the post-exit grace: adapters that flush
	// their whole results dir when the process exits (or scripts that
	// copy results after the suite) still latch; a run that produced
	// nothing fails after this window instead of holding CI for the
	// full budget.
	discoveryPostExit = 10 * time.Second
	// discoveryMaxStale caps how many stale candidates the failure
	// message lists (beyond that: "+N more").
	discoveryMaxStale = 5
)

// discoverySkipDir are the directory names the walk never descends into
// (spec: .git/, node_modules/, vendor/, target/, .venv/ — hidden dirs in
// general are NOT skipped: .allure-results is a hidden dir and is a
// first-class latch candidate).
var discoverySkipDir = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "target": true, ".venv": true,
}

// slugify lowercases s and rewrites every character outside [a-z0-9-]
// with a dash — the project-id shape (keeps ids valid server-side, and
// matches the [cli].project validation pattern in internal/config).
// Slugify normalizes a repo/dir name into a project-id slug (lowercase
// letters, digits, dashes). Exported for the e2e tests that assert the
// git-fallback discovery.
func Slugify(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

// gitToplevelName returns the basename of the git repository containing
// the working directory ("" and false outside a repo or without git —
// discovery then falls through to the cwd basename).
func gitToplevelName() (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", false
	}
	top := strings.TrimSpace(string(out))
	if top == "" {
		return "", false
	}
	return filepath.Base(top), true
}

// Project resolution sources, most specific first. The string rides the
// "project" progress event / Meta notice so the output always names the
// discovered project and where it came from.
const (
	projectSourceFlag = "flag or env"  // -p / TESTORAMA_PROJECT
	projectSourceCLI  = "cli settings" // [cli].project in testorama.toml
	projectSourceGit  = "git repo name"
	projectSourceCWD  = "cwd name"
)

// resolveProjectID resolves the project id for the run/watch/upload
// family: explicit (-p flag, whose default already carries
// TESTORAMA_PROJECT) > [cli].project > git repo name (slugified) > cwd
// basename (slugified). allowGuess=false (upload) turns the git/cwd
// fallbacks into an error asking for --project — an accidental project
// id on a one-shot upload is worse than a required flag; --project-
// re-enables the guess.
func resolveProjectID(explicit string, cs *cfgfile.ClientSettings, allowGuess bool) (id, source string, err error) {
	if explicit != "" {
		return explicit, projectSourceFlag, nil
	}
	if cs != nil && cs.Project != "" {
		return cs.Project, projectSourceCLI, nil
	}
	if name, ok := gitToplevelName(); ok {
		if !allowGuess {
			return "", "", fmt.Errorf(
				"refusing to guess the project from the git repo %q — pass --project (or --project- to accept the discovered id %q)",
				name, Slugify(name))
		}
		return Slugify(name), projectSourceGit, nil
	}
	wd, werr := os.Getwd()
	if werr != nil || wd == "/" || wd == "" {
		return "", "", fmt.Errorf("no project given (--project, TESTORAMA_PROJECT or [cli] project) and the cwd name is unusable")
	}
	if !allowGuess {
		return "", "", fmt.Errorf(
			"refusing to guess the project from the directory name %q — pass --project (or --project- to accept the discovered id %q)",
			filepath.Base(wd), Slugify(filepath.Base(wd)))
	}
	return Slugify(filepath.Base(wd)), projectSourceCWD, nil
}

// resolveClientAPIURL resolves the server URL: flag (default carries
// TESTORAMA_API_URL) > [cli].api_url > the stored login credential
// (openspec add-cli-login — `testo login` pins URL + token together).
// Empty after all three → a usage error naming every source.
func resolveClientAPIURL(explicit string, cs *cfgfile.ClientSettings) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	if cs != nil && cs.APIURL != "" {
		return cs.APIURL, nil
	}
	u, note := StoredAPIURL("")
	WarnStoredLogin(note) // a corrupt store is not "logged out" — say so
	if u != "" {
		return u, nil
	}
	return "", fmt.Errorf("--api-url is required (flag, env TESTORAMA_API_URL, [cli] api_url in testorama.toml, or `testo login`)")
}

// --- [cli] env file ---------------------------------------------------------

// envRefKey matches one {KEY} placeholder in a ref/title template (the
// same shape the volume watcher's testrun_ref templates use).
var envRefKey = regexp.MustCompile(`\{[A-Za-z_][A-Za-z0-9_]*\}`)

// readEnvPropsFile parses a KEY=VALUE properties file with volume-watcher
// parity: one pair per line, comments with # or !, first = splits, both
// sides trimmed, empty keys skipped; empty/missing file → nil, no error.
// A present-but-unreadable file IS an error (silent property loss is
// worse than a loud failure).
func readEnvPropsFile(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the user's own path: the env file given as --env-file or [cli] env_file (fix-lint-gosec, R-LG-4)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("env file %s: %w", path, err)
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		if k, v, found := strings.Cut(line, "="); found {
			if k = strings.TrimSpace(k); k != "" {
				out[k] = strings.TrimSpace(v)
			}
		}
	}
	return out, nil
}

// expandEnvTemplate substitutes {KEY} placeholders from env (parity: a
// present-but-EMPTY value counts as missing — an unwritten key must not
// silently template an empty slot into a ref). Missing keys stay literal
// and are returned so the caller can warn.
func expandEnvTemplate(tmpl string, env map[string]string) (string, []string) {
	if tmpl == "" || env == nil || !strings.Contains(tmpl, "{") {
		return tmpl, nil
	}
	var missing []string
	out := envRefKey.ReplaceAllStringFunc(tmpl, func(k string) string {
		if v, ok := env[strings.Trim(k, "{}")]; ok && v != "" {
			return v
		}
		missing = append(missing, strings.Trim(k, "{}"))
		return k
	})
	return out, missing
}

// --- results-dir discovery (testo run without -d) ----------------------------

// isDiscoveryFile reports whether a file name matches the ingest patterns
// the discovery walker hunts for (*-result.json, *-container.json,
// *-attachment.*) — the adapter's announcement that "this dir receives
// allure output". The container pattern (openspec add-allure2-container-
// ingest, the cli delta): a directory that received only containers so
// far latches as the results dir — the adapter writes a test's container
// as its fixtures run, before the result file.
func isDiscoveryFile(name string) bool {
	for _, pattern := range discoveryPatterns {
		if ok, err := filepath.Match(pattern, name); err == nil && ok {
			return true
		}
	}
	return false
}

// discoveryPatterns are the file names the discovery walker latches on.
var discoveryPatterns = []string{"*-result.json", "*-container.json", "*-attachment.*"}

// dirSignal is one walked directory's discovery snapshot.
type dirSignal struct {
	dir      string // absolute path
	fresh    int    // matching files with mtime ≥ start
	hasMatch bool   // any matching file at all (fresh or stale)
}

// discoverySnapshot walks root (any depth below it, skipping
// discoverySkipDir but NOT hidden dirs) and reports every directory
// holding at least one file matching the ingest patterns, split into
// fresh (mtime ≥ start) and stale counts. The root itself is never a
// candidate — the results dir must be a SUBdirectory (pin -d . to make
// the working directory itself the results dir).
func discoverySnapshot(root string, start time.Time) (fresh, stale []dirSignal) {
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // unreadable entries: the next tick retries
		}
		if !d.IsDir() {
			return nil
		}
		if p != root && discoverySkipDir[d.Name()] {
			return filepath.SkipDir
		}
		if p == root {
			return nil
		}
		ents, rerr := os.ReadDir(p)
		if rerr != nil {
			return nil
		}
		var sig dirSignal
		sig.dir = p
		for _, e := range ents {
			if !e.Type().IsRegular() || !isDiscoveryFile(e.Name()) {
				continue
			}
			info, ierr := e.Info()
			if ierr != nil {
				continue
			}
			sig.hasMatch = true
			if !info.ModTime().Before(start) {
				sig.fresh++
			}
		}
		if sig.hasMatch {
			if sig.fresh > 0 {
				fresh = append(fresh, sig)
			} else {
				stale = append(stale, sig)
			}
		}
		return nil
	})
	return fresh, stale
}

// rankDiscoveryCandidates orders fresh candidates best-first: most fresh
// matching files wins, ties go to the shallowest path, remaining ties to
// the lexicographically smaller path (determinism).
func rankDiscoveryCandidates(root string, cands []dirSignal) {
	depth := func(p string) int { return strings.Count(strings.TrimPrefix(p, root), string(filepath.Separator)) }
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].fresh != cands[j].fresh {
			return cands[i].fresh > cands[j].fresh
		}
		di, dj := depth(cands[i].dir), depth(cands[j].dir)
		if di != dj {
			return di < dj
		}
		return cands[i].dir < cands[j].dir
	})
}

// resultsDiscovery drives the results-dir hunt: one bounded walker
// goroutine ticking at discoveryTick until latch/stop/budget. After a
// latch it keeps walking (same budget) solely to notice a SECOND
// directory receiving fresh files — the "use -d to pin" notice.
type resultsDiscovery struct {
	root  string
	start time.Time
	tick  time.Duration
	pg    *progress // nil in tests: no events

	latchCh chan string

	mu       sync.Mutex
	latched  string
	staleMap map[string]bool
	second   string
	noticed  bool
	stopped  bool
	stopCh   chan struct{}
	doneCh   chan struct{}
}

// startResultsDiscovery starts the walker goroutine. start is the
// freshness gate (the run's start); files older than it never count.
func startResultsDiscovery(root string, start time.Time, pg *progress) *resultsDiscovery {
	d := &resultsDiscovery{
		root: root, start: start, tick: discoveryTick, pg: pg,
		latchCh:  make(chan string, 1),
		staleMap: map[string]bool{},
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
	go d.run()
	return d
}

// run is the walker loop: tick, snapshot, latch the best fresh
// candidate, remember stale ones, notice a second candidate after the
// latch. Exits on stop or budget expiry.
func (d *resultsDiscovery) run() {
	defer close(d.doneCh)
	deadline := d.start.Add(discoveryBudget)
	for {
		fresh, stale := discoverySnapshot(d.root, d.start)
		d.mu.Lock()
		for _, s := range stale {
			d.staleMap[s.dir] = true
		}
		latched := d.latched
		d.mu.Unlock()
		if len(fresh) > 0 {
			rankDiscoveryCandidates(d.root, fresh)
			best := fresh[0].dir
			if latched == "" {
				d.mu.Lock()
				d.latched = best
				d.mu.Unlock()
				d.event("discovery", "dir", best, "freshFiles", fresh[0].fresh,
					"message", "results dir discovered: "+best)
				select {
				case d.latchCh <- best:
				default:
				}
			} else if best != latched && !d.noticed {
				d.mu.Lock()
				d.second, d.noticed = best, true
				d.mu.Unlock()
				d.event("notice", "dir", best,
					"message", "second results dir receiving files: "+best+" — use -d to pin one")
			}
		}
		// Sleep a tick, or wake early on stop. Budget expiry ends ALL
		// discovery activity (the latch channel simply never fires).
		if time.Now().Add(d.tick).After(deadline) {
			return
		}
		select {
		case <-d.stopCh:
			return
		case <-time.After(d.tick):
		}
	}
}

// event emits a progress line when a progress sink was given.
func (d *resultsDiscovery) event(name string, kv ...any) {
	if d.pg != nil {
		d.pg.event(name, kv...)
	}
}

// awaitLatch waits up to the given window for a latch, also waking early
// on stop. ok=false means nothing latched in the window.
func (d *resultsDiscovery) awaitLatch(window time.Duration) (string, bool) {
	select {
	case dir := <-d.latchCh:
		return dir, true
	case <-time.After(window):
		return "", false
	}
}

// stop halts the walker and waits for it.
func (d *resultsDiscovery) stop() {
	d.mu.Lock()
	if d.stopped {
		d.mu.Unlock()
		<-d.doneCh
		return
	}
	d.stopped = true
	d.mu.Unlock()
	close(d.stopCh)
	<-d.doneCh
}

// staleCandidates returns the sorted dirs that held matching files but
// never a fresh one (the actionable "these looked like results dirs"
// list for the failure message).
func (d *resultsDiscovery) staleCandidates() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]string, 0, len(d.staleMap))
	for dir := range d.staleMap {
		out = append(out, dir)
	}
	sort.Strings(out)
	return out
}

// failureMessage builds the nothing-discovered error: names the
// discovery root, the window, and the stale candidates found (an
// actionable error, never a silent empty run).
func (d *resultsDiscovery) failureMessage() error {
	var msg strings.Builder
	fmt.Fprintf(&msg, "testo run: no results directory discovered under %s (walked every ~%s for ≤%s looking for fresh *-result.json / *-container.json / *-attachment.* files)",
		d.root, d.tick, discoveryBudget)
	stale := d.staleCandidates()
	if len(stale) > 0 {
		if len(stale) > discoveryMaxStale {
			fmt.Fprintf(&msg, " — stale candidates (no fresh files this run): %s (+%d more)",
				strings.Join(stale[:discoveryMaxStale], ", "), len(stale)-discoveryMaxStale)
		} else {
			msg.WriteString(" — stale candidates (no fresh files this run): " + strings.Join(stale, ", "))
		}
	}
	msg.WriteString("; pass -d DIR to pin the results directory")
	return errors.New(msg.String())
}

// resolveDiscoveryRoot absolutizes the [cli] discovery_root (default:
// the working directory). A root that does not exist YET is fine — the
// wrapped command may create it mid-run (the canonical case IS
// discovery_root = "build" on a fresh checkout); the walker retries on
// every tick, and a root that never appears simply produces the
// nothing-found failure naming it.
func resolveDiscoveryRoot(cs *cfgfile.ClientSettings) (string, error) {
	raw := ""
	if cs != nil {
		raw = cs.DiscoveryRoot
	}
	if raw == "" {
		raw = "."
	}
	return filepath.Abs(raw)
}

// loadClientEnvProps loads the [cli] env_file when configured. Missing
// file is a warning (properties simply don't ride; templates keep their
// literal placeholders); unreadable is an error. Returns nil props when
// nothing applies.
func loadClientEnvProps(cs *cfgfile.ClientSettings, warn func(format string, a ...any)) (map[string]string, string) {
	if cs == nil || cs.EnvFile == "" {
		return nil, ""
	}
	props, err := readEnvPropsFile(cs.EnvFile)
	if err != nil {
		warn("env file %s unreadable: %v", cs.EnvFile, err)
		return nil, cs.EnvFile
	}
	if props == nil {
		warn("env file %s not found — properties skipped, {KEY} refs in ref/title stay literal", cs.EnvFile)
		return nil, cs.EnvFile
	}
	return props, cs.EnvFile
}

// clientEnvPropsLine renders env-file entries as environment.properties
// lines (sorted, deterministic).
func clientEnvPropsLine(props map[string]string) []string {
	if len(props) == 0 {
		return nil
	}
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		lines = append(lines, k+"="+props[k])
	}
	return lines
}
