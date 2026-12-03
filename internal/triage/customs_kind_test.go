package triage

// customs_kind_test.go — THE CUSTOMS COMPOSITION GATE (openspec
// add-detector-plugin-protocol, task 9): (a) the DetectorKindOf table
// over every real match_source, link_kind and proposed_by value the
// tree can write, plus the unknown default, and the descriptor's active
// count against a mixed fixture; (b) the ALLOW-LIST AST test over
// customs_kind.go; (c) the order law through resolveMatchTx with a REAL
// plugin primary (the real test plugin): a replace or standalone custom
// beats it, a supplement's custom-kind link lands beside the ladder;
// (d) the archived customs suites pass UNTOUCHED and (e) the read-only
// diff is empty — both the runner's and the report's to show.

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"strings"
	"testing"
)

// provenanceValue names one real provenance value with its writer.
type provenanceValue struct {
	value  string
	writer string
}

// realMatchSources, realLinkKinds and realProposers enumerate the
// values the tree can write (the schema CHECKs and the writers).
var (
	realMatchSources = []provenanceValue{
		{"computed", "defects.match_source DEFAULT (00002, 00055, 00057, 00058); setOverrideGateTx's release writes it back"},
		{"override", "custom_patterns.go setOverrideGateTx (a replace custom's target); defect_merge.go (the merge survivor)"},
		{"fallback", "park.go's expiry resolution and the deterministic-cause mint (service.go confirmMintIsFallbackBorn)"},
	}
	realLinkKinds = []provenanceValue{
		{"match", "defect_occurrences.link_kind DEFAULT (00056); attachMatchTx (the one match link per result)"},
		{"manual", "custom_matcher.go writeManualLinkTx (a human's secondary evidence link)"},
		{"custom", "custom_matcher.go attachCustomLinkTx (a supplement custom's custom-kind link)"},
	}
	realProposers = []provenanceValue{
		{"", "matcher.go suggestCandidateTx: a plain miss (no proposer)"},
		{"message", "the default suggest list (suggestTypesFor)"},
		{"custom", "tier-0's confirm gate (matchResultTx mints the custom's suggestion)"},
		{"plugin:failing-file", "a configured suggest entry naming a plugin type (the detection policy's suggest list)"},
		{"js:g.alpha", "a configured suggest entry naming a js type (the detection policy's suggest list)"},
		{"js:s.alpha", "a configured suggest entry naming a js type"},
		{"js:p.alpha", "a configured suggest entry naming a js type"},
	}
)

// TestCustomsKindDetectorKindOfTable — the provenance vocabulary is
// total (spec: "The provenance vocabulary is total"): every real value
// maps to its kind under the precedence (custom evidence first, then
// the async producers' prefixes, else the builtin kind), and an
// unknown value maps to the named default.
func TestCustomsKindDetectorKindOfTable(t *testing.T) {
	for _, ms := range realMatchSources {
		for _, lk := range realLinkKinds {
			for _, pb := range realProposers {
				got := DetectorKindOf(ms.value, lk.value, pb.value)
				want := DetectorKindDefault
				switch {
				case pb.value == "custom" || lk.value == "custom" || ms.value == "override":
					want = DetectorKindCustom
				case len(pb.value) > 7 && pb.value[:7] == "plugin:":
					want = DetectorKindPlugin
				case len(pb.value) > 3 && pb.value[:3] == "js:":
					want = DetectorKindJS
				}
				if got != want {
					t.Fatalf("DetectorKindOf(%q, %q, %q) = %q, want %q", ms.value, lk.value, pb.value, got, want)
				}
			}
		}
	}
	// the single-value rows, spelled out (the table a reader can check)
	rows := []struct {
		matchSource, linkKind, proposedBy string
		want                              DetectorKind
	}{
		{"computed", "match", "", DetectorKindBuiltin},
		{"fallback", "match", "", DetectorKindBuiltin}, // the declared builtin fallback is a builtin window
		{"computed", "manual", "", DetectorKindBuiltin},
		{"computed", "match", "message", DetectorKindBuiltin}, // the builtin message identity
		{"computed", "match", "plugin:failing-file", DetectorKindPlugin},
		{"computed", "match", "js:p.alpha", DetectorKindJS},
		{"override", "match", "", DetectorKindCustom},       // a replace custom's target
		{"computed", "custom", "", DetectorKindCustom},      // a supplement custom's link
		{"computed", "match", "custom", DetectorKindCustom}, // tier-0's confirm gate
	}
	for _, r := range rows {
		if got := DetectorKindOf(r.matchSource, r.linkKind, r.proposedBy); got != r.want {
			t.Fatalf("DetectorKindOf(%q, %q, %q) = %q, want %q", r.matchSource, r.linkKind, r.proposedBy, got, r.want)
		}
	}
	// the named default: an unknown value in any column reads builtin
	for _, unknown := range []struct{ ms, lk, pb string }{
		{"weird", "match", ""}, {"computed", "weird", ""}, {"computed", "match", "weird"},
		{"", "", ""},
	} {
		if got := DetectorKindOf(unknown.ms, unknown.lk, unknown.pb); got != DetectorKindDefault || DetectorKindDefault != DetectorKindBuiltin {
			t.Fatalf("an unknown provenance maps to the named default (%q), got %q", DetectorKindDefault, got)
		}
	}
	if DetectorKindCustom != "custom" || DetectorKindPlugin != "plugin" || DetectorKindJS != "js" || DetectorKindBuiltin != "builtin" {
		t.Fatal("the kind vocabulary is builtin | plugin | js | custom")
	}
}

// readSource answers a package source file's text (the gate reads its
// own package's file by name).
func readSource(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(name) //nolint:gosec // G304: a source file of this package read by its own name, a constant at every call (customs_kind.go) (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestCustomsKindAllowList — the allow-list AST test (spec: "No second
// matcher, by allow-list"): customs_kind.go calls ONLY the named
// functions — ListCustomPatterns, the standard library's strings
// helpers it names, and its own; a call to customCandidatesTx,
// attachCustomLinkTx, regexp, any overrideMatcher construction or any
// SQL fails the gate. The checker is proven on a synthetic offender.
func TestCustomsKindAllowList(t *testing.T) {
	// the stdlib helpers the file may call, by QUALIFIER and method
	allowedQualified := map[string]bool{
		"strings.HasPrefix": true,
	}
	// the EXISTING customs read: any receiver VARIABLE (an ident that is
	// not an imported package's name — the AST has no types, so the
	// qualifier is what can be checked) may call ListCustomPatterns
	allowedOnReceiver := map[string]bool{"ListCustomPatterns": true}
	allowedIdents := map[string]bool{
		// the Go builtins the file may use
		"len": true, "append": true, "make": true, "min": true, "max": true,
	}
	check := func(name string, src string) error {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			return err
		}
		pkgs := map[string]bool{}
		for _, imp := range f.Imports {
			pkgs[path.Clean(strings.Trim(imp.Path.Value, `"`))] = true
		}
		var violation error
		ast.Inspect(f, func(n ast.Node) bool {
			if violation != nil {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fun := call.Fun.(type) {
			case *ast.Ident:
				if !allowedIdents[fun.Name] {
					violation = &allowListViolation{fun.Name, name}
				}
			case *ast.SelectorExpr:
				q, isIdent := fun.X.(*ast.Ident)
				if !isIdent {
					violation = &allowListViolation{"<expression>." + fun.Sel.Name, name}
					break
				}
				if allowedQualified[q.Name+"."+fun.Sel.Name] {
					break
				}
				// a receiver VARIABLE may call the read; a package qualifier
				// (an import's name, or any other package name) may not
				if allowedOnReceiver[fun.Sel.Name] && !isPackageName(pkgs, q.Name) {
					break
				}
				violation = &allowListViolation{q.Name + "." + fun.Sel.Name, name}
			default:
				violation = &allowListViolation{"<expression>", name}
			}
			return true
		})
		return violation
	}
	if err := check("customs_kind.go", readSource(t, "customs_kind.go")); err != nil {
		t.Fatalf("customs_kind.go calls a function outside the allow-list: %v", err)
	}
	// the checker itself refuses each banned shape — including the same
	// METHOD on a package qualifier it does not own
	for _, offender := range []string{
		`package triage
func (s *Service) bad() { s.customCandidatesTx(nil, nil, "p", nil) }`,
		`package triage
func (s *Service) bad() { s.attachCustomLinkTx(nil, nil, nil, matchInput{}, "") }`,
		`package triage
import "regexp"
func bad() { _ = regexp.Compile("x") }`,
		`package triage
import "strings"
func bad() { _ = strings.Replace("a", "a", "b", 1) }`,
		`package triage
import x "strings"
func bad() { _ = x.HasPrefix("a", "b") }`,
		`package triage
import "regexp"
func bad() { _ = regexp.MustCompile("x") }`,
		`package triage
func bad() { c := compileOverridePair("a", ""); _ = c }`,
		`package triage
import "strings"
var ListCustomPatterns = strings.HasPrefix
func bad() { _ = ListCustomPatterns("a", "b") }`,
		`package triage
func (s *Service) bad() { s.db.Read.QueryRow("SELECT 1") }`,
		`package triage
func (s *Service) bad() { s.loadCustomCandidatesTx(nil, nil, "p") }`,
	} {
		if err := check("offender.go", offender); err != nil {
			continue
		}
		t.Fatalf("the allow-list checker must refuse: %s", offender)
	}
	// and admits the lawful shapes
	if err := check("lawful.go", `package triage
import "strings"
func (s *Service) ok() bool { _ = strings.HasPrefix("a", "b"); return len(s.ListCustomPatterns(nil, "p")) > 0 }`); err != nil {
		t.Fatalf("the allow-list checker must admit the lawful calls: %v", err)
	}
}

// isPackageName answers whether name spells a package: an import of the
// parsed file (by its path's last element or its alias), or any other
// identifier that is not a receiver — the checker knows the receiver
// only as "the first ident of a selector that is not a package".
func isPackageName(imports map[string]bool, name string) bool {
	for imp := range imports {
		if imp == name {
			return true
		}
	}
	// a dot-less import path's last element or alias is what a qualifier
	// spells; an unknown qualifier is treated as a package unless the
	// file imports nothing under that name AND the selector's method is
	// the read — conservative: only strings is a known package here
	switch name {
	case "strings", "regexp", "fmt", "sort", "json", "os", "time", "strconv", "sync", "errors", "context", "bytes", "sha256", "hex", "rand", "runtime":
		return true
	}
	return false
}

type allowListViolation struct{ call, file string }

func (v *allowListViolation) Error() string { return v.file + ": calls " + v.call }

// TestCustomsKindDescriptorCountsTheActiveRows — the descriptor's
// active count and highest priority come from the EXISTING read: two
// active and one inactive pattern report active 2 and the active rows'
// highest priority; none reports 0 and 0 (spec: "The active count comes
// from the existing read", "The tier-0 note").
func TestCustomsKindDescriptorCountsTheActiveRows(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	e.setPolicy(t, "p1", `{"enabled":["top","bottom"]}`) // ensures the project row
	none, err := e.svc.CustomsKindDescriptor(ctx, "p1")
	if err != nil {
		t.Fatal(err)
	}
	if none.Active != 0 || none.HighestPriority != 0 || none.ID != "custom-patterns" || none.Kind != DetectorKindCustom ||
		none.Evaluation != "host" || none.Types == nil || len(none.Types) != 0 {
		t.Fatalf("the empty descriptor: %+v", none)
	}
	for _, p := range []struct {
		re       string
		priority int
	}{
		{`boom\s+low`, 5}, {`boom\s+high`, 9}, {`boom\s+mid`, 7},
	} {
		if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(p.re), Priority: intPtr(p.priority)}); err != nil {
			t.Fatal(err)
		}
	}
	// the middle one goes inactive: it must count nowhere
	rows, err := e.svc.ListCustomPatterns(ctx, "p1")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.MessageRe == `boom\s+mid` {
			off := false
			if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", r.ID, CustomPatternInput{Active: &off}); err != nil {
				t.Fatal(err)
			}
		}
	}
	d, err := e.svc.CustomsKindDescriptor(ctx, "p1")
	if err != nil {
		t.Fatal(err)
	}
	if d.Active != 2 || d.HighestPriority != 9 {
		t.Fatalf("two active patterns (priorities 5 and 9) and one inactive (7): active=%d highest=%d", d.Active, d.HighestPriority)
	}
}

// TestCustomsOrderLawWithARealPluginPrimary — THE ORDER LAW (design
// 7.4, task 9c) through resolveMatchTx with the REAL test plugin as the
// project's primary: tier-0 outranks every detector producer —
//
//   - a REPLACE custom (auto-merge) beats the running plugin primary:
//     the failure routes through the custom's target and no plugin-type
//     match attaches;
//   - a STANDALONE custom beats it the same way (the pattern-born
//     defect answers);
//   - a SUPPLEMENT custom (auto-merge) composes: its custom-kind link
//     lands beside the ladder's answer.
//
// The plugin's own fact stores in every case (the pre-pass runs before
// the ladder); the ladder's plugin MATCH link under a supplement waits
// on the recorded read-path ruling (plugindetector_ruling_test.go).
func TestCustomsOrderLawWithARealPluginPrimary(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	e.setPolicy(t, "p1", pluginPolicy(""))

	// (1) A REPLACE custom beats the plugin primary: the failure lands on
	// the custom's target, never under the plugin type.
	target, err := e.svc.CreateDefect(ctx, "human", "p1", "the replace holder", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`boom\s+replace`), TargetDefectID: strPtr(target.ID)}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "ol1", "olc1", "failed", "boom replace me", "at OL.Code (o.ts:1)")
	e.poll(t)
	if got := e.resultDefect(t, "ol1"); got != target.ID {
		t.Fatalf("a replace custom outranks the plugin primary: attached to %q, want the custom's target %s", got, target.ID)
	}
	if rows := e.asyncRows(t, "ol1"); len(rows) != 1 {
		t.Fatalf("the plugin's fact still stores through the pre-pass (the ladder simply never consults it), got %+v", rows)
	}
	var ms string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT match_source FROM defects WHERE id = ?`, target.ID).Scan(&ms); err != nil {
		t.Fatal(err)
	}
	if DetectorKindOf(ms, LinkMatch, "") != DetectorKindCustom {
		t.Fatalf("the replace custom's target reads the custom kind (match_source %q)", ms)
	}

	// (2) A STANDALONE custom beats it the same way: the pattern-born defect.
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`boom\s+standalone`)}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "ol2", "olc2", "failed", "boom standalone me", "at OL.Code (o.ts:2)")
	e.poll(t)
	var born string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT id FROM defects WHERE project_id = 'p1' AND fingerprint = ?`, patternFingerprintOf(`boom\s+standalone`, "")).Scan(&born); err != nil {
		t.Fatalf("the pattern-born defect: %v", err)
	}
	if got := e.resultDefect(t, "ol2"); got != born {
		t.Fatalf("a standalone custom outranks the plugin primary: attached to %q, want the pattern-born %s", got, born)
	}

	// (3) A SUPPLEMENT custom (auto-merge) composes: its custom-kind link
	// lands on its target beside the ladder's answer.
	supp, err := e.svc.CreateDefect(ctx, "human", "p1", "the supplement holder", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	mode := ModeSupplement
	on := true
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`boom\s+supplement`), TargetDefectID: strPtr(supp.ID), Mode: &mode, AutoMerge: &on}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "ol3", "olc3", "failed", "boom supplement me", "at OL.Code (o.ts:3)")
	e.poll(t)
	var customLinks int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'ol3' AND defect_id = ? AND link_kind = 'custom'`, supp.ID).Scan(&customLinks); err != nil {
		t.Fatal(err)
	}
	if customLinks != 1 {
		t.Fatalf("the supplement custom's custom-kind link must land on its target, got %d", customLinks)
	}
	if rows := e.asyncRows(t, "ol3"); len(rows) != 1 {
		t.Fatalf("the plugin's fact stores beside the custom link (the two halves of the composition), got %+v", rows)
	}
	if DetectorKindOf(MatchComputed, LinkCustom, "") != DetectorKindCustom {
		t.Fatal("the custom-kind link reads the custom kind")
	}
}
