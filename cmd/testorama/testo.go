// testo — the CLI's human lane over the public v1 API (task 2b): the
// test group (test runs/cases/results + properties), the defect and
// triage groups, the set group (settings surface) and `testo run`
// (run.go). Every command honors --json (the API's own schema, passed
// through verbatim — zero re-encoding, zero drift) and degrades fully
// outside a TTY (see internal/cli). Common connection flags mirror
// watch/upload: --api-url, --project, --api-key with TESTORAMA_* env
// fallbacks.
//
// testoCmd below is the LEGACY dispatch (change add-cli-restructure): the
// old flat spellings (testruns, testrun, cases, case, defects, mute,
// unmute, triage, properties) and the old `testo` group dispatch here,
// hidden from help but byte-compatible for scripts.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/spf13/pflag"
)

func testoCmd(args []string) error {
	if len(args) == 0 {
		return usageErr("testo: need a subcommand (run | testruns | testrun | testcases | case | defects | mute | unmute | triage | properties)")
	}
	sub, rest := args[0], args[1:]
	var err error
	switch sub {
	case "run":
		err = testoRunCmd(rest)
	case "testruns":
		err = testoTestRunsCmd(rest)
	case "testrun":
		err = testoTestRunCmd(rest)
	case "testcases":
		err = testoCasesCmd(rest)
	case "case", "testcase":
		err = testoCaseCmd(rest)
	case "defects":
		err = testoDefectsCmd(rest)
	case "mute":
		err = testoMuteCmd(rest)
	case "unmute":
		err = testoUnmuteCmd(rest)
	case "triage":
		err = testoTriageCmd(rest)
	case "properties":
		err = testoPropertiesCmd(rest)
	default:
		return usageErr("testo: unknown subcommand %q", sub)
	}
	return err
}

// testoEnv carries the shared connection flags + UI for one testo command.
type testoEnv struct {
	apiURL  string
	project string
	apiKey  string
	timeout time.Duration
	jsonOut bool
	ui      *cli.UI
	cl      *client
}

// testoCommon registers the shared flags on fs and resolves them after
// parse. Every family member accepts the same connection surface. The
// short forms are the curated table (change add-cli-restructure): -a
// --api-url, -p --project, -k --api-key, -j --json — identical letters on
// every command that talks to the API (run/watch/upload included).
func testoCommon(fs *pflag.FlagSet, env *testoEnv) *cli.UI {
	fs.StringVarP(&env.apiURL, "api-url", "a", os.Getenv("TESTORAMA_API_URL"),
		"server base URL (env TESTORAMA_API_URL)")
	fs.StringVarP(&env.project, "project", "p", os.Getenv("TESTORAMA_PROJECT"),
		"project id (env TESTORAMA_PROJECT)")
	fs.StringVarP(&env.apiKey, "api-key", "k", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY); unset for auth mode none")
	fs.DurationVar(&env.timeout, "timeout", 30*time.Second, "per-request HTTP timeout")
	fs.BoolVarP(&env.jsonOut, "json", "j", false, "machine output: the API's own JSON, verbatim")
	env.ui = cli.New(os.Stdout)
	return env.ui
}

// finish validates the connection flags and builds the client.
func (e *testoEnv) finish() error {
	if e.apiURL == "" || e.project == "" {
		return usageErr("testo: --api-url and --project are required")
	}
	e.cl = newClient(e.apiURL, e.apiKey, e.timeout)
	return nil
}

// get fetches path; with raw=true it returns the response bytes for
// --json passthrough, otherwise it decodes into out.
func (e *testoEnv) get(ctx context.Context, path string, out any, raw bool) ([]byte, error) {
	if raw {
		return e.cl.CallRaw(ctx, "GET", path, "", nil, nil)
	}
	if err := e.cl.Call(ctx, "GET", path, "", nil, out, nil); err != nil {
		return nil, err
	}
	return nil, nil
}

// reorderPositionals lets positionals come first ("test runs l7f --json"
// parses like "test runs --json l7f"): known flags and their values move
// ahead of positionals; positionals keep their relative order (critical
// for "testo run -- <command...>" and for command arguments after the
// first positional). Unknown dash-tokens are positionals (they belong to
// the wrapped command, not to us). pflag-aware: long names, shorthands
// (-j, -fvalue, -f value, -f=value) and combined bool shorthands all
// count as known flags; bool-ness reads NoOptDefVal, pflag's marker.
//
// The `--` terminator is PRESERVED in the output, anchored after the
// moved flags: pflag stops flag parsing at it, so everything after is
// the wrapped command's argv, byte-identical — `run -- true --verbose`
// never parses --verbose as ours, and `run -- pytest --title x` does
// not steal our --title for the wrapper. (Dropping the token — an early
// bug — let pflag's interspersed parser eat the child's flags.)
func reorderPositionals(fs *pflag.FlagSet, args []string) []string {
	lookup := func(name string) bool {
		if fs.Lookup(name) != nil {
			return true
		}
		return len(name) == 1 && fs.ShorthandLookup(name) != nil
	}
	boolFlag := func(name string) bool {
		f := fs.Lookup(name)
		if f == nil {
			f = fs.ShorthandLookup(name)
		}
		return f != nil && f.NoOptDefVal != ""
	}
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			// keep the terminator: flags already moved ahead of it, so it
			// still lands after ours and before the child's argv
			pos = append(pos, "--")
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "--") && a != "---" {
			name := strings.TrimPrefix(a, "--")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				name = name[:eq]
			}
			if lookup(name) {
				flags = append(flags, a)
				// known non-bool flag with a separate value: the value
				// rides along (never mistaken for a positional)
				if !strings.Contains(a, "=") && !boolFlag(name) && i+1 < len(args) {
					i++
					flags = append(flags, args[i])
				}
				continue
			}
		} else if strings.HasPrefix(a, "-") && a != "-" && len(a) > 1 {
			// shorthand cluster: known when the FIRST letter is a known
			// shorthand (pflag consumes the cluster as flag + inline value)
			name := strings.TrimPrefix(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				name = name[:eq]
			}
			if lookup(name[:1]) {
				flags = append(flags, a)
				// separate value only when the cluster is a lone shorthand
				// of a non-bool flag (-f x, not -fx / -f=x)
				if len(name) == 1 && !strings.Contains(a, "=") && !boolFlag(name) && i+1 < len(args) {
					i++
					flags = append(flags, args[i])
				}
				continue
			}
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

// writeRaw prints --json output verbatim (one newline-terminated document).
func (e *testoEnv) writeRaw(data []byte) {
	w := e.ui.Writer()
	_, _ = w.Write(data)
	if len(data) > 0 && data[len(data)-1] != '\n' {
		fmt.Fprintln(w)
	}
}

// pathOf builds /api/v1/projects/{project}/<suffix> with query params.
func (e *testoEnv) pathOf(suffix string, q url.Values) string {
	path := "/api/v1/projects/" + url.PathEscape(e.project) + suffix
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	return path
}

// --- shared wire views (TTY rendering only; --json uses the raw bytes) ---

type pageInfo struct {
	Total  int64 `json:"total"`
	Limit  int64 `json:"limit"`
	Offset int64 `json:"offset"`
}

type testRunFull struct {
	ID           string `json:"id"`
	ProjectID    string `json:"projectId"`
	ExternalRef  string `json:"externalRef"`
	Title        string `json:"title"`
	Lifecycle    string `json:"lifecycle"`
	Verdict      string `json:"verdict"`
	Counts       counts `json:"counters"`
	CreatedAt    int64  `json:"createdAt"`
	StartedAt    int64  `json:"startedAt"`
	EndedAt      int64  `json:"endedAt"`
	FinishedAt   int64  `json:"finishedAt"`
	FinishReason string `json:"finishReason"`
	// detail extras
	Properties map[string]string `json:"properties"`
	ReportRef  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"reportRef"`
}

type testRunList struct {
	Data []testRunFull `json:"data"`
	Page pageInfo      `json:"page"`
}

type caseSummary struct {
	ID        string `json:"id"`
	StableKey string `json:"stableKey"`
	KeyKind   string `json:"keyKind"`
	Name      string `json:"name"`
	FullName  string `json:"fullName"`
	FirstSeen int64  `json:"firstSeen"`
	LastSeen  int64  `json:"lastSeen"`
	Status    string `json:"currentStatus"`
	Runs      int64  `json:"runs"`
	Flaky     bool   `json:"flaky"`
	Muted     bool   `json:"muted"`
	P50       int64  `json:"durationP50"`
	P95       int64  `json:"durationP95"`
}

type caseList struct {
	Data []caseSummary `json:"data"`
	Page pageInfo      `json:"page"`
}

type resultItem struct {
	ID        string `json:"id"`
	CaseID    string `json:"caseId"`
	Name      string `json:"name"`
	FullName  string `json:"fullName"`
	Status    string `json:"status"`
	Stage     string `json:"stage"`
	Duration  int64  `json:"duration"`
	StartMs   int64  `json:"startMs"`
	Flaky     bool   `json:"flaky"`
	RetryOf   string `json:"retryOf"`
	Latest    bool   `json:"isLatest"`
	Message   string `json:"message"`
	TestRunID string `json:"testrunId"`
}

type resultList struct {
	Data []resultItem `json:"data"`
	Page pageInfo     `json:"page"`
}

type defectView struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	State            string `json:"state"`
	Category         string `json:"category"`
	CaseCount        int64  `json:"caseCount"`
	Occurrences      int64  `json:"occurrences"`
	CreatedAt        int64  `json:"createdAt"`
	LastOccurrenceAt int64  `json:"lastOccurrenceAt"`
	Message          string `json:"message"`
	Fingerprint      string `json:"fingerprint"`
}

type defectList struct {
	Data []defectView `json:"data"`
	Page pageInfo     `json:"page"`
}

type muteView struct {
	ID        string `json:"id"`
	CaseID    string `json:"caseId"`
	CaseName  string `json:"caseName"`
	Reason    string `json:"reason"`
	Scope     string `json:"scope"`
	Until     int64  `json:"until"`
	CreatedAt int64  `json:"createdAt"`
	CreatedBy string `json:"createdBy"`
	DefectID  string `json:"defectId"`
}

type muteList struct {
	Data []muteView `json:"data"`
	Page pageInfo   `json:"page"`
}

type suggestionView struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	State         string `json:"state"`
	Category      string `json:"category"`
	CaseID        string `json:"caseId"`
	DefectID      string `json:"defectId"`
	Fingerprint   string `json:"fingerprint"`
	ResultID      string `json:"resultId"`
	SampleStatus  string `json:"sampleStatus"`
	SampleMessage string `json:"sampleMessage"`
	Occurrences   int64  `json:"occurrences"`
	FirstSeenAt   int64  `json:"firstSeenAt"`
	LastSeenAt    int64  `json:"lastSeenAt"`
}

type suggestionList struct {
	Data []suggestionView `json:"data"`
	Page pageInfo         `json:"page"`
}

type propertyItem struct {
	Key       string `json:"key"`
	Distinct  int64  `json:"distinct"`
	TestRuns  int64  `json:"testruns"`
	TopValues []struct {
		Value string `json:"value"`
		Count int64  `json:"count"`
	} `json:"topValues"`
}

type propertyList struct {
	Data []propertyItem `json:"data"`
}

// --- small rendering helpers ---------------------------------------------

// fmtAgo renders epoch-ms timestamps as short relative ages for tables.
func fmtAgo(ms int64) string {
	if ms <= 0 {
		return "—"
	}
	d := time.Since(time.UnixMilli(ms))
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

// fmtDur renders milliseconds for humans (1.2s, 3m05s).
func fmtDur(ms int64) string {
	if ms <= 0 {
		return "—"
	}
	if ms < 1000 {
		return strconv.FormatInt(ms, 10) + "ms"
	}
	d := time.Duration(ms) * time.Millisecond
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// truncate shortens s for table cells.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
}

// countsCell renders counters as one compact table cell.
func (e *testoEnv) countsCell(c counts) string {
	return fmt.Sprintf("%d/%d/%d/%d/%d", c.Passed, c.Failed, c.Broken, c.Skipped, c.Total)
}

// rsqlValue quotes a value when the RSQL grammar requires it (whitespace or
// any operator/paren character).
func rsqlValue(s string) string {
	if s == "" {
		return "''"
	}
	if strings.ContainsAny(s, `"'"(),;=!<>\t `) {
		return "'" + strings.ReplaceAll(s, "'", `\'`) + "'"
	}
	return s
}

// andFilter joins RSQL fragments with ';' (AND).
func andFilter(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, ";")
}

// parseWindow accepts a plain Go duration or the N<d/h/w> shorthand
// people actually type for --window/--until (e.g. 30d, 7d, 90m, 2w).
func parseWindow(s string) (time.Duration, error) {
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}
	if d, err := time.ParseDuration(s); err == nil {
		return d, nil
	}
	unit := s[len(s)-1]
	n, err := strconv.ParseInt(strings.TrimSpace(s[:len(s)-1]), 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("not a duration: %q (try 30d, 12h, 45m)", s)
	}
	switch unit {
	case 'd':
		return time.Duration(n) * 24 * time.Hour, nil
	case 'w':
		return time.Duration(n) * 7 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("unknown unit %q in %q (d, w, h, m, s)", unit, s)
	}
}

// resolveCase turns a user-supplied name (name, full name, stable key or
// raw id) into the API case id via successive RSQL lookups.
func (e *testoEnv) resolveCase(ctx context.Context, name string) (caseSummary, error) {
	for _, field := range []string{"name", "full_name", "stable_key", "id"} {
		var list caseList
		q := url.Values{}
		q.Set("filter", field+"=="+rsqlValue(name))
		q.Set("limit", "5")
		if err := e.cl.Call(ctx, "GET", e.pathOf("/testcases", q), "", nil, &list, nil); err != nil {
			return caseSummary{}, err
		}
		if len(list.Data) == 1 {
			return list.Data[0], nil
		}
		if len(list.Data) > 1 {
			// Ambiguous: list the candidates so the user can disambiguate
			// with the full name or stable key.
			var names []string
			for _, c := range list.Data {
				names = append(names, c.FullName)
			}
			return caseSummary{}, fmt.Errorf("testo: %q matches %d cases (%s); use the full name or stable key",
				name, len(list.Data), strings.Join(names, ", "))
		}
	}
	return caseSummary{}, fmt.Errorf("testo: case %q not found in project %q", name, e.project)
}

// jsonEncode is the shared pretty-printer for action outputs (mute/unmute/
// triage confirm), kept minimal: one compact document per action.
func jsonEncode(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	_ = enc.Encode(v)
}
