// The test and defect group implementations (task 2b + add-cli-restructure).
// Each command: parse → fetch via client.go → --json passthrough (verbatim
// API schema) or TTY/plain rendering through internal/cli.
//
// Every subcommand's flags are registered by a small constructor
// (runsListFlags etc.) shared between the command runner and the group
// help renderer — the help can never drift from the parser.
package full

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
)

// --- test runs [list] -----------------------------------------------------

type runsListOpts struct {
	env    testoEnv
	filter string
	limit  int
}

func runsListFlags(fs *pflag.FlagSet) *runsListOpts {
	o := &runsListOpts{}
	testoCommon(fs, &o.env)
	fs.StringVarP(&o.filter, "filter", "f", "", "RSQL filter, e.g. 'verdict==failed' or 'external_ref==ci#42' or 'created=ge=<epoch-ms>'")
	fs.IntVarP(&o.limit, "limit", "l", 50, "page size")
	return o
}

// testoTestRunsCmd is the runner for `testo test runs [list]` (and the
// legacy `testruns` alias).
func testoTestRunsCmd(args []string) error {
	fs := pflag.NewFlagSet("testo test runs list", pflag.ContinueOnError)
	o := runsListFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama test runs [list] [flags]",
		"testorama test runs --filter 'verdict==failed' -j",
		"testorama test runs list --limit 10")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 { // stray positionals are never silently ignored
		return commands.UsageErr("testo test runs: takes no positional arguments (want one run? `testorama test runs <id>`)")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	q := url.Values{}
	if o.filter != "" {
		q.Set("filter", o.filter)
	}
	q.Set("limit", strconv.Itoa(o.limit))
	q.Set("order", "created:desc")

	var list testRunList
	raw, err := o.env.get(ctx, o.env.pathOf("/testruns", q), &list, o.env.jsonOut)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}

	ui := o.env.ui
	ui.Header("test runs", "project "+o.env.project)
	rows := make([][]string, 0, len(list.Data))
	for _, l := range list.Data {
		title := l.Title
		if title == "" {
			title = l.ExternalRef
		}
		rows = append(rows, []string{
			truncate(title, 34),
			ui.Status(l.Verdict),
			ui.Status(l.Lifecycle),
			o.env.countsCell(l.Counts),
			strconv.FormatInt(l.Counts.Flaky, 10),
			fmtAgo(l.CreatedAt),
		})
	}
	ui.Table([]string{"testrun", "verdict", "life", "p/f/b/s/t", "flaky", "age"}, rows)
	ui.Meta("%d of %d test runs (counts: passed/failed/broken/skipped/total)", len(list.Data), list.Page.Total)
	return nil
}

// pinWord is the detail's first-line pinned token (add-pin-to-cli-
// and-ui, ruling 1.8): the word alone when the run is pinned (the
// read-back road), "" otherwise — the line's own spacing stays the
// unpinned shape.
func pinWord(lv testRunFull) string {
	if lv.Pinned {
		return "   pinned"
	}
	return ""
}

// --- test runs <id> --------------------------------------------------------

type runsDetailOpts struct {
	env        testoEnv
	withResult bool
	failedOnly bool
	open       bool
}

func runsDetailFlags(fs *pflag.FlagSet) *runsDetailOpts {
	o := &runsDetailOpts{}
	testoCommon(fs, &o.env)
	fs.BoolVarP(&o.withResult, "results", "r", false, "also list the test run's results")
	fs.BoolVar(&o.failedOnly, "failed-only", false, "with --results: only failed/broken rows")
	fs.BoolVarP(&o.open, "open", "o", false, "print the report URL (and open it in a browser on a TTY)")
	return o
}

// testoTestRunCmd is the runner for `testo test runs <id>` (and the legacy
// `testrun <id>` alias).
func testoTestRunCmd(args []string) error {
	fs := pflag.NewFlagSet("testo test runs <id>", pflag.ContinueOnError)
	o := runsDetailFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama test runs <id> [--results] [--failed-only] [--open] [flags]",
		"testorama test runs l7f3 --results",
		"testorama test runs l7f3 -r --failed-only -j",
		"testorama test runs l7f3 --open")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo test runs: exactly one test run id is required")
	}
	if o.failedOnly && !o.withResult {
		return commands.UsageErr("testo test runs: --failed-only needs --results")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	id := fs.Arg(0)
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	if o.open {
		return openReportURL(ctx, o.env, id)
	}

	// The detail endpoint wraps the test run in a {"data": …} envelope.
	var detail struct {
		Data testRunFull `json:"data"`
	}
	// raw whenever --json (the composite --results path needs BOTH raw
	// documents; the typed decode only matters for the TTY render)
	raw, err := o.env.get(ctx, o.env.pathOf("/testruns/"+url.PathEscape(id), nil), &detail, o.env.jsonOut)
	if err != nil {
		return err
	}
	lv := detail.Data
	ui := o.env.ui

	if o.withResult {
		q := url.Values{}
		if o.failedOnly {
			// top-level RSQL OR (commas): the =out=(…) value form is not
			// supported by the results filter grammar
			q.Set("filter", "status==failed,status==broken")
		}
		q.Set("limit", "500")
		var results resultList
		rawResults, err := o.env.get(ctx, o.env.pathOf("/testruns/"+url.PathEscape(id)+"/results", q), &results, o.env.jsonOut)
		if err != nil {
			return err
		}
		if o.env.jsonOut {
			// stable composite schema: {"testrun": …, "results": …}, both
			// verbatim API documents. When the 500-row cap hit, the composite
			// gains truncated:true + the server's total — a caller must not
			// mistake the capped page for the full result list.
			capped := len(results.Data) == 500 || results.Page.Total > int64(len(results.Data))
			if capped {
				fmt.Fprintf(ui.Writer(), `{"testrun":%s,"results":%s,"truncated":true,"total":%d}`+"\n",
					stringOrEmpty(raw), stringOrEmpty(rawResults), results.Page.Total)
			} else {
				fmt.Fprintf(ui.Writer(), `{"testrun":%s,"results":%s}`+"\n",
					stringOrEmpty(raw), stringOrEmpty(rawResults))
			}
			return nil
		}
		ui.Header("test run "+truncate(id, 12), lv.ExternalRef)
		// the pinned word rides the first line when set (ruling 1.8: one
		// token on a line that already carries state)
		ui.Line("verdict %s  lifecycle %s  %s%s", ui.Status(lv.Verdict), ui.Status(lv.Lifecycle),
			ui.CountsLine(commands.CliCounts(lv.Counts)), pinWord(lv))
		ui.Meta("created %s · finished %s · finish_reason %s",
			fmtAgo(lv.CreatedAt), fmtAgo(lv.FinishedAt), lv.FinishReason)
		if len(lv.Properties) > 0 {
			ui.Meta("properties: %s", propsLine(lv.Properties))
		}
		rows := make([][]string, 0, len(results.Data))
		for _, r := range results.Data {
			rows = append(rows, []string{
				ui.Status(r.Status),
				truncate(r.FullName, 44),
				fmtDur(r.Duration),
				boolMark(r.Flaky),
				truncate(firstLine(r.Message), 36),
			})
		}
		ui.Table([]string{"status", "case", "dur", "flaky", "message"}, rows)
		if len(results.Data) == 500 || results.Page.Total > int64(len(results.Data)) {
			ui.Meta("%d of %d results (hit the 500-row cap — narrow with --failed-only or paginate the API)",
				len(results.Data), results.Page.Total)
		} else {
			ui.Meta("%d of %d results", len(results.Data), results.Page.Total)
		}
		return nil
	}

	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	ui.Header("test run "+truncate(id, 12), lv.ExternalRef)
	ui.Line("verdict %s   lifecycle %s%s", ui.Status(lv.Verdict), ui.Status(lv.Lifecycle), pinWord(lv))
	ui.Line("counters %s", ui.CountsLine(commands.CliCounts(lv.Counts)))
	ui.Meta("created %s · first result %s · finished %s",
		fmtAgo(lv.CreatedAt), fmtAgo(lv.StartedAt), fmtAgo(lv.FinishedAt))
	if lv.Title != "" {
		ui.Meta("title: %s", lv.Title)
	}
	if len(lv.Properties) > 0 {
		ui.Meta("properties: %s", propsLine(lv.Properties))
	}
	if lv.ReportRef.URL != "" {
		ui.Meta("report: %s", lv.ReportRef.URL)
	}
	ui.Meta("report viewer: %s", reportURL(o.env.apiURL, id))
	return nil
}

// openReportURL prints (and, on a TTY, opens) the embedded report viewer
// URL for one test run — `test report` is NOT a command; the report is a
// VIEW of a run (proposal add-cli-restructure).
//
// The opener runs on context.WithoutCancel(ctx): the browser outlives
// the command that opened it, and the request context's cancel at this
// command's return must not kill it (fix-lint-context, R-LC-4).
func openReportURL(ctx context.Context, env testoEnv, testRunID string) error {
	u := reportURL(env.apiURL, testRunID)
	fmt.Fprintln(env.ui.Writer(), u)
	if !env.ui.Styled() { // piped/CI: print only, never spawn a browser
		return nil
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(context.WithoutCancel(ctx), "open", u) //nolint:gosec // G204: the argv carries reportURL(env.apiURL, testRunID): the operator's own API URL (--api-url, TESTORAMA_API_URL, [cli] api_url, or the stored login, which testo login admits only with an http:// or https:// prefix) with the id PathEscape'd; the opener is the platform constant (fix-lint-gosec, R-LG-6)
	case "windows":
		cmd = exec.CommandContext(context.WithoutCancel(ctx), "rundll32", "url.dll,FileProtocolHandler", u) //nolint:gosec // G204: the argv carries reportURL(env.apiURL, testRunID): the operator's own API URL (--api-url, TESTORAMA_API_URL, [cli] api_url, or the stored login, which testo login admits only with an http:// or https:// prefix) with the id PathEscape'd; the opener is the platform constant (fix-lint-gosec, R-LG-6)
	default:
		cmd = exec.CommandContext(context.WithoutCancel(ctx), "xdg-open", u) //nolint:gosec // G204: the argv carries reportURL(env.apiURL, testRunID): the operator's own API URL (--api-url, TESTORAMA_API_URL, [cli] api_url, or the stored login, which testo login admits only with an http:// or https:// prefix) with the id PathEscape'd; the opener is the platform constant (fix-lint-gosec, R-LG-6)
	}
	if err := cmd.Start(); err != nil {
		env.ui.Meta("open %s yourself (no browser launcher: %v)", u, err)
		return nil
	}
	go func() { _ = cmd.Wait() }() // fire and forget: never block the CLI
	return nil
}

// reportURL builds the embedded viewer URL for one test run.
func reportURL(apiURL, testRunID string) string {
	return strings.TrimSuffix(apiURL, "/") + "/testruns/" + url.PathEscape(testRunID) + "/report/"
}

// --- test cases [list] -----------------------------------------------------

type casesListOpts struct {
	env    testoEnv
	filter string
	flaky  bool
	muted  bool
	limit  int
}

func casesListFlags(fs *pflag.FlagSet) *casesListOpts {
	o := &casesListOpts{}
	testoCommon(fs, &o.env)
	fs.StringVarP(&o.filter, "filter", "f", "", "RSQL filter, e.g. 'current_status==failed'")
	fs.BoolVar(&o.flaky, "flaky", false, "only flaky cases (flaky==true)")
	fs.BoolVar(&o.muted, "muted", false, "only muted cases (muted==true)")
	fs.IntVarP(&o.limit, "limit", "l", 50, "page size")
	return o
}

// testoCasesCmd is the runner for `testo test cases [list]` (and the
// legacy `testcases` alias).
func testoCasesCmd(args []string) error {
	fs := pflag.NewFlagSet("testo test cases list", pflag.ContinueOnError)
	o := casesListFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama test cases [list] [flags]",
		"testorama test cases --flaky",
		"testorama test cases --filter 'current_status==failed' -j")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("testo test cases: takes no positional arguments (want one case? `testorama test cases <name>`)")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	f := andFilter(o.filter, boolFrag("flaky", o.flaky), boolFrag("muted", o.muted))
	q := url.Values{}
	if f != "" {
		q.Set("filter", f)
	}
	q.Set("limit", strconv.Itoa(o.limit))

	var list caseList
	raw, err := o.env.get(ctx, o.env.pathOf("/testcases", q), &list, o.env.jsonOut)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}

	ui := o.env.ui
	ui.Header("test cases", "project "+o.env.project)
	rows := make([][]string, 0, len(list.Data))
	for _, c := range list.Data {
		name := c.FullName
		if name == "" {
			name = c.Name
		}
		rows = append(rows, []string{
			truncate(name, 48),
			ui.Status(c.Status),
			strconv.FormatInt(c.Runs, 10),
			boolMark(c.Flaky),
			boolMark(c.Muted),
			fmtDur(c.P50),
			fmtAgo(c.LastSeen),
		})
	}
	ui.Table([]string{"case", "status", "runs", "flaky", "muted", "p50", "last"}, rows)
	ui.Meta("%d of %d cases", len(list.Data), list.Page.Total)
	return nil
}

// --- test cases <name> -----------------------------------------------------

type casesDetailOpts struct {
	env     testoEnv
	history bool
	window  string
}

func casesDetailFlags(fs *pflag.FlagSet) *casesDetailOpts {
	o := &casesDetailOpts{}
	testoCommon(fs, &o.env)
	fs.BoolVar(&o.history, "history", false, "show the result history (retry chains, flakiness)")
	fs.StringVarP(&o.window, "window", "w", "30d", "history window (e.g. 30d, 12h, 2w)")
	return o
}

// testoCaseCmd is the runner for `testo test cases <name>` (and the legacy
// `case <name>` alias).
func testoCaseCmd(args []string) error {
	fs := pflag.NewFlagSet("testo test cases <name>", pflag.ContinueOnError)
	o := casesDetailFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama test cases <name> [--history] [--window 30d] [flags]",
		"testorama test cases 'acme.tests.Login' --history",
		"testorama test cases login -w 7d -j")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo test cases: exactly one case name (or stable key) is required")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	c, err := o.env.resolveCase(ctx, fs.Arg(0))
	if err != nil {
		return err
	}
	ui := o.env.ui

	if !o.history {
		if o.env.jsonOut {
			// re-fetch verbatim for --json (resolveCase decoded a typed view)
			q := url.Values{}
			q.Set("filter", "id=="+rsqlValue(c.ID))
			raw, err := o.env.get(ctx, o.env.pathOf("/testcases", q), nil, true)
			if err != nil {
				return err
			}
			o.env.writeRaw(raw)
			return nil
		}
		ui.Header(truncate(orDefault(c.FullName, c.Name), 52), "case "+c.ID)
		ui.Line("status %s   runs %d   flaky %s   muted %s",
			ui.Status(c.Status), c.Runs, boolMark(c.Flaky), boolMark(c.Muted))
		ui.Meta("p50 %s · p95 %s · first seen %s · last seen %s",
			fmtDur(c.P50), fmtDur(c.P95), fmtAgo(c.FirstSeen), fmtAgo(c.LastSeen))
		ui.Meta("stable key %s (%s)", c.StableKey, c.KeyKind)
		return nil
	}

	win, err := parseWindow(o.window)
	if err != nil {
		return commands.UsageErr("testo test cases: %v", err)
	}
	q := url.Values{}
	q.Set("filter", "created=ge="+strconv.FormatInt(time.Now().Add(-win).UnixMilli(), 10))
	q.Set("limit", "500")

	var list resultList
	raw, err := o.env.get(ctx, o.env.pathOf("/testcases/"+url.PathEscape(c.ID)+"/results", q), &list, o.env.jsonOut)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}

	flakyN := 0
	rows := make([][]string, 0, len(list.Data))
	for _, r := range list.Data {
		if r.Flaky {
			flakyN++
		}
		rows = append(rows, []string{
			ui.Status(r.Status),
			truncate(orDefault(r.FullName, r.Name), 44),
			fmtDur(r.Duration),
			boolMark(r.Flaky),
			boolMark(r.RetryOf != ""),
			fmtAgo(r.StartMs),
		})
	}
	ui.Header(truncate(orDefault(c.FullName, c.Name), 52), "history "+o.window)
	ui.Line("flaky %s of %d results (%.1f%%) · status %s",
		strconv.Itoa(flakyN), len(list.Data), pct(flakyN, len(list.Data)), ui.Status(c.Status))
	ui.Table([]string{"status", "case", "dur", "flaky", "retry", "when"}, rows)
	return nil
}

// --- test results <id> -----------------------------------------------------

type resultDetailOpts struct {
	env     testoEnv
	testRun string // pin the scan to one test run (skips the search)
	scan    int    // how many recent test runs to scan (default 20)
}

func resultDetailFlags(fs *pflag.FlagSet) *resultDetailOpts {
	o := &resultDetailOpts{}
	testoCommon(fs, &o.env)
	fs.StringVarP(&o.testRun, "testrun", "R", "", "pin the lookup to one test run id (skips the scan)")
	fs.IntVar(&o.scan, "scan", 20, "scan window: how many recent test runs to search for the result id")
	return o
}

// testoTestResultCmd implements `testo test results <id>` — single-test
// detail plus the report deep-link. The v1 API has no global
// result-by-id endpoint, so the CLI scans recent test runs (bounded by
// --scan; --testrun pins the scan to one run) and filters server-side by
// id==<id>. The common case (a recent failure) hits in the first call.
func testoTestResultCmd(args []string) error {
	fs := pflag.NewFlagSet("testo test results <id>", pflag.ContinueOnError)
	o := resultDetailFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama test results <id> [--testrun ID] [flags]",
		"testorama test results r8k2",
		"testorama test results r8k2 --testrun l7f3 -j")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo test results: exactly one result id is required")
	}
	if o.scan < 1 {
		return commands.UsageErr("testo test results: --scan must be ≥ 1")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	rid := fs.Arg(0)
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	// Candidate runs: the pinned one, or the N most recent.
	var runs testRunList
	if o.testRun != "" {
		runs.Data = []testRunFull{{ID: o.testRun}}
	} else {
		q := url.Values{}
		q.Set("limit", strconv.Itoa(o.scan))
		q.Set("order", "created:desc")
		if _, err := o.env.get(ctx, o.env.pathOf("/testruns", q), &runs, false); err != nil {
			return err
		}
	}

	q := url.Values{}
	q.Set("filter", "id=="+rsqlValue(rid))
	q.Set("limit", "2")
	var found *resultItem
	var hitRun string
	for _, l := range runs.Data {
		var list resultList
		// Always the typed decode for the scan: env.get with raw=true
		// skips decoding, so a --json scan would see empty pages and
		// report every existing result as missing. The verbatim bytes for
		// --json are re-fetched once after the hit.
		if _, err := o.env.get(ctx, o.env.pathOf("/testruns/"+url.PathEscape(l.ID)+"/results", q), &list, false); err != nil {
			return err
		}
		if len(list.Data) == 0 {
			continue
		}
		found, hitRun = &list.Data[0], l.ID
		break
	}
	if found == nil {
		if o.testRun != "" {
			return fmt.Errorf("testo: result %q not found in test run %q", rid, o.testRun)
		}
		return fmt.Errorf("testo: result %q not found in the %d most recent test runs (widen with --scan N, currently %d, or pin with --testrun ID)", rid, len(runs.Data), o.scan)
	}

	if o.env.jsonOut {
		raw, err := o.env.get(ctx, o.env.pathOf("/testruns/"+url.PathEscape(hitRun)+"/results", q), nil, true)
		if err != nil {
			return err
		}
		o.env.writeRaw(raw)
		return nil
	}
	ui := o.env.ui
	ui.Header(truncate(orDefault(found.FullName, found.Name), 52), "result "+found.ID)
	ui.Line("status %s   duration %s   flaky %s   retry %s",
		ui.Status(found.Status), fmtDur(found.Duration), boolMark(found.Flaky), orDefault(found.RetryOf, "—"))
	ui.Meta("case %s · test run %s · %s", found.CaseID, hitRun, fmtAgo(found.StartMs))
	ui.Meta("report: %s", reportURL(o.env.apiURL, hitRun))
	if found.Message != "" {
		ui.Meta("message: %s", truncate(firstLine(found.Message), 100))
	}
	return nil
}

// --- test properties -------------------------------------------------------

type propertiesOpts struct {
	env      testoEnv
	keysOnly bool
}

func propertiesFlags(fs *pflag.FlagSet) *propertiesOpts {
	o := &propertiesOpts{}
	testoCommon(fs, &o.env)
	fs.BoolVar(&o.keysOnly, "keys", false, "just the key list (filter-building shorthand)")
	return o
}

// testoPropertiesCmd is the runner for `testo test properties` (and the
// legacy `properties` alias).
func testoPropertiesCmd(args []string) error {
	fs := pflag.NewFlagSet("testo test properties", pflag.ContinueOnError)
	o := propertiesFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama test properties [--keys] [flags]",
		"testorama test properties --keys",
		"testorama test properties -j")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("testo test properties: takes no positional arguments")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	var list propertyList
	raw, err := o.env.get(ctx, o.env.pathOf("/properties", nil), &list, o.env.jsonOut)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	ui := o.env.ui
	if o.keysOnly {
		ui.Header("test run properties", "project "+o.env.project)
		for _, p := range list.Data {
			ui.Line("%s", p.Key)
		}
		return nil
	}
	ui.Header("test run properties", "project "+o.env.project)
	rows := make([][]string, 0, len(list.Data))
	for _, p := range list.Data {
		var vals []string
		for _, v := range p.TopValues {
			vals = append(vals, fmt.Sprintf("%s (%d)", v.Value, v.Count))
		}
		rows = append(rows, []string{
			p.Key,
			strconv.FormatInt(p.Distinct, 10),
			strconv.FormatInt(p.TestRuns, 10),
			truncate(joinVals(vals), 44),
		})
	}
	ui.Table([]string{"key", "distinct", "testruns", "top values"}, rows)
	return nil
}

// --- defect [list] ----------------------------------------------------------

type defectListOpts struct {
	env      testoEnv
	state    string
	category string
}

func defectListFlags(fs *pflag.FlagSet) *defectListOpts {
	o := &defectListOpts{}
	testoCommon(fs, &o.env)
	fs.StringVarP(&o.state, "state", "s", "", "new | known | fixed | verified | invalid | open | all")
	fs.StringVarP(&o.category, "category", "c", "", "product | test | env | known")
	return o
}

// testoDefectsCmd is the runner for `testo defect [list]` (and the legacy
// `defects` alias).
func testoDefectsCmd(args []string) error {
	fs := pflag.NewFlagSet("testo defect list", pflag.ContinueOnError)
	o := defectListFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama defect [list] [flags]",
		"testorama defect --state known",
		"testorama defect list --category test -j")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("testo defect: takes no positional arguments (want one defect? `testorama defect <id>`)")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	q := url.Values{}
	if o.state != "" {
		q.Set("state", o.state)
	}
	if o.category != "" {
		q.Set("category", o.category)
	}

	var list defectList
	raw, err := o.env.get(ctx, o.env.pathOf("/defects", q), &list, o.env.jsonOut)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}

	ui := o.env.ui
	ui.Header("defects", "project "+o.env.project+stateSuffix(o.state, o.category))
	rows := make([][]string, 0, len(list.Data))
	for _, d := range list.Data {
		rows = append(rows, []string{
			truncate(d.ID, 10),
			truncate(d.Title, 40),
			ui.Status(defectStateStatus(d.State)),
			d.Category,
			strconv.FormatInt(d.CaseCount, 10),
			strconv.FormatInt(d.Occurrences, 10),
			fmtAgo(d.LastOccurrenceAt),
		})
	}
	ui.Table([]string{"id", "title", "state", "cat", "cases", "occ", "last"}, rows)
	ui.Meta("%d of %d defects", len(list.Data), list.Page.Total)
	return nil
}

// --- defect <id> ------------------------------------------------------------

// defectDetailOpts — no per-command flags today; the constructor exists so
// group help renders the shared connection flags uniformly.
type defectDetailOpts struct {
	env testoEnv
}

func defectDetailFlags(fs *pflag.FlagSet) *defectDetailOpts {
	o := &defectDetailOpts{}
	testoCommon(fs, &o.env)
	return o
}

// testoDefectCmd implements `testo defect <id>`: the defect with its case
// links, scopes, occurrences and policy mutes.
func testoDefectCmd(args []string) error {
	fs := pflag.NewFlagSet("testo defect <id>", pflag.ContinueOnError)
	o := defectDetailFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama defect <id> [flags]",
		"testorama defect d41",
		"testorama defect d41 -j")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo defect: exactly one defect id is required")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	var detail struct {
		Data struct {
			Defect defectView `json:"defect"`
			Links  []struct {
				CaseID    string `json:"caseId"`
				FullName  string `json:"fullName"`
				CreatedAt int64  `json:"createdAt"`
			} `json:"links"`
			Scopes []struct {
				ID    string `json:"id"`
				Type  string `json:"type"`
				Value string `json:"value"`
			} `json:"scopes"`
			Occurrences []struct {
				ResultID  string `json:"resultId"`
				TestRunID string `json:"testrunId"`
				Status    string `json:"status"`
				CreatedAt int64  `json:"createdAt"`
			} `json:"occurrences"`
			Mutes []muteView `json:"mutes"`
		} `json:"data"`
	}
	raw, err := o.env.get(ctx, o.env.pathOf("/defects/"+url.PathEscape(fs.Arg(0)), nil), &detail, o.env.jsonOut)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	d := detail.Data.Defect
	ui := o.env.ui
	ui.Header(truncate(d.Title, 52), "defect "+d.ID)
	ui.Line("state %s   category %s   cases %d   occurrences %d",
		ui.Status(defectStateStatus(d.State)), d.Category, d.CaseCount, d.Occurrences)
	ui.Meta("created %s · last occurrence %s", fmtAgo(d.CreatedAt), fmtAgo(d.LastOccurrenceAt))
	if d.Message != "" {
		ui.Meta("message: %s", truncate(firstLine(d.Message), 100))
	}
	if n := len(detail.Data.Links); n > 0 {
		ui.Header("linked cases", strconv.Itoa(n))
		for _, l := range detail.Data.Links {
			ui.Line("  %s %s", ui.Dim(l.CaseID), orDefault(l.FullName, "?"))
		}
	}
	if n := len(detail.Data.Scopes); n > 0 {
		ui.Header("scopes", strconv.Itoa(n))
		for _, sc := range detail.Data.Scopes {
			ui.Line("  %s %s", ui.Dim(sc.Type), sc.Value)
		}
	}
	if n := len(detail.Data.Mutes); n > 0 {
		ui.Header("policy mutes", strconv.Itoa(n))
		for _, m := range detail.Data.Mutes {
			ui.Line("  %s — %s", orDefault(m.CaseName, m.CaseID), m.Reason)
		}
	}
	return nil
}

// --- tiny helpers ----------------------------------------------------------

// commands.SubUsage renders one subcommand's usage: usage line, examples, flags
// (pflag's aligned `-s, --long` form). Used as fs.Usage for every command.
func boolFrag(field string, on bool) string {
	if !on {
		return ""
	}
	return field + "==true"
}

func boolMark(b bool) string {
	if b {
		return "•"
	}
	return ""
}

func orDefault(s, def string) string {
	if s != "" {
		return s
	}
	return def
}

func firstLine(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			return s[:i]
		}
	}
	return s
}

func propsLine(m map[string]string) string {
	out := ""
	n := 0
	for k, v := range m {
		if n > 0 {
			out += " "
		}
		out += k + "=" + v
		n++
		if n >= 6 {
			break
		}
	}
	return out
}

func defectStateStatus(state string) string {
	switch state {
	case "new":
		return "failed"
	case "known":
		return "broken"
	case "fixed", "verified", "invalid":
		return "passed"
	}
	return state
}

func sampleStatus(s suggestionView) string {
	if s.SampleStatus != "" {
		return s.SampleStatus
	}
	return s.State
}

func joinVals(vals []string) string {
	out := ""
	for i, v := range vals {
		if i > 0 {
			out += ", "
		}
		out += v
	}
	return out
}

func stateSuffix(state, category string) string {
	s := ""
	if state != "" {
		s += " state=" + state
	}
	if category != "" {
		s += " category=" + category
	}
	return s
}

func pct(n, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(n) * 100 / float64(total)
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func stringOrEmpty(b []byte) string {
	if len(b) == 0 {
		return "null"
	}
	return string(b)
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return b
}
