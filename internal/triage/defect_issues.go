// The defect issue composer (openspec add-defect-issues, then
// add-defect-typed-links): the sectioned snapshot renderer shared by the
// copy-issue-text dialog (GET /defects/{id}/issue-draft) and the
// create-issue endpoint (POST /defects/{id}/issues/create) — the SAME
// server-side fn, so the dialog's live preview is exactly what gets
// filed. Markdown (fenced blocks + <details> collapses) and plain text
// (separators + indentation) formats.
//
// The manual link store this file once carried moved to internal/links
// as the GENERIC external_links entity (defect + testcase owners, the
// link_types registry); the URL parse (github/gitlab issue refs) lives
// there too. Section data rides the same exported triage surface the
// defect views use (GetDefect, the timeline scan) — no new cross-package
// seams.
package triage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// --- the composer: section snapshot + render --------------------------------------

// Composer sections in canonical render order. Defaults mirror the
// proposal's dialog defaults (everything on except the pattern regexes).
const (
	IssueSectionTitle       = "title"
	IssueSectionMessage     = "message"
	IssueSectionTraceback   = "traceback"
	IssueSectionEnvironment = "environment"
	IssueSectionFrequency   = "frequency"
	IssueSectionCases       = "cases"
	IssueSectionRuns        = "runs"
	IssueSectionHistory     = "history"
	IssueSectionPatterns    = "patterns"
)

// IssueSectionOrder is the canonical section order (render + dialog).
var IssueSectionOrder = []string{
	IssueSectionTitle, IssueSectionMessage, IssueSectionTraceback, IssueSectionEnvironment,
	IssueSectionFrequency, IssueSectionCases, IssueSectionRuns, IssueSectionHistory,
	IssueSectionPatterns,
}

// DefaultIssueSections is the default-on set (all but patterns).
var DefaultIssueSections = []string{
	IssueSectionTitle, IssueSectionMessage, IssueSectionTraceback, IssueSectionEnvironment,
	IssueSectionFrequency, IssueSectionCases, IssueSectionRuns, IssueSectionHistory,
}

// IssueFormats are the render formats.
const (
	IssueFormatMarkdown = "markdown"
	IssueFormatText     = "text"
)

// Composer render knobs: the history/runs window and the display width
// of short timestamps.
const (
	issueHistoryRuns = 10
	issueTimeLayout  = "2006-01-02 15:04"
)

// RunEnv is the environment slice: the latest occurrence's run with the
// named properties the proposal lists (branch/commit/build) plus the run
// title/ref. Nil when the defect has no (visible) runs.
type RunEnv struct {
	RunID    string
	RunTitle string
	Ref      string
	Branch   string
	Commit   string
	Build    string
}

// DefectIssueSnapshot is everything the composer can render, assembled
// once per request (the dialog preview and the create call share it).
type DefectIssueSnapshot struct {
	Defect    *Defect
	Cases     []*DefectLinkView
	Ticks     []TimelineTick // newest first, hidden-seam aware
	Env       *RunEnv
	RunCount  int64 // distinct runs with occurrences (current window)
	FirstSeen int64 // earliest occurrence; falls back to defect creation
	BaseURL   string
}

// SnapshotDefectIssue assembles the composer data for one defect. The
// defect gate is the caller's (handler) job — this reads after access.
func (s *Service) SnapshotDefectIssue(ctx context.Context, project, defectID, baseURL string) (*DefectIssueSnapshot, error) {
	d, cases, _, _, _, err := s.GetDefect(ctx, project, defectID)
	if err != nil {
		return nil, err
	}
	snap := &DefectIssueSnapshot{Defect: d, Cases: cases, BaseURL: strings.TrimRight(baseURL, "/"), FirstSeen: d.CreatedAt}
	if snap.Ticks, err = s.defectTimelineTxless(ctx, project, defectID, issueHistoryRuns); err != nil {
		return nil, err
	}
	var minAt int64
	err = s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(DISTINCT testrun_id), COALESCE(MIN(created_at), 0) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'`),
		defectID).Scan(&snap.RunCount, &minAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("defect issue run count: %w", err)
	}
	if minAt > 0 {
		snap.FirstSeen = minAt
	}
	snap.Env, err = s.issueRunEnv(ctx, defectID)
	if err != nil {
		return nil, err
	}
	return snap, nil
}

// issueRunEnv loads the latest visible occurrence's run + its named
// properties. Multiple property sources order lexically; the last one
// per key wins (mirrors how the run view folds sources).
func (s *Service) issueRunEnv(ctx context.Context, defectID string) (*RunEnv, error) {
	var runID string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT o.testrun_id FROM defect_occurrences o
		 LEFT JOIN test_results r ON r.id = o.result_id
		 JOIN testruns l ON l.id = o.testrun_id
		 WHERE o.defect_id = ? AND o.link_kind = 'match' AND (r.id IS NULL OR r.hidden = 0) AND l.hidden = 0
		 ORDER BY o.created_at DESC LIMIT 1`), defectID).Scan(&runID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // no runs yet — the environment section renders empty
	}
	if err != nil {
		return nil, fmt.Errorf("defect issue env run: %w", err)
	}
	env := &RunEnv{RunID: runID}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(title,''), COALESCE(external_ref,'') FROM testruns WHERE id = ? AND hidden = 0`),
		runID).Scan(&env.RunTitle, &env.Ref); err != nil {
		return nil, nil // run pruned between the two reads — render without env
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, value FROM testrun_properties WHERE testrun_id = ? AND key IN ('branch','commit','build')
		 ORDER BY key, source`), runID)
	if err != nil {
		return nil, fmt.Errorf("defect issue env props: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		switch k {
		case "branch":
			env.Branch = v
		case "commit":
			env.Commit = v
		case "build":
			env.Build = v
		}
	}
	return env, rows.Err()
}

// IssueDraft is one rendered composer output.
type IssueDraft struct {
	Title    string
	Body     string
	Sections []string // the sections actually rendered (requested ∩ ordered)
	Format   string
}

// NormalizeIssueSections validates a requested section list ("" / nil /
// empty → the default set; unknown names refuse with the valid list).
func NormalizeIssueSections(requested []string) ([]string, error) {
	if len(requested) == 0 {
		return DefaultIssueSections, nil
	}
	valid := map[string]bool{}
	for _, s := range IssueSectionOrder {
		valid[s] = true
	}
	var out []string
	for _, r := range requested {
		if !valid[r] {
			return nil, badReq("unknown section %q (valid: %s)", r, strings.Join(IssueSectionOrder, ", "))
		}
	}
	for _, s := range IssueSectionOrder { // canonical order, deduped
		for _, r := range requested {
			if r == s {
				out = append(out, s)
				break
			}
		}
	}
	return out, nil
}

// RenderIssueDraft renders the composer output for one snapshot. The
// title section shapes the ISSUE TITLE ("{defect title} [{short id}]");
// every other section shapes the body. Empty sections (no data) render
// nothing and drop out of Sections.
func RenderIssueDraft(snap *DefectIssueSnapshot, sections []string, format string) (*IssueDraft, error) {
	secs, err := NormalizeIssueSections(sections)
	if err != nil {
		return nil, err
	}
	if format == "" {
		format = IssueFormatMarkdown
	}
	if format != IssueFormatMarkdown && format != IssueFormatText {
		return nil, badReq("unknown format %q (valid: %s, %s)", format, IssueFormatMarkdown, IssueFormatText)
	}
	d := &IssueDraft{Format: format}
	blocks := make([]string, 0, len(secs))
	title := oneLine(snap.Defect.Title)
	if title == "" && snap.Defect.Message != "" {
		title = oneLine(strings.SplitN(snap.Defect.Message, "\n", 2)[0])
	}
	d.Title = title
	for _, s := range secs {
		if s == IssueSectionTitle {
			d.Title = fmt.Sprintf("%s [%s]", title, shortDefectID(snap.Defect.ID))
			d.Sections = append(d.Sections, s)
			continue
		}
		var block string
		switch s {
		case IssueSectionMessage:
			if msg := composerMessage(snap); msg != "" {
				block = composerBlock(format, "Assertion", "", splitLines(msg))
			}
		case IssueSectionTraceback:
			if trace := composerTrace(snap); len(trace) > 0 {
				block = composerBlock(format, "Traceback", "collapsed", trace)
			}
		case IssueSectionEnvironment:
			if env := composerEnv(snap, format); env != "" {
				block = composerHeading(format, "Environment") + env
			}
		case IssueSectionFrequency:
			if snap.Defect.Occurrences > 0 || snap.RunCount > 0 {
				block = composerHeading(format, "Frequency") + composerFrequency(snap, format)
			}
		case IssueSectionCases:
			if len(snap.Cases) > 0 {
				block = composerHeading(format, "Affected cases") + composerCases(snap, format)
			}
		case IssueSectionRuns:
			if links := composerRunLinks(snap, format); links != "" {
				block = composerHeading(format, "Recent runs") + links
			}
		case IssueSectionHistory:
			if hist := composerHistory(snap, format); hist != "" {
				block = composerBlock(format, "History (last runs)", "collapsed", splitLines(hist))
			}
		case IssueSectionPatterns:
			if pats := composerPatterns(snap); len(pats) > 0 {
				block = composerBlock(format, "Match patterns", "collapsed", pats)
			}
		}
		if block == "" {
			continue // nothing to say — the section stays silent
		}
		if len(blocks) > 0 {
			sep := "\n"
			if format == IssueFormatText {
				sep = "\n\n"
			}
			blocks[len(blocks)-1] += sep
		}
		blocks = append(blocks, block)
		d.Sections = append(d.Sections, s)
	}
	d.Body = strings.Join(blocks, "")
	return d, nil
}

// shortDefectID renders the compact id the chips and drafts use
// (dfc_ + 8 chars — enough to grep, short enough to read).
func shortDefectID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func composerMessage(snap *DefectIssueSnapshot) string {
	if m := strings.TrimSpace(snap.Defect.Message); m != "" {
		return m
	}
	if snap.Defect.Signature != nil && len(snap.Defect.Signature.Message) > 0 {
		return strings.Join(snap.Defect.Signature.Message, "\n")
	}
	return ""
}

func composerTrace(snap *DefectIssueSnapshot) []string {
	if snap.Defect.Signature != nil && len(snap.Defect.Signature.Trace) > 0 {
		return snap.Defect.Signature.Trace
	}
	return nil
}

func composerPatterns(snap *DefectIssueSnapshot) []string {
	var msg, trace string
	if snap.Defect.MatchSource == "override" && snap.Defect.PatternOverride != nil {
		msg, trace = snap.Defect.PatternOverride.Message, snap.Defect.PatternOverride.Trace
	} else if snap.Defect.GeneratedPattern != nil {
		msg, trace = snap.Defect.GeneratedPattern.Message, snap.Defect.GeneratedPattern.Trace
	}
	var out []string
	if msg != "" {
		out = append(out, "message: "+msg)
	}
	if trace != "" {
		out = append(out, "trace:   "+trace)
	}
	return out
}

func composerEnv(snap *DefectIssueSnapshot, format string) string {
	if snap.Env == nil {
		return ""
	}
	run := snap.Env.RunTitle
	if run == "" && snap.Env.Ref != "" {
		run = snap.Env.Ref
	}
	if run == "" {
		run = snap.Env.RunID
	}
	lines := [][2]string{{"Run", run}}
	for _, kv := range [][2]string{{"Branch", snap.Env.Branch}, {"Commit", snap.Env.Commit}, {"Build", snap.Env.Build}} {
		if kv[1] != "" {
			lines = append(lines, kv)
		}
	}
	if snap.Env.Ref != "" && snap.Env.Ref != run {
		lines = append(lines, [2]string{"Ref", snap.Env.Ref})
	}
	var b strings.Builder
	for _, kv := range lines {
		if format == IssueFormatMarkdown {
			b.WriteString("- **" + kv[0] + ":** " + inlineCode(kv[1]) + "\n")
		} else {
			b.WriteString(fmt.Sprintf("%-8s %s\n", kv[0]+":", oneLine(kv[1])))
		}
	}
	return b.String()
}

func composerFrequency(snap *DefectIssueSnapshot, format string) string {
	first, last := "-", "-"
	if snap.FirstSeen > 0 {
		first = fmtTime(snap.FirstSeen)
	}
	if snap.Defect.LastOccurrenceAt != nil && *snap.Defect.LastOccurrenceAt > 0 {
		last = fmtTime(*snap.Defect.LastOccurrenceAt)
	}
	line := fmt.Sprintf("%d occurrences across %d runs · first seen %s · last seen %s",
		snap.Defect.Occurrences, snap.RunCount, first, last)
	if format == IssueFormatMarkdown {
		return line + "\n"
	}
	return line + "\n"
}

func composerCases(snap *DefectIssueSnapshot, format string) string {
	const maxCases = 20
	var b strings.Builder
	for i, c := range snap.Cases {
		if i == maxCases {
			b.WriteString(fmt.Sprintf("… and %d more\n", len(snap.Cases)-maxCases))
			break
		}
		name := c.FullName
		if name == "" {
			name = c.CaseID
		}
		if format == IssueFormatMarkdown {
			b.WriteString("- " + inlineCode(name) + "\n")
		} else {
			b.WriteString("  - " + oneLine(name) + "\n")
		}
	}
	return b.String()
}

func composerRunLinks(snap *DefectIssueSnapshot, format string) string {
	var b strings.Builder
	for _, t := range snap.Ticks {
		title := oneLine(t.RunTitle)
		if title == "" {
			title = oneLine(t.TestRunID)
		}
		when := ""
		if t.At > 0 {
			when = ", " + fmtTime(t.At)
		}
		// Deep links need a base URL; without one (hand-built tests) the
		// run title still identifies the run.
		if snap.BaseURL != "" {
			link := snap.BaseURL + "/testruns/" + url.PathEscape(t.TestRunID)
			if format == IssueFormatMarkdown {
				b.WriteString(fmt.Sprintf("- [%s](%s)%s\n", mdInline(title), link, when))
			} else {
				b.WriteString(fmt.Sprintf("  - %s%s\n    %s\n", title, when, link))
			}
		} else if format == IssueFormatMarkdown {
			b.WriteString(fmt.Sprintf("- %s (run %s)%s\n", mdInline(title), inlineCode(t.TestRunID), when))
		} else {
			b.WriteString(fmt.Sprintf("  - %s (run %s)%s\n", title, oneLine(t.TestRunID), when))
		}
	}
	return b.String()
}

func composerHistory(snap *DefectIssueSnapshot, format string) string {
	var b strings.Builder
	for _, t := range snap.Ticks {
		title := oneLine(t.RunTitle)
		if title == "" {
			title = oneLine(t.TestRunID)
		}
		branch := ""
		if t.Branch != "" {
			branch = " (" + oneLine(t.Branch) + ")"
		}
		b.WriteString(fmt.Sprintf("%s  %s%s: %d occurrence(s)\n", fmtTime(t.At), title, branch, t.Occurrences))
	}
	return b.String()
}

// composerHeading renders a section heading.
func composerHeading(format, name string) string {
	if format == IssueFormatMarkdown {
		return "**" + name + "**\n"
	}
	return strings.ToUpper(name) + "\n" + strings.Repeat("-", 64) + "\n"
}

// composerBlock renders a monospace block: fenced (markdown) or
// indented (text). collapsed wraps a markdown block in <details>
// (the dialog's collapsed-by-default sections); text has no collapse
// concept, so it renders flat.
func composerBlock(format, name, collapsed string, lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	body := strings.Join(lines, "\n")
	if format == IssueFormatMarkdown {
		fence := codeFence(body)
		if collapsed != "" {
			return "<details>\n<summary>" + name + "</summary>\n\n" + fence + "\n" + body + "\n" + fence + "\n\n</details>\n"
		}
		return composerHeading(format, name) + fence + "\n" + body + "\n" + fence + "\n"
	}
	var b strings.Builder
	b.WriteString(composerHeading(format, name))
	for _, l := range lines {
		// A slot element may itself span lines (a multi-line trace frame,
		// a pattern): every physical line takes the indent, so a newline
		// cannot forge an unindented heading/list line.
		for _, pl := range strings.Split(strings.ReplaceAll(l, "\r", ""), "\n") {
			b.WriteString("  " + pl + "\n")
		}
	}
	return b.String()
}

// --- untrusted-text hardening -----------------------------------------------------
//
// Every defect-derived string (title, failure message/trace, run titles,
// branch, case names, patterns) is attacker-influenced test output that
// ends up in a tracker issue. Block slots ride codeFence, inline slots
// inlineCode (mentions/links/HTML inert inside code) or mdInline (link
// text, where a code span cannot live), and every single-line slot goes
// through oneLine first so a newline can never forge a heading, a list
// item or a closing fence.

// issueLineCap bounds one single-line slot.
const issueLineCap = 300

// oneLine collapses control characters/newlines/line separators to single
// spaces, trims, and caps the rune length.
func oneLine(s string) string {
	var b strings.Builder
	space := false
	n := 0
	for _, r := range s {
		if unicode.IsControl(r) || unicode.IsSpace(r) || r == '\u2028' || r == '\u2029' {
			space = b.Len() > 0
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
			n++
		}
		if n >= issueLineCap {
			b.WriteString("…")
			break
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}

// maxRun returns the longest run of ch in s.
func maxRun(s string, ch byte) int {
	best, cur := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == ch {
			cur++
			if cur > best {
				best = cur
			}
		} else {
			cur = 0
		}
	}
	return best
}

// codeFence returns a backtick fence strictly longer than any backtick run
// in body (min 3), so body can never close its own block.
func codeFence(body string) string {
	n := maxRun(body, '`') + 1
	if n < 3 {
		n = 3
	}
	return strings.Repeat("`", n)
}

// inlineCode renders s as a one-line markdown code span, sizing the
// delimiter past any backtick run inside and padding edge backticks.
func inlineCode(s string) string {
	s = oneLine(s)
	d := strings.Repeat("`", maxRun(s, '`')+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		s = " " + s + " "
	}
	return d + s + d
}

// mdInline renders s as one line of markdown TEXT (link text): ASCII
// markdown-significant punctuation is backslash-escaped (CommonMark: always literal), and the
// notification/cross-reference triggers GitHub resolves from plain text
// (@mention, #123) get a zero-width break.
func mdInline(s string) string {
	s = oneLine(s)
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case r == '@':
			b.WriteString("@\u200b")
		case r == '#' && i+1 < len(rs) && rs[i+1] >= '0' && rs[i+1] <= '9':
			b.WriteString("#\u200b")
		case r < utf8.RuneSelf && strings.ContainsRune("\\`*_{}[]()<>&!|~\"", r):
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func splitLines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

func fmtTime(ms int64) string {
	return time.UnixMilli(ms).UTC().Format(issueTimeLayout)
}
