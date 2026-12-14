package jsdetector

import "testing"

// The contract package's grammar helpers — the display law, the type
// name, the id/slug/badge shapes and the capabilities predicate.
func TestDisplayIDLaw(t *testing.T) {
	const id = "det_01JDGZ3KQ7W8X9Y0ABCDEFGHJK" // det_ + 26
	if got, want := DisplayID(id), "DET-"+id[len(id)-7:]; got != want {
		t.Errorf("DisplayID = %s, want %s (prefix + the LAST 7 chars, never a front cut)", got, want)
	}
	if got := DisplayID("det_abc"); got != "DET-DET_ABC" {
		t.Errorf("a short id renders as-is prefixed (never a cut): %s", got)
	}
	if DisplayID(id) == "DET-"+id[4:11] {
		t.Error("DisplayID took a FRONT cut")
	}
}

func TestTypeNameAndTier(t *testing.T) {
	for tier, letter := range map[string]string{TierOrg: "g", TierSpace: "s", TierProject: "p"} {
		if TypeName(tier, "flaky-retry") != "js:"+letter+".flaky-retry" {
			t.Errorf("TypeName(%s) = %s", tier, TypeName(tier, "flaky-retry"))
		}
		if !ValidTier(tier) {
			t.Errorf("ValidTier(%s) = false", tier)
		}
		if Requirement(tier) == "" {
			t.Errorf("Requirement(%s) is empty — the 403 body names it", tier)
		}
	}
	if ValidTier("team") || TypeName("x", "s") != "js:?.s" {
		t.Error("an unknown tier must not validate and renders ?")
	}
}

func TestGrammar(t *testing.T) {
	if !ValidID("det_01JDGZ3KQ7W8X9Y0ABCDEFGHJK") {
		t.Error("a grammar-conforming det_ id must validate")
	}
	for _, bad := range []string{"det_8JDGZ3KQ7W8X9Y0ABCDEFGHJK", "det_01JDGZ3KQ7W8X9Y0ABCDEFGHJ", "dgn_01JDGZ3KQ7W8X9Y0ABCDEFGHJK",
		"DET-ABCDEFGHJK", "det_01jdgz3kq7w8x9y0abcdefghjk"} {
		if ValidID(bad) {
			t.Errorf("%q must not validate (minted ids are uppercase, 26 chars, first body char 0-7)", bad)
		}
	}
	for _, ok := range []string{"a", "flaky-retry", "r2d2", "a0-9"} {
		if !ValidSlug(ok) {
			t.Errorf("slug %q must validate", ok)
		}
	}
	for _, bad := range []string{"", "-lead", "has.dot", "Upper", "has space", "a123456789012345678901234567890123456789012345678901234567890123456"} {
		if ValidSlug(bad) {
			t.Errorf("slug %q must not validate", bad)
		}
	}
	if tail, ok := ParseBadge("det-bcdefgh"); !ok || tail != "BCDEFGH" {
		t.Errorf("ParseBadge(det-bcdefgh) = %q,%v", tail, ok)
	}
	if _, ok := ParseBadge("DET-ABCDEFGH"); ok {
		t.Error("an 8-char tail is not the badge form")
	}
	caps := Capabilities{}
	if !caps.None() || caps.Has(TierProject) {
		t.Error("the zero capabilities must be None")
	}
	caps = Capabilities{Project: true}
	if caps.None() || !caps.Has(TierProject) || caps.Has(TierOrg) || caps.Has("team") {
		t.Error("Has must follow the tier flags and refuse unknown tiers")
	}
}
