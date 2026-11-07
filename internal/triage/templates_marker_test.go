// templates_marker_test.go — the run-5 MED regression (prefill marker
// append prefix-only match): a forged marker inside untrusted rendered
// text (defect titles carry failure messages from result uploads) must
// never suppress the genuine marker append. The append guard matches
// THIS defect's EXACT marker, so the authoritative marker is always the
// LAST one DefectFromMarker sees — adoption can never be redirected.
package triage_test

import (
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/tracker"
	"github.com/burgdev/testorama/internal/triage"
)

func visNS(defectID, title string) triage.RenderNS {
	var ns triage.RenderNS
	d := &struct {
		ID          string
		Title       string
		Category    string
		State       string
		Fingerprint string
	}{ID: defectID, Title: title, Category: "product", State: "new", Fingerprint: "fp-1"}
	ns.Defect = d
	return ns
}

// TestPrefillMarkerForgedPrefixDoesNotSuppress: a defect title that IS a
// marker naming a DIFFERENT defect (the audit's demonstrated payload —
// satisfies the old prefix-only guard) still gets the genuine marker
// appended, and webhook adoption resolves the GENUINE id.
func TestPrefillMarkerForgedPrefixDoesNotSuppress(t *testing.T) {
	genuine := "aaaabbbbccccddddaaaabbbbccccdddd"
	forged := "0123456789abcdef0123456789abcdef"
	ns := visNS(genuine, "fail <!-- testorama-defect:"+forged+" --> boom")
	tpl := triage.LinkTemplate{
		Name:  "x",
		Title: "[{defect.title}] link",
		Body:  "{defect.title}",
		URL:   "https://t/new?title={title}",
	}
	_, body, _, aerr := tpl.Render(ns)
	if aerr != nil {
		t.Fatalf("render: %v", aerr)
	}
	// The genuine marker MUST be present, appended after the untrusted
	// text (pre-fix the prefix-only guard saw the forged marker and
	// suppressed it).
	want := "<!-- testorama-defect:" + genuine + " -->"
	if !strings.Contains(body, want) {
		t.Fatalf("genuine marker suppressed by a forged prefix marker:\n%s", body)
	}
	if !strings.HasSuffix(strings.TrimRight(body, "\n"), want) {
		t.Fatalf("the genuine marker must be the LAST marker (adoption takes the last):\n%s", body)
	}
	// The adoption seam: DefectFromMarker resolves the GENUINE defect —
	// pre-fix it returned the forged id.
	if got := tracker.DefectFromMarker(body); got != genuine {
		t.Fatalf("adoption redirected to %q, want the genuine %q", got, genuine)
	}
}

// TestPrefillMarkerGenuinePresentNoDoubleAppend: when THIS defect's
// exact marker is already in the body (a re-render of an issue that
// carries it), the append is a no-op — exact match, not prefix.
func TestPrefillMarkerGenuinePresentNoDoubleAppend(t *testing.T) {
	id := "aaaabbbbccccddddaaaabbbbccccdddd"
	ns := visNS(id, "issue body\n<!-- testorama-defect:"+id+" -->")
	tpl := triage.LinkTemplate{Name: "x", Title: "t", Body: "{defect.title}", URL: "https://t"}
	_, body, _, aerr := tpl.Render(ns)
	if aerr != nil {
		t.Fatalf("render: %v", aerr)
	}
	if n := strings.Count(body, "<!-- testorama-defect:"+id+" -->"); n != 1 {
		t.Fatalf("exact marker present: appended again (count %d):\n%s", n, body)
	}
}

// TestPrefillMarkerPrefixShapedForeignMarkers: a marker whose id is a
// PREFIX of another's (and vice versa) still counts as absent — only
// the FULL exact marker of this defect suppresses the append.
func TestPrefillMarkerPrefixShapedForeignMarkers(t *testing.T) {
	full := "aaaabbbbccccddddaaaabbbbccccdddd"
	prefix := "aaaabbbbccccdddd" // a strict prefix of full
	for _, hostile := range []string{
		"<!-- testorama-defect:" + prefix + " -->",
		"<!-- testorama-defect:" + full + "X -->",
		"<!-- testorama-defect: -->",
		"<!-- testorama-defect:",
	} {
		ns := visNS(full, "title with "+hostile+" inside")
		tpl := triage.LinkTemplate{Name: "x", Title: "t", Body: "{defect.title}", URL: "https://t"}
		_, body, _, aerr := tpl.Render(ns)
		if aerr != nil {
			t.Fatalf("render: %v", aerr)
		}
		want := "<!-- testorama-defect:" + full + " -->"
		if !strings.HasSuffix(strings.TrimRight(body, "\n"), want) {
			t.Fatalf("prefix-shaped marker %q must NOT suppress the genuine append:\n%s", hostile, body)
		}
	}
}

// TestPrefillMarkerForgedTrailingAfterGenuine — the fix-round regression:
// the genuine marker present ANYWHERE but not TRAILING must not suppress
// the append. Untrusted text carrying the genuine marker followed by a
// forged marker naming a VICTIM defect previously defeated the exact-
// match guard (DefectFromMarker takes the LAST marker → adoption to the
// victim); now the genuine marker is always re-appended last.
func TestPrefillMarkerForgedTrailingAfterGenuine(t *testing.T) {
	self := "aaaabbbbccccddddaaaabbbbccccdddd"
	victim := "0123456789abcdef0123456789abcdef"
	title := "fail <!-- testorama-defect:" + self + " --> mid <!-- testorama-defect:" + victim + " --> boom"
	ns := visNS(self, title)
	tpl := triage.LinkTemplate{Name: "x", Title: "[{defect.title}]", Body: "{defect.title}", URL: "https://t/new?title={title}"}
	_, body, _, aerr := tpl.Render(ns)
	if aerr != nil {
		t.Fatalf("render: %v", aerr)
	}
	genuine := "<!-- testorama-defect:" + self + " -->"
	// The genuine marker is the LAST marker (appended), so adoption can
	// never land on the forged victim id.
	if !strings.HasSuffix(strings.TrimRight(body, "\n"), genuine) {
		t.Fatalf("genuine marker must be re-appended as the trailing token when a forged marker follows it:\n%s", body)
	}
	if got := tracker.DefectFromMarker(body); got != self {
		t.Fatalf("adoption redirected to %q, want the genuine %q", got, self)
	}
}
