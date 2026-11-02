// The testo query family implementations (task 2b). Each command:
// parse → fetch via client.go → --json passthrough (verbatim API schema)
// or TTY/plain rendering through internal/cli.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/burgdev/testorama/internal/cli"
)

// --- testruns -------------------------------------------------------------

func testoTestRunsCmd(args []string) error {
	fs := flag.NewFlagSet("testo testruns", flag.ContinueOnError)
	var env testoEnv
	ui := testoCommon(fs, &env)
	filter := fs.String("filter", "", "RSQL filter, e.g. 'verdict==failed' or 'external_ref==ci#42' or 'created=ge=<epoch-ms>'")
	limit := fs.Int("limit", 50, "page size")
	fs.Usage = usageWithExamples(fs, "testo testruns [--filter RSQL] [--json]",
		"testo testo testruns --filter 'verdict==failed' --json",
		"testo testo testruns --limit 10")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if err := env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), env.timeout)
	defer cancel()

	q := url.Values{}
	if *filter != "" {
		q.Set("filter", *filter)
	}
	q.Set("limit", strconv.Itoa(*limit))
	q.Set("order", "created:desc")

	var list testRunList
	raw, err := env.get(ctx, env.pathOf("/testruns", q), &list, env.jsonOut)
	if err != nil {
		return err
	}
	if env.jsonOut {
		env.writeRaw(raw)
		return nil
	}

	ui.Header("testruns", "project "+env.project)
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
			env.countsCell(l.Counts),
			strconv.FormatInt(l.Counts.Flaky, 10),
			fmtAgo(l.CreatedAt),
		})
	}
	ui.Table([]string{"testrun", "verdict", "life", "p/f/b/s/t", "flaky", "age"}, rows)
	ui.Meta("%d of %d testruns (counts: passed/failed/broken/skipped/total)", len(list.Data), list.Page.Total)
	return nil
}

// --- testrun <id> ----------------------------------------------------------

func testoTestRunCmd(args []string) error {
	fs := flag.NewFlagSet("testo testrun", flag.ContinueOnError)
	var env testoEnv
	ui := testoCommon(fs, &env)
	withResults := fs.Bool("results", false, "also list the testrun's results")
	failedOnly := fs.Bool("failed-only", false, "with --results: only failed/broken rows")
	args = reorderPositionals(fs, args)
	fs.Usage = usageWithExamples(fs, "testo testrun <id> [--results] [--failed-only] [--json]",
		"testo testo testrun l7f3 --results",
		"testo testo testrun l7f3 --results --failed-only --json")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if fs.NArg() != 1 {
		return usageErr("testo testrun: exactly one testrun id is required")
	}
	if *failedOnly && !*withResults {
		return usageErr("testo testrun: --failed-only needs --results")
	}
	if err := env.finish(); err != nil {
		return err
	}
	id := fs.Arg(0)
	ctx, cancel := context.WithTimeout(context.Background(), env.timeout)
	defer cancel()

	// The detail endpoint wraps the testrun in a {"data": …} envelope.
	var detail struct {
		Data testRunFull `json:"data"`
	}
	// raw whenever --json (the composite --results path needs BOTH raw
	// documents; the typed decode only matters for the TTY render)
	raw, err := env.get(ctx, env.pathOf("/testruns/"+url.PathEscape(id), nil), &detail, env.jsonOut)
	if err != nil {
		return err
	}
	lv := detail.Data

	if *withResults {
		q := url.Values{}
		if *failedOnly {
			// top-level RSQL OR (commas): the =out=(…) value form is not
			// supported by the results filter grammar
			q.Set("filter", "status==failed,status==broken")
		}
		q.Set("limit", "500")
		var results resultList
		rawResults, err := env.get(ctx, env.pathOf("/testruns/"+url.PathEscape(id)+"/results", q), &results, env.jsonOut)
		if err != nil {
			return err
		}
		if env.jsonOut {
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
		ui.Header("testrun "+truncate(id, 12), lv.ExternalRef)
		ui.Line("verdict %s  lifecycle %s  %s", ui.Status(lv.Verdict), ui.Status(lv.Lifecycle),
			ui.CountsLine(cliCounts(lv.Counts)))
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

	if env.jsonOut {
		env.writeRaw(raw)
		return nil
	}
	ui.Header("testrun "+truncate(id, 12), lv.ExternalRef)
	ui.Line("verdict %s   lifecycle %s", ui.Status(lv.Verdict), ui.Status(lv.Lifecycle))
	ui.Line("counters %s", ui.CountsLine(cliCounts(lv.Counts)))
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
	return nil
}

// --- cases ----------------------------------------------------------------

func testoCasesCmd(args []string) error {
	fs := flag.NewFlagSet("testo cases", flag.ContinueOnError)
	var env testoEnv
	ui := testoCommon(fs, &env)
	filter := fs.String("filter", "", "RSQL filter, e.g. 'current_status==failed'")
	flaky := fs.Bool("flaky", false, "only flaky cases (flaky==true)")
	muted := fs.Bool("muted", false, "only muted cases (muted==true)")
	limit := fs.Int("limit", 50, "page size")
	fs.Usage = usageWithExamples(fs, "testo cases [--filter] [--flaky] [--muted] [--json]",
		"testo testo cases --flaky",
		"testo testo cases --filter 'current_status==failed' --json")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if err := env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), env.timeout)
	defer cancel()

	f := andFilter(*filter, boolFrag("flaky", *flaky), boolFrag("muted", *muted))
	q := url.Values{}
	if f != "" {
		q.Set("filter", f)
	}
	q.Set("limit", strconv.Itoa(*limit))

	var list caseList
	raw, err := env.get(ctx, env.pathOf("/testcases", q), &list, env.jsonOut)
	if err != nil {
		return err
	}
	if env.jsonOut {
		env.writeRaw(raw)
		return nil
	}

	ui.Header("testcases", "project "+env.project)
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

// --- case <name> ----------------------------------------------------------

func testoCaseCmd(args []string) error {
	fs := flag.NewFlagSet("testo case", flag.ContinueOnError)
	var env testoEnv
	ui := testoCommon(fs, &env)
	history := fs.Bool("history", false, "show the result history (retry chains, flakiness)")
	window := fs.String("window", "30d", "history window (e.g. 30d, 12h, 2w)")
	args = reorderPositionals(fs, args)
	fs.Usage = usageWithExamples(fs, "testo case <name> [--history] [--window 30d] [--json]",
		"testo testo case 'acme.tests.Login' --history",
		"testo testo case login --window 7d --json")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if fs.NArg() != 1 {
		return usageErr("testo case: exactly one case name (or stable key) is required")
	}
	if err := env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), env.timeout)
	defer cancel()

	c, err := env.resolveCase(ctx, fs.Arg(0))
	if err != nil {
		return err
	}

	if !*history {
		if env.jsonOut {
			// re-fetch verbatim for --json (resolveCase decoded a typed view)
			q := url.Values{}
			q.Set("filter", "id=="+rsqlValue(c.ID))
			raw, err := env.get(ctx, env.pathOf("/testcases", q), nil, true)
			if err != nil {
				return err
			}
			env.writeRaw(raw)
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

	win, err := parseWindow(*window)
	if err != nil {
		return usageErr("testo case: %v", err)
	}
	q := url.Values{}
	q.Set("filter", "created=ge="+strconv.FormatInt(time.Now().Add(-win).UnixMilli(), 10))
	q.Set("limit", "500")

	var list resultList
	raw, err := env.get(ctx, env.pathOf("/testcases/"+url.PathEscape(c.ID)+"/results", q), &list, env.jsonOut)
	if err != nil {
		return err
	}
	if env.jsonOut {
		env.writeRaw(raw)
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
	ui.Header(truncate(orDefault(c.FullName, c.Name), 52), "history "+*window)
	ui.Line("flaky %s of %d results (%.1f%%) · status %s",
		strconv.Itoa(flakyN), len(list.Data), pct(flakyN, len(list.Data)), ui.Status(c.Status))
	ui.Table([]string{"status", "case", "dur", "flaky", "retry", "when"}, rows)
	return nil
}

// --- defects --------------------------------------------------------------

func testoDefectsCmd(args []string) error {
	fs := flag.NewFlagSet("testo defects", flag.ContinueOnError)
	var env testoEnv
	ui := testoCommon(fs, &env)
	state := fs.String("state", "", "new | known | fixed | verified | invalid | open | all")
	category := fs.String("category", "", "product | test | env | known")
	fs.Usage = usageWithExamples(fs, "testo defects [--state new] [--category product] [--json]",
		"testo testo defects --state known",
		"testo testo defects --category test --json")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if err := env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), env.timeout)
	defer cancel()

	q := url.Values{}
	if *state != "" {
		q.Set("state", *state)
	}
	if *category != "" {
		q.Set("category", *category)
	}

	var list defectList
	raw, err := env.get(ctx, env.pathOf("/defects", q), &list, env.jsonOut)
	if err != nil {
		return err
	}
	if env.jsonOut {
		env.writeRaw(raw)
		return nil
	}

	ui.Header("defects", "project "+env.project+stateSuffix(*state, *category))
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

// --- mute / unmute --------------------------------------------------------

func testoMuteCmd(args []string) error {
	fs := flag.NewFlagSet("testo mute", flag.ContinueOnError)
	var env testoEnv
	ui := testoCommon(fs, &env)
	reason := fs.String("reason", "", "why this case is muted (required)")
	until := fs.String("until", "", "expiry, e.g. 7d (default: no expiry)")
	scope := fs.String("scope", "", "mute scope label")
	args = reorderPositionals(fs, args)
	fs.Usage = usageWithExamples(fs, "testo mute <case> --reason <text> [--until 7d]",
		"testo testo mute 'acme.tests.FlakyWidget' --reason 'infra flake INFRA-41' --until 7d")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if fs.NArg() != 1 {
		return usageErr("testo mute: exactly one case name is required")
	}
	if *reason == "" {
		return usageErr("testo mute: --reason is required")
	}
	if err := env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), env.timeout)
	defer cancel()

	c, err := env.resolveCase(ctx, fs.Arg(0))
	if err != nil {
		return err
	}
	body := map[string]any{"caseId": c.ID, "reason": *reason}
	if *scope != "" {
		body["scope"] = *scope
	}
	if *until != "" {
		d, err := parseWindow(*until)
		if err != nil {
			return usageErr("testo mute: %v", err)
		}
		body["until"] = time.Now().Add(d).UnixMilli()
	}

	var created struct {
		Data []muteView `json:"data"`
	}
	raw, err := env.cl.callBytesRaw(ctx, "POST", env.pathOf("/mutes", nil),
		"application/json", mustJSON(body), &created, env.jsonOut, nil)
	if err != nil {
		return err
	}
	if env.jsonOut {
		env.writeRaw(raw)
		return nil
	}
	for _, m := range created.Data {
		untilStr := "no expiry"
		if m.Until > 0 {
			untilStr = "until " + time.UnixMilli(m.Until).Format(time.DateOnly)
		}
		ui.Line("muted %s (%s)", ui.Bold(orDefault(c.FullName, c.Name)), untilStr)
	}
	return nil
}

func testoUnmuteCmd(args []string) error {
	fs := flag.NewFlagSet("testo unmute", flag.ContinueOnError)
	var env testoEnv
	ui := testoCommon(fs, &env)
	args = reorderPositionals(fs, args)
	fs.Usage = usageWithExamples(fs, "testo unmute <case>",
		"testo testo unmute 'acme.tests.FlakyWidget'")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if fs.NArg() != 1 {
		return usageErr("testo unmute: exactly one case name is required")
	}
	if err := env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), env.timeout)
	defer cancel()

	c, err := env.resolveCase(ctx, fs.Arg(0))
	if err != nil {
		return err
	}
	q := url.Values{}
	q.Set("case", c.ID)
	var active muteList
	if err := env.cl.call(ctx, "GET", env.pathOf("/mutes", q), "", nil, &active, nil); err != nil {
		return err
	}
	if len(active.Data) == 0 {
		if env.jsonOut {
			jsonEncode(ui.Writer(), map[string]any{"unmuted": []string{}})
			return nil
		}
		ui.Meta("%s is not muted", orDefault(c.FullName, c.Name))
		return nil
	}
	ids := make([]string, 0, len(active.Data))
	for _, m := range active.Data {
		if err := env.cl.call(ctx, "DELETE", env.pathOf("/mutes/"+url.PathEscape(m.ID), nil), "", nil, nil, nil); err != nil {
			return fmt.Errorf("testo unmute: %w", err)
		}
		ids = append(ids, m.ID)
	}
	if env.jsonOut {
		jsonEncode(ui.Writer(), map[string]any{"unmuted": ids})
		return nil
	}
	ui.Line("unmuted %s (%d mute%s lifted)", ui.Bold(orDefault(c.FullName, c.Name)),
		len(ids), plural(len(ids)))
	return nil
}

// --- triage ---------------------------------------------------------------

func testoTriageCmd(args []string) error {
	fs := flag.NewFlagSet("testo triage", flag.ContinueOnError)
	var env testoEnv
	ui := testoCommon(fs, &env)
	queue := fs.Bool("queue", false, "list the suggestion queue (default action)")
	_ = queue // the queue IS the default action; the flag exists for discoverability
	state := fs.String("state", "", "queue filter: open (default) | confirmed | dismissed | all")
	kind := fs.String("kind", "", "queue filter: fingerprint | scope")
	confirm := fs.String("confirm", "", "confirm a suggestion by id (creates the defect / links the case)")
	dismiss := fs.String("dismiss", "", "dismiss a suggestion by id")
	note := fs.String("note", "", "triage-log note for --confirm/--dismiss")
	fs.Usage = usageWithExamples(fs, "testo triage [--queue] | [--confirm <id>] | [--dismiss <id>]",
		"testo testo triage",
		"testo testo triage --dismiss s9k2",
		"testo testo triage --confirm s9k3 --note 'confirmed bug'")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	actions := 0
	for _, s := range []string{*confirm, *dismiss} {
		if s != "" {
			actions++
		}
	}
	if actions > 1 {
		return usageErr("testo triage: --confirm and --dismiss are mutually exclusive")
	}
	if err := env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), env.timeout)
	defer cancel()

	if *confirm != "" || *dismiss != "" {
		id, verb := *confirm, "confirm"
		if *dismiss != "" {
			id, verb = *dismiss, "dismiss"
		}
		body := map[string]any{}
		if *note != "" {
			body["note"] = *note
		}
		var raw []byte
		var err error
		if verb == "confirm" {
			raw, err = env.cl.callBytesRaw(ctx, "POST",
				env.pathOf("/triage/queue/"+url.PathEscape(id)+"/confirm", nil),
				"application/json", mustJSON(body), nil, env.jsonOut, nil)
		} else {
			raw, err = env.cl.callBytesRaw(ctx, "POST",
				env.pathOf("/triage/queue/"+url.PathEscape(id)+"/dismiss", nil),
				"application/json", mustJSON(body), nil, env.jsonOut, nil)
		}
		if err != nil {
			return fmt.Errorf("testo triage: %w", err)
		}
		if env.jsonOut {
			env.writeRaw(raw)
			return nil
		}
		ui.Line("%s %s %s", verb+"ed", ui.Bold(id), ui.Dim("(queue updated)"))
		return nil
	}

	// default + --queue: the suggestion queue
	q := url.Values{}
	if *state != "" {
		q.Set("state", *state)
	}
	if *kind != "" {
		q.Set("kind", *kind)
	}
	var list suggestionList
	raw, err := env.get(ctx, env.pathOf("/triage/queue", q), &list, env.jsonOut)
	if err != nil {
		return err
	}
	if env.jsonOut {
		env.writeRaw(raw)
		return nil
	}
	ui.Header("triage queue", "project "+env.project)
	rows := make([][]string, 0, len(list.Data))
	for _, s := range list.Data {
		rows = append(rows, []string{
			truncate(s.ID, 10),
			s.Kind,
			ui.Status(sampleStatus(s)),
			s.Category,
			truncate(firstLine(s.SampleMessage), 40),
			strconv.FormatInt(s.Occurrences, 10),
			fmtAgo(s.LastSeenAt),
		})
	}
	ui.Table([]string{"id", "kind", "status", "cat", "sample", "occ", "last"}, rows)
	ui.Meta("%d of %d suggestions — confirm with --confirm <id>, drop with --dismiss <id>",
		len(list.Data), list.Page.Total)
	return nil
}

// --- properties -----------------------------------------------------------

func testoPropertiesCmd(args []string) error {
	fs := flag.NewFlagSet("testo properties", flag.ContinueOnError)
	var env testoEnv
	ui := testoCommon(fs, &env)
	keysOnly := fs.Bool("keys", false, "just the key list (filter-building shorthand)")
	fs.Usage = usageWithExamples(fs, "testo properties [--keys] [--json]",
		"testo testo properties --keys",
		"testo testo properties --json")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if err := env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), env.timeout)
	defer cancel()

	var list propertyList
	raw, err := env.get(ctx, env.pathOf("/properties", nil), &list, env.jsonOut)
	if err != nil {
		return err
	}
	if env.jsonOut {
		env.writeRaw(raw)
		return nil
	}
	if *keysOnly {
		ui.Header("testrun properties", "project "+env.project)
		for _, p := range list.Data {
			ui.Line("%s", p.Key)
		}
		return nil
	}
	ui.Header("testrun properties", "project "+env.project)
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

// --- tiny helpers ----------------------------------------------------------

func usageWithExamples(fs *flag.FlagSet, usage string, examples ...string) func() {
	return func() {
		out := fs.Output()
		fmt.Fprintln(out, "usage: "+usage)
		if len(examples) > 0 {
			fmt.Fprintln(out, "")
			fmt.Fprintln(out, "examples:")
			for _, e := range examples {
				fmt.Fprintln(out, "  "+e)
			}
		}
		fmt.Fprintln(out, "")
		fs.PrintDefaults()
	}
}

// cliCounts adapts the wire counters for the shared rendering helper.
func cliCounts(c counts) cli.Counts {
	return cli.Counts{
		Passed: c.Passed, Failed: c.Failed, Broken: c.Broken,
		Skipped: c.Skipped, Unknown: c.Unknown, Total: c.Total, Flaky: c.Flaky,
	}
}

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
