// Unit battery for the composer engine (openspec add-defect-issues;
// the URL parse table moved to internal/links with the store):
// section normalization (defaults, unknown names, dedupe + canonical
// order), and per-format render snapshots (markdown fenced/collapsed,
// text separators/indentation).
package triage

import (
	"strings"
	"testing"
)

func TestNormalizeIssueSections(t *testing.T) {
	// Empty → the default set (everything but patterns).
	got, err := NormalizeIssueSections(nil)
	if err != nil || len(got) != len(DefaultIssueSections) {
		t.Fatalf("defaults: %v %v", got, err)
	}
	for _, s := range got {
		if s == IssueSectionPatterns {
			t.Fatalf("patterns must default off: %v", got)
		}
	}
	// Unknown names refuse with the valid list.
	if _, err := NormalizeIssueSections([]string{"title", "nope"}); err == nil ||
		!strings.Contains(err.Error(), "patterns") {
		t.Fatalf("unknown section error: %v", err)
	}
	// Duplicates collapse; order is canonical regardless of request order.
	got, err = NormalizeIssueSections([]string{IssueSectionPatterns, IssueSectionTitle, IssueSectionPatterns, IssueSectionMessage})
	if err != nil || strings.Join(got, ",") != IssueSectionTitle+","+IssueSectionMessage+","+IssueSectionPatterns {
		t.Fatalf("dedupe/canonical: %v %v", got, err)
	}
}

// renderFixture is one full composer snapshot (hand-built — the render is
// a pure function; the snapshot assembly is covered by the it_ battery).
func renderFixture() *DefectIssueSnapshot {
	last := int64(1762600800000) // 2025-11-08 10:00 UTC
	d := &Defect{
		ID: "dfc_01jdfc0000abcdefghijk", Title: "Checkout declined", State: StateKnown,
		Category: "product", Message: "expected 'OK' got 'CARD_DECLINED'",
		Occurrences: 3, CreatedAt: last - 86400000,
		Signature: &SignatureInfo{
			Status:  "failed",
			Message: []string{"expected 'OK' got 'CARD_DECLINED'"},
			Trace:   []string{"AssertionError: expected 'OK' got 'CARD_DECLINED'", "    at ShopTests.checkout (shop.spec.ts:42)"},
		},
		GeneratedPattern: &SignaturePattern{Message: "^CARD_DECLINED", Trace: `at ShopTests\.`},
		MatchSource:      "computed",
		LastOccurrenceAt: &last,
	}
	return &DefectIssueSnapshot{
		Defect: d,
		Cases: []*DefectLinkView{
			{CaseID: "cse_1", FullName: "ShopTests.guest can check out"},
			{CaseID: "cse_2", FullName: "ShopTests.member can check out"},
		},
		Ticks: []TimelineTick{
			{TestRunID: "trn_1", RunTitle: "tr-checkout-9", Branch: "release-9", At: last, Occurrences: 2},
			{TestRunID: "trn_2", RunTitle: "tr-checkout-8", Branch: "main", At: last - 3600000, Occurrences: 1},
		},
		Env:       &RunEnv{RunID: "trn_1", RunTitle: "tr-checkout-9", Ref: "build-9", Branch: "release-9", Commit: "abc1234", Build: "812"},
		RunCount:  2,
		FirstSeen: d.CreatedAt,
		BaseURL:   "http://testorama.example",
	}
}

func TestRenderIssueDraftMarkdown(t *testing.T) {
	d, err := RenderIssueDraft(renderFixture(), nil, IssueFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "Checkout declined [dfc_01jdfc00]" {
		t.Fatalf("title: %q", d.Title)
	}
	for _, want := range []string{
		"**Assertion**",
		"```\nexpected 'OK' got 'CARD_DECLINED'\n```",
		"<details>\n<summary>Traceback</summary>",
		"at ShopTests.checkout (shop.spec.ts:42)",
		"**Environment**",
		"- **Run:** `tr-checkout-9`",
		"- **Branch:** `release-9`", "- **Commit:** `abc1234`", "- **Build:** `812`",
		"**Frequency**",
		"3 occurrences across 2 runs · first seen 2025-11-07 11:20 · last seen 2025-11-08 11:20",
		"**Affected cases**",
		"- `ShopTests.guest can check out`",
		"**Recent runs**",
		"[tr-checkout-9](http://testorama.example/testruns/trn_1)",
		"<summary>History (last runs)</summary>",
		"tr-checkout-9 (release-9): 2 occurrence(s)",
	} {
		if !strings.Contains(d.Body, want) {
			t.Errorf("markdown body missing %q:\n%s", want, d.Body)
		}
	}
	if strings.Contains(d.Body, "message: ") || strings.Contains(d.Body, "trace:   ") {
		t.Errorf("patterns must not render by default:\n%s", d.Body)
	}
	if len(d.Sections) != len(DefaultIssueSections) {
		t.Errorf("sections: %v", d.Sections)
	}
}

func TestRenderIssueDraftText(t *testing.T) {
	d, err := RenderIssueDraft(renderFixture(), nil, IssueFormatText)
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"**", "<details>", "```", "- ["} {
		if strings.Contains(d.Body, banned) {
			t.Errorf("text body carries markdown %q:\n%s", banned, d.Body)
		}
	}
	for _, want := range []string{
		"ASSERTION\n" + strings.Repeat("-", 64),
		"Run:     tr-checkout-9",
		"Branch:  release-9",
		"3 occurrences across 2 runs",
		"  - ShopTests.guest can check out",
		"    http://testorama.example/testruns/trn_1",
		"  2025-11-08 11:20  tr-checkout-9 (release-9): 2 occurrence(s)", // 2-space block indent
	} {
		if !strings.Contains(d.Body, want) {
			t.Errorf("text body missing %q:\n%s", want, d.Body)
		}
	}
}

func TestRenderIssueDraftPatternsAndRefusals(t *testing.T) {
	// Patterns section: the computed pair (override wins when set).
	d, err := RenderIssueDraft(renderFixture(), []string{IssueSectionPatterns}, IssueFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.Body, "message: ^CARD_DECLINED") || !strings.Contains(d.Body, `trace:   at ShopTests\.`) {
		t.Fatalf("patterns body:\n%s", d.Body)
	}
	s := renderFixture()
	s.Defect.MatchSource = "override"
	s.Defect.PatternOverride = &PatternOverride{Message: "^OVR", Trace: "^OVRFRAME"}
	d, err = RenderIssueDraft(s, []string{IssueSectionPatterns}, IssueFormatMarkdown)
	if err != nil || !strings.Contains(d.Body, "message: ^OVR") {
		t.Fatalf("override patterns: %v\n%s", err, d.Body)
	}
	// Empty-data sections render nothing (env-less defect).
	s = renderFixture()
	s.Env = nil
	d, err = RenderIssueDraft(s, []string{IssueSectionEnvironment}, IssueFormatText)
	if err != nil {
		t.Fatal(err)
	}
	if d.Body != "" || len(d.Sections) != 0 {
		t.Fatalf("env-less render must be silent: %q %v", d.Body, d.Sections)
	}
	// Unknown format refuses.
	if _, err := RenderIssueDraft(renderFixture(), nil, "html"); err == nil {
		t.Fatal("unknown format must refuse")
	}
	// No title section → the bare defect title (no short id suffix).
	d, err = RenderIssueDraft(renderFixture(), []string{IssueSectionMessage}, IssueFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "Checkout declined" {
		t.Fatalf("bare title: %q", d.Title)
	}
}

// TestRenderIssueDraftHostileSlots pins the injection hardening: every
// defect-derived slot is attacker-influenced test output. Fences cannot be
// closed from inside, a newline cannot forge a heading/list/closing
// fence, HTML/mention/cross-ref triggers are inert in text slots.
func TestRenderIssueDraftHostileSlots(t *testing.T) {
	snap := renderFixture()
	evil := "x\n## FORGED\n```\n<img src=x onerror=alert(1)>\n</details>\n@everyone #123 [a](http://evil.example)"
	snap.Defect.Title = evil
	snap.Defect.Message = evil
	snap.Defect.Signature.Message = []string{evil}
	snap.Defect.Signature.Trace = []string{"````\n</details>\n## FORGED2\n```"}
	snap.Defect.GeneratedPattern = &SignaturePattern{Message: evil, Trace: evil}
	snap.Cases = []*DefectLinkView{{CaseID: "c", FullName: "n`\n- forged item\n```` x"}}
	snap.Env.RunTitle, snap.Env.Branch = evil, "b`"+evil
	snap.Ticks[0].RunTitle, snap.Ticks[0].Branch = evil, evil
	secs := append([]string{}, IssueSectionOrder...)
	d, err := RenderIssueDraft(snap, secs, IssueFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(d.Title, "\n\r") {
		t.Fatalf("title must be one line: %q", d.Title)
	}
	// Walk the body as a CommonMark-ish fence state machine: outside a
	// fence no line may start a heading/list the attacker controls or carry
	// raw HTML/mentions from the slots; the fence must close with a run at
	// least as long as the opener.
	inFence, fenceLen := false, 0
	for _, ln := range strings.Split(d.Body, "\n") {
		trim := strings.TrimLeft(ln, " ")
		if run := maxRun(trim, '`'); run >= 3 && strings.HasPrefix(trim, strings.Repeat("`", run)) && strings.Trim(trim, "`") == "" {
			if !inFence {
				inFence, fenceLen = true, run
			} else if run >= fenceLen {
				inFence = false
			}
			continue
		}
		if inFence {
			continue
		}
		live := stripInert(ln)
		if strings.HasPrefix(strings.TrimLeft(live, " "), "#") {
			t.Errorf("forged heading outside a fence: %q", ln)
		}
		for _, bad := range []string{"<img", "@everyone", "#123", "](http://evil.example)"} {
			if strings.Contains(live, bad) {
				t.Errorf("hostile text %q live outside a fence: %q", bad, ln)
			}
		}
		// the only raw HTML the composer itself emits
		if strings.Contains(live, "<") && live != "<details>" && live != "</details>" && !strings.HasPrefix(live, "<summary>") {
			t.Errorf("raw HTML outside a fence: %q", ln)
		}
	}
	if inFence {
		t.Errorf("a fence was never closed (slot closed its own block):\n%s", d.Body)
	}
	if got := strings.Count(d.Body, "</details>"); got < 4 {
		t.Errorf("expected the composer's own </details> closers, got %d", got)
	}
	// Plain-text format: single-line slots stay single-line.
	dt, err := RenderIssueDraft(snap, secs, IssueFormatText)
	if err != nil {
		t.Fatal(err)
	}
	for _, ln := range strings.Split(dt.Body, "\n") {
		if strings.HasPrefix(ln, "## FORGED") || strings.HasPrefix(ln, "- forged item") || strings.HasPrefix(ln, "@everyone") {
			t.Errorf("text format line forged: %q", ln)
		}
	}
}

// stripInert drops what markdown renders literally — backslash-escaped
// characters and inline code spans — leaving only what a renderer would
// treat as live syntax.
func stripInert(ln string) string {
	var out strings.Builder
	for i := 0; i < len(ln); {
		switch c := ln[i]; {
		case c == '\\' && i+1 < len(ln):
			i += 2
		case c == '`':
			j := i
			for j < len(ln) && ln[j] == '`' {
				j++
			}
			open := ln[i:j]
			if k := strings.Index(ln[j:], open); k >= 0 {
				// the closer must be exactly as long as the opener
				end := j + k + len(open)
				if end >= len(ln) || ln[end] != '`' {
					i = end
					continue
				}
			}
			i = j
		default:
			out.WriteByte(c)
			i++
		}
	}
	return out.String()
}

func TestInjectionHelpers(t *testing.T) {
	if f := codeFence("a ```` b"); f != "`````" {
		t.Errorf("fence must outgrow the longest run: %q", f)
	}
	if f := codeFence("plain"); f != "```" {
		t.Errorf("fence min 3: %q", f)
	}
	if got := inlineCode("a`b``c"); got != "```a`b``c```" {
		t.Errorf("inlineCode: %q", got)
	}
	if got := inlineCode("`x`"); got != "`` `x` ``" {
		t.Errorf("inlineCode edge backticks: %q", got)
	}
	if got := oneLine("a\r\n\t b\u2028c\x00d  "); got != "a b c d" {
		t.Errorf("oneLine: %q", got)
	}
	if got := oneLine(strings.Repeat("é", 1000)); len([]rune(got)) > issueLineCap+1 {
		t.Errorf("oneLine cap: %d runes", len([]rune(got)))
	}
	if got := mdInline("[x](y) <b> @bob #12 *i*"); strings.ContainsAny(strings.NewReplacer("\\[", "", "\\]", "", "\\(", "", "\\)", "", "\\<", "", "\\>", "", "\\*", "").Replace(got), "[]()<>*") ||
		strings.Contains(got, "@bob") || strings.Contains(got, "#12") {
		t.Errorf("mdInline left live syntax: %q", got)
	}
}
