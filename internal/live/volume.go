// Server-side shared-volume watcher (spec 05 watcher mechanics, realized by
// add-volume-watcher): directories mapped in volumes.yaml are watched by the
// server and ingested directly through IngestBatch — the third ingest path
// (spec 02), no CI-side tooling.
//
// Watch strategy mirrors the proven client watcher: fsnotify for immediacy
// PLUS an always-on polling pass (default 2 s) as the network-mount fallback
// — on NFS/SMB/Docker Desktop mounts inotify silently drops events, so the
// poll IS the fallback. Files batch only once their (size, mtime) signature
// has been stable for the settle window (half-written tolerance); batching
// is debounce-quiet / bounded-age / bounded-size, straight into the ingest
// pipeline (no HTTP hop) with Live=true — the same idempotent
// filename-registry semantics as every other transport.
//
// Finish detection reuses the live manager's staleness rules (spec 05):
// file activity heartbeats the testRun, a quiet volume goes stale and the
// finisher auto-finishes it with reason=timeout — exactly like a dead
// watch client. One watcher per mapping runs behind a jobs-registry lease:
// a second replica never double-watches (double-ingest is impossible by
// construction; idempotency covers a lease handover mid-write anyway).
package live

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/ops"
)

// Volume timing fallbacks for hand-built mappings (tests, embedders) —
// config.LoadDir applies the same defaults declaratively.
const (
	DefaultVolumePoll       = config.DefaultVolumePoll
	DefaultVolumeSettle     = config.DefaultVolumeSettle
	DefaultVolumeDebounce   = config.DefaultVolumeDebounce
	DefaultVolumeBatchWait  = config.DefaultVolumeBatchWait
	DefaultVolumeBatchFiles = config.DefaultVolumeBatchFiles
)

// maxVolumeFileBytes caps a single in-memory read (the HTTP transports cap
// bodies at their limits; the direct pipeline call has no such gate). A
// bigger file is skipped with a warning and an oversize metric until its
// signature changes — never silently dropped, never OOM-ing the watcher.
// A var (not a const) purely so tests can lower it instead of writing a
// quarter-gigabyte fixture.
var maxVolumeFileBytes = 256 << 20

// volumeActivityBeat is the explicit heartbeat cadence while a volume is
// actively churning but nothing flushable has settled yet (spec 05: file
// activity = heartbeat). Landed batches heartbeat immediately.
const volumeActivityBeat = 30 * time.Second

// volumeHoldRewarn is how often the unresolved-testrun_ref warning repeats
// while batches stay held: once is invisible in a log that scrolls all
// night, and one line a minute stays readable without flooding.
const volumeHoldRewarn = 60 * time.Second

// volumeTreeWalks counts full-tree walks — a test hook for walk-cadence
// assertions (the poll gate; see TestVolumeWatcherScanCadence). Production
// code never reads it.
var volumeTreeWalks atomic.Int64

// VolumeJobName is the jobs-registry job name for one mapping: the lease
// key (one active watcher per mapping per replica set) and the quarantine
// source naming (ingest.quarantine events carry it as "source").
func VolumeJobName(mapping string) string { return "volume:" + mapping }

// VolumeIngester is the ingest pipeline entry the watcher drives directly
// (no HTTP hop). *ingest.Service satisfies it.
type VolumeIngester interface {
	IngestBatch(ctx context.Context, org string, req ingest.BatchRequest) (*ingest.BatchResult, *ingest.APIError)
}

// VolumeDeps wires the supervisor into the server.
type VolumeDeps struct {
	// Registry leases the per-mapping watchers (worker role).
	Registry *ops.Registry
	// Ingest is the pipeline entry (direct call, spec 02 third path).
	Ingest VolumeIngester
	// Heartbeat is the live-manager heartbeat — the file-activity signal
	// the finisher's staleness rules feed on. Optional.
	Heartbeat func(ctx context.Context, projectID, testRunID string) error
	// Mappings returns the current volumes.yaml snapshot (hot-reloaded:
	// the config manager's Current().Dir.Volumes).
	Mappings func() []config.VolumeMapping
	// OrgOf resolves a project id to its org (add-orgs-tenancy slice 2:
	// the background watcher derives its tenancy through the project
	// chain — no principal exists here). ok=false covers both the
	// vanished project and a store failure (fail closed: the batch is
	// skipped either way). Required.
	OrgOf func(ctx context.Context, project string) (string, bool, error)
	// ReconcileInterval is the mapping diff cadence (default 5 s).
	ReconcileInterval time.Duration
	Metrics           *obs.Metrics
	Log               *slog.Logger
}

// VolumeSupervisor reconciles mappings ↔ registry jobs: new mappings get an
// ensured job (lease-claimed watcher loop), removed mappings lose theirs.
// Edited mappings need no supervisor action: the watch loop fingerprints
// its mapping and exits on change, and the registry loop re-claims the
// lease within one interval and restarts on the new settings.
type VolumeSupervisor struct {
	dep     VolumeDeps
	ctx     context.Context // Start's ctx: the parent of every ensured job loop
	mu      sync.Mutex
	ensured map[string]bool
}

// NewVolumeSupervisor builds the supervisor; Start makes it live.
func NewVolumeSupervisor(dep VolumeDeps) *VolumeSupervisor {
	if dep.Log == nil {
		dep.Log = slog.Default()
	}
	if dep.ReconcileInterval <= 0 {
		dep.ReconcileInterval = 5 * time.Second
	}
	return &VolumeSupervisor{dep: dep, ensured: map[string]bool{}}
}

// Start runs the reconcile loop until ctx is done. A no-op without a
// registry or mappings provider (no config dir → nothing to watch).
func (s *VolumeSupervisor) Start(ctx context.Context) {
	if s.dep.Registry == nil || s.dep.Mappings == nil {
		return
	}
	s.ctx = ctx
	s.reconcile()
	go func() {
		t := time.NewTicker(s.dep.ReconcileInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.reconcile()
			}
		}
	}()
}

// reconcile diffs the wanted mapping set against the ensured jobs.
func (s *VolumeSupervisor) reconcile() {
	want := map[string]bool{}
	for _, m := range s.dep.Mappings() {
		want[m.Name] = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for name := range s.ensured {
		if !want[name] {
			s.dep.Registry.RemoveJob(VolumeJobName(name))
			delete(s.ensured, name)
			s.dep.Log.Info("volume mapping removed", "mapping", name)
		}
	}
	for _, m := range s.dep.Mappings() {
		if s.ensured[m.Name] {
			continue
		}
		w := &mappingWatcher{sup: s, name: m.Name}
		if err := s.dep.Registry.EnsureJob(s.ctx, ops.Job{
			Name:       VolumeJobName(m.Name),
			Interval:   m.Poll, // reclaim cadence while another replica holds the lease
			RunOnStart: true,
			Run:        w.watch,
		}); err != nil {
			s.dep.Log.Error("volume mapping registration failed", "mapping", m.Name, "err", err.Error())
			continue
		}
		s.ensured[m.Name] = true
		s.dep.Log.Info("volume mapping watched", "mapping", m.Name, "dir", m.Dir,
			"project", m.Project, "testrun_ref", m.TestrunRef)
	}
}

// watchState is the per-run watcher state (single goroutine: the watch loop).
type watchState struct {
	last       map[string]fileSig   // last observed signature per path
	changed    map[string]time.Time // when the signature last changed
	uploaded   map[string]string    // path → uploaded signature key
	pending    []string
	pendingSet map[string]bool
	lastChange time.Time // latest change anywhere in the tree

	// lastRun remembers the last landed batch's testRun — the heartbeat
	// target for churning-but-unflushable activity.
	lastRun  struct{ project, id string }
	lastBeat time.Time

	// error backoff + throttled warnings
	retryAfter time.Time
	refWarnAt  time.Time       // last unresolved-ref warn; repeats on a ticker
	heldNoted  map[string]bool // pending files already counted as held
}

type fileSig struct {
	size int64
	mod  int64 // unix ms
}

func sigKey(s fileSig) string {
	return strconv.FormatInt(s.size, 10) + ":" + strconv.FormatInt(s.mod, 10)
}

// mappingFingerprint is the mapping's behavior-relevant fields (identity
// Name excluded — a renamed mapping is a different job, ensured/removed by
// the supervisor): the watch loop compares it every evaluation tick, and a
// change ends the run — the registry re-claims the lease after one
// interval and the next run watches with the new settings, so edits to
// volumes.yaml (project, ref, dir, timings) apply without a restart.
func mappingFingerprint(m config.VolumeMapping) string {
	return strings.Join([]string{
		m.Dir, m.Project, m.TestrunRef, m.EnvFile,
		strconv.FormatBool(m.AutoCreateProject),
		m.Poll.String(), m.Settle.String(), m.Debounce.String(),
		m.BatchWait.String(), strconv.Itoa(m.BatchFiles),
	}, "|")
}

// mappingWatcher is one mapping's watch loop, run as a jobs-registry job.
type mappingWatcher struct {
	sup  *VolumeSupervisor
	name string // mapping name (config key; options re-read every run)
}

// mapping returns the CURRENT mapping options (hot reload) — ok=false once
// the mapping left the config (the supervisor removes the job; a run
// already in flight winds down).
func (w *mappingWatcher) mapping() (config.VolumeMapping, bool) {
	if w.sup.dep.Mappings == nil {
		return config.VolumeMapping{}, false
	}
	for _, m := range w.sup.dep.Mappings() {
		if m.Name == w.name {
			return m, true
		}
	}
	return config.VolumeMapping{}, false
}

// nudge pokes the watch loop without blocking (a pending poke is enough).
func nudge(poke chan struct{}) {
	select {
	case poke <- struct{}{}:
	default:
	}
}

// watch is the job Run: it BLOCKS while it holds the lease (the registry
// heartbeat goroutine keeps the lease alive; a lost lease or shutdown
// cancels ctx), returning early when its mapping is edited — the registry
// loop then re-claims the lease and restarts on the new settings. The
// returned summary lands in the job's audit row and job.finished event.
func (w *mappingWatcher) watch(ctx context.Context) (map[string]any, error) {
	m, ok := w.mapping()
	if !ok {
		return map[string]any{"mapping": w.name, "note": "mapping removed from config; watcher idle"}, nil
	}
	log := w.sup.dep.Log
	st := &watchState{
		last: map[string]fileSig{}, changed: map[string]time.Time{},
		uploaded: map[string]string{}, pendingSet: map[string]bool{},
		heldNoted: map[string]bool{},
	}

	// fsnotify first, polling always (spec 05 hazards: network mounts
	// silently drop inotify events — the poll IS the fallback).
	poke := make(chan struct{}, 1)
	if fw, err := fsnotify.NewWatcher(); err != nil {
		log.Warn("volume: fsnotify unavailable; polling only", "mapping", w.name, "err", err.Error())
	} else {
		addDir := func(dir string) { _ = fw.Add(dir) }
		addDir(m.Dir)
		go func() {
			for {
				select {
				case <-ctx.Done():
					_ = fw.Close()
					return
				case ev, ok := <-fw.Events:
					if !ok {
						return
					}
					if ev.Has(fsnotify.Create) {
						if fi, err := os.Lstat(ev.Name); err == nil && fi.IsDir() {
							addDir(ev.Name) // recursive watch on new subdirs
						}
					}
					nudge(poke)
				case _, ok := <-fw.Errors:
					if !ok {
						return
					}
					nudge(poke) // fall back to the next poll pass
				}
			}
		}()
	}

	// Fast evaluation tick keeps flush latency tight (client-watcher math):
	// the tick ages settles and flushes batches, but it does NOT walk the
	// tree every time — full-tree walks run at the mapping's poll cadence
	// (the network-mount fallback; without the gate the 200 ms tick would
	// make poll decorative), except when fsnotify pokes one (event-driven
	// immediacy) or activity needs a settle-window stability recheck.
	eval := 200 * time.Millisecond
	if m.Debounce/2 < eval {
		eval = m.Debounce / 2
	}
	evalTick := time.NewTicker(eval)
	defer evalTick.Stop()

	// nextScan gates the walks: recheck soon after observed activity (the
	// settle window), otherwise walk at the poll cadence.
	nextScan := time.Time{}

	// Hot reload: fingerprint the mapping every tick; a change ends this
	// run (same path as a lease handover — pending files stay on the
	// volume and re-ingest idempotently under the new mapping).
	fp := mappingFingerprint(m)

	var files, batches int64
	for {
		select {
		case <-ctx.Done():
			// Pending files stay on the volume — nothing is lost; the next
			// lease holder (or this one, after a restart) re-ingests them
			// idempotently. That persistence is volume mode's advantage.
			log.Info("volume watcher stopped", "mapping", w.name, "dir", m.Dir,
				"files", files, "batches", batches, "pending", len(st.pending))
			return map[string]any{"mapping": w.name, "files": files, "batches": batches}, nil
		case <-poke:
			w.walk(m, st, &nextScan)
		case <-evalTick.C:
			if ctx.Err() != nil {
				continue
			}
			if cur, ok := w.mapping(); ok && mappingFingerprint(cur) != fp {
				log.Info("volume mapping changed; restarting watcher on the new settings",
					"mapping", w.name, "dir", m.Dir)
				return map[string]any{"mapping": w.name, "files": files, "batches": batches,
					"restart": "mapping changed"}, nil
			}
			if !time.Now().Before(nextScan) {
				w.walk(m, st, &nextScan) // settle aging: files become pending as time passes
			}
			if len(st.pending) > 0 && time.Now().After(st.retryAfter) {
				quiet := time.Since(st.lastChange) >= m.Debounce
				oldest := time.Since(st.changed[st.pending[0]]) >= m.BatchWait
				if quiet || oldest || len(st.pending) >= m.BatchFiles {
					nf, nb := w.flush(ctx, m, st)
					files += nf
					batches += nb
				}
			}
			w.activityHeartbeat(ctx, st)
		}
	}
}

// walk is one gated tree walk: scan, then schedule the next — soon after
// observed activity (a stability recheck one settle window out), at the
// poll cadence when quiet.
func (w *mappingWatcher) walk(m config.VolumeMapping, st *watchState, nextScan *time.Time) {
	prev := st.lastChange
	w.scan(m, st)
	gap := m.Poll
	if st.lastChange != prev {
		gap = m.Settle
	}
	*nextScan = time.Now().Add(gap)
}

// scan walks the mapped dir and refreshes pending state: a file becomes
// pending when its signature has been stable for the settle window and
// differs from the last uploaded signature (the client watcher's rule,
// ported server-side).
func (w *mappingWatcher) scan(m config.VolumeMapping, st *watchState) {
	volumeTreeWalks.Add(1) // test hook: walk-cadence assertions
	now := time.Now()
	seen := map[string]bool{}
	_ = filepath.WalkDir(m.Dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !d.Type().IsRegular() {
			return nil // unreadable entries: the next poll retries
		}
		rel, rerr := filepath.Rel(m.Dir, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, ".") || strings.Contains(rel, "/.") {
			return nil // dotdirs (agent scratch etc.), never results
		}
		seen[rel] = true
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		sig := fileSig{size: info.Size(), mod: info.ModTime().UnixMilli()}
		if prev, ok := st.last[rel]; !ok || prev != sig {
			st.changed[rel] = now
			st.lastChange = now
		}
		st.last[rel] = sig
		if now.Sub(st.changed[rel]) >= m.Settle && st.uploaded[rel] != sigKey(sig) && !st.pendingSet[rel] {
			st.pendingSet[rel] = true
			st.pending = append(st.pending, rel)
		}
		return nil
	})
	for rel := range st.last {
		if !seen[rel] { // deleted: drop all state
			delete(st.last, rel)
			delete(st.changed, rel)
			delete(st.uploaded, rel)
			delete(st.heldNoted, rel)
		}
	}
}

// flush drains pending files into IngestBatch (≤ batchFiles per batch,
// repeatedly while work remains). On rejection the failure-table policy
// applies per status; every landed batch heartbeats its testRun.
func (w *mappingWatcher) flush(ctx context.Context, m config.VolumeMapping, st *watchState) (files, batches int64) {
	log := w.sup.dep.Log
	ref, ok := w.resolveRef(m, st)
	if !ok {
		// Template waiting on env-file keys: HOLD the batches — they
		// unblock the moment CI writes the env file, idempotently. Held
		// files are visible, not silent: one 'held' outcome per file (once
		// per hold episode) on the files counter, and a warning that
		// repeats on a ticker instead of firing once into the night.
		for _, rel := range st.pending {
			if !st.heldNoted[rel] {
				st.heldNoted[rel] = true
				w.sup.dep.Metrics.VolumeFile(w.name, "held")
			}
		}
		if st.refWarnAt.IsZero() || time.Since(st.refWarnAt) >= volumeHoldRewarn {
			st.refWarnAt = time.Now()
			log.Warn("volume: testrun_ref keys unresolved; holding batches until the env file provides them",
				"mapping", w.name, "env_file", m.EnvFile, "dir", m.Dir, "pending", len(st.pending))
		}
		return 0, 0
	}
	st.refWarnAt = time.Time{}
	for len(st.pending) > 0 && ctx.Err() == nil {
		take := st.pending
		if len(take) > m.BatchFiles {
			take = take[:m.BatchFiles]
		}
		inputs := make([]ingest.FileInput, 0, len(take))
		sent := map[string]string{}
		for _, rel := range take {
			delete(st.pendingSet, rel)
			data, key, readable := readStable(m.Dir, rel, st)
			if !readable {
				continue // vanished or rewritten mid-flight; the next scan re-queues
			}
			if len(data) > maxVolumeFileBytes {
				st.uploaded[rel] = key // skip until it changes; never OOM the watcher
				delete(st.heldNoted, rel)
				w.sup.dep.Metrics.VolumeFile(w.name, "oversize")
				log.Error("volume: file over read cap skipped", "mapping", w.name, "file", rel,
					"size", len(data), "cap", maxVolumeFileBytes)
				continue
			}
			inputs = append(inputs, ingest.FileInput{Name: rel, Content: data})
			sent[rel] = key
		}
		st.pending = st.pending[len(take):]
		if len(inputs) == 0 {
			continue
		}
		org, ok, oerr := w.sup.dep.OrgOf(ctx, m.Project)
		if oerr != nil {
			// Store failure: fail closed — skip this pass (the watcher
			// retries on its next sweep; a blip must not guess tenancy).
			continue
		}
		if !ok {
			// Bootstrap order: with AutoCreateProject the FIRST batch is what
			// creates the project — requiring a pre-existing row here would
			// deadlock the mapping forever. Pass the empty org through;
			// IngestBatch's write-org law stamps the default org. Without
			// auto-create this stays the honest project-not-found shape.
			if !m.AutoCreateProject {
				continue
			}
			org = ""
		}
		res, aerr := w.sup.dep.Ingest.IngestBatch(ctx, org, ingest.BatchRequest{
			Project:           m.Project,
			ExternalRef:       ref,
			Live:              true, // quiet-volume timeout owns finishing (spec 05)
			Source:            VolumeJobName(w.name),
			AutoCreateProject: m.AutoCreateProject,
			Files:             inputs,
		})
		if aerr != nil {
			// Rejected attempts don't count toward the run summary's
			// `batches` (landed batches only) — they stay visible as
			// volume_batches_total{outcome=rejected} and in the log.
			w.reject(m, st, sent, aerr)
			w.sup.dep.Metrics.VolumeBatch(w.name, "rejected")
			return
		}
		batches++
		for rel, key := range sent {
			st.uploaded[rel] = key
			delete(st.heldNoted, rel) // resolved: the hold episode is over
		}
		files += int64(len(res.Files))
		for _, f := range res.Files {
			w.sup.dep.Metrics.VolumeFile(w.name, f.Status) // stored | noop | quarantined
		}
		w.sup.dep.Metrics.VolumeBatch(w.name, "ok")
		// File activity = heartbeat (spec 05): every landed batch refreshes
		// the finisher's staleness clock — and remembers the testRun for
		// the churning-but-unflushable case.
		st.lastRun.project, st.lastRun.id = m.Project, res.TestRunID
		w.beat(ctx, st, m.Project, res.TestRunID)
	}
	return files, batches
}

// reject applies the spec-02 failure table to a rejected batch. 409
// testrun-closed: the pipeline already quarantined the files server-side
// (source-named) — mark them consumed so an idle volume does not re-send
// and re-quarantine the same versions forever; a rewritten file is a new
// signature and quarantines as its own version, as always. Anything else
// (unknown project with auto-create off, disk full, …): keep the files
// pending and back off — later passes retry, and a config/ops fix
// unblocks them without data loss.
func (w *mappingWatcher) reject(m config.VolumeMapping, st *watchState, sent map[string]string, aerr *ingest.APIError) {
	log := w.sup.dep.Log
	if aerr.Status == 409 {
		// The uploaded map is in-process only: a restart (or lease handover)
		// re-sends each file once and the pipeline re-quarantines it
		// server-side, idempotently — bounded at one re-send per file per
		// process, and accepted: a viewer-facing concern, not data loss.
		for rel, key := range sent {
			st.uploaded[rel] = key
		}
		for range sent {
			w.sup.dep.Metrics.VolumeFile(w.name, ingest.OutcomeQuarantined)
		}
		log.Warn("volume: batch rejected (testrun closed); files quarantined server-side",
			"mapping", w.name, "project", m.Project, "detail", aerr.Message)
		return
	}
	st.retryAfter = time.Now().Add(2 * time.Second)
	log.Error("volume: batch rejected; holding pending files and retrying",
		"mapping", w.name, "project", m.Project,
		"status", aerr.Status, "code", aerr.Code, "detail", aerr.Message, "guidance", aerr.Guidance)
}

// readStable reads a file only while its signature still matches the
// settled one — a rewrite racing the read leaves the file for the next scan.
func readStable(root, rel string, st *watchState) ([]byte, string, bool) {
	p := filepath.Join(root, filepath.FromSlash(rel))
	fi, err := os.Stat(p)
	if err != nil {
		return nil, "", false
	}
	sig := fileSig{size: fi.Size(), mod: fi.ModTime().UnixMilli()}
	if st.last[rel] != sig {
		return nil, "", false
	}
	data, err := os.ReadFile(p) //nolint:gosec // G304: root is the volume mapping's directory (m.Dir, the operator's volumes.yaml) and rel a relative path of the watcher's own WalkDir over that directory (filepath.Rel of the walked path); the operator's configuration, never a network input (fix-lint-gosec, R-LG-4)
	if err != nil {
		return nil, "", false
	}
	return data, sigKey(sig), true
}

// refKey matches one {KEY} placeholder in a testrun_ref template.
var refKey = regexp.MustCompile(`\{[A-Za-z_][A-Za-z0-9_]*\}`)

// resolveRef expands {KEY} placeholders from the env file inside the
// watched dir (spec 05: "ref from env file in dir" — allure's
// environment.properties by default). Static refs resolve immediately;
// unresolved keys hold the batches (see flush).
func (w *mappingWatcher) resolveRef(m config.VolumeMapping, st *watchState) (string, bool) {
	if !strings.Contains(m.TestrunRef, "{") {
		return m.TestrunRef, true
	}
	env := readEnvFile(filepath.Join(m.Dir, m.EnvFile))
	missing := false
	out := refKey.ReplaceAllStringFunc(m.TestrunRef, func(k string) string {
		// A present-but-EMPTY value counts as missing: an unwritten key
		// must keep holding the batches rather than template an empty slot
		// into the ref (a "nightly#" ref would silently split history).
		if v, ok := env[strings.Trim(k, "{}")]; ok && v != "" {
			return v
		}
		missing = true
		return k
	})
	if missing {
		return "", false
	}
	return out, true
}

// readEnvFile parses a KEY=VALUE properties file (comments with # or !,
// first = splits; empty/missing file → nil).
func readEnvFile(path string) map[string]string {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the operator's configuration: the volume mapping's dir joined with its env_file (volumes.yaml), read for the testrun_ref placeholders (fix-lint-gosec, R-LG-4)
	if err != nil {
		return nil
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
	return out
}

// activityHeartbeat beats while the volume churns but nothing has flushed
// (spec 05: file activity = heartbeat — the finisher's staleness clock
// must not run out mid-CI just because results settle slowly).
func (w *mappingWatcher) activityHeartbeat(ctx context.Context, st *watchState) {
	if st.lastRun.id == "" || time.Since(st.lastBeat) < volumeActivityBeat {
		return
	}
	if time.Since(st.lastChange) > volumeActivityBeat {
		return // genuinely quiet: let the staleness rules do their job
	}
	w.beat(ctx, st, st.lastRun.project, st.lastRun.id)
}

// beat sends one heartbeat; a non-live testRun (409) is the normal
// quiet-volume-after-timeout case, not an error worth logging.
func (w *mappingWatcher) beat(ctx context.Context, st *watchState, project, testRunID string) {
	st.lastBeat = time.Now()
	if w.sup.dep.Heartbeat == nil || testRunID == "" {
		return
	}
	if err := w.sup.dep.Heartbeat(ctx, project, testRunID); err != nil {
		var ae *ingest.APIError
		if errors.As(err, &ae) && ae.Status == 409 {
			return // finished testRun: nothing to keep alive
		}
		w.sup.dep.Log.Debug("volume: heartbeat failed", "mapping", w.name, "err", err.Error())
	}
}
