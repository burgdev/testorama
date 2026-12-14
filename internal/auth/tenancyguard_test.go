// tenancyguard_test.go — the ARM GATE of the sensitivity-guard seam
// (review must on 4.6): the production panic used to sit behind
// flag.Lookup("test.v") directly, which is NEVER nil inside a go-test
// binary — so the refusal path was untestable there. The gate is split
// (armAllowed takes the lookup; armBypass acts under it) and pinned
// from both shapes: a nil-answering lookup IS the production build
// (refused, with the panic), flag.Lookup itself IS the go-test binary
// (allowed, the state stores).
package auth

import (
	"flag"
	"testing"
)

// nilLookup answers nil for every flag — the PRODUCTION shape: no
// production build links the testing package, so flag.Lookup("test.v")
// is nil there and only there.
func nilLookup(string) *flag.Flag { return nil }

// testFlag stands in for the testing package's registration so the
// allowed shape is exercised with a non-nil *flag.Flag (what the gate
// actually reads back), not just a non-nil func result.
func testFlag() *flag.Flag {
	return &flag.Flag{Name: "test.v", Usage: "verbose"}
}

func TestArmAllowedProductionLookupRefuses(t *testing.T) {
	if armAllowed(nilLookup) {
		t.Fatal("armAllowed under the nil lookup (production shape) = true — the bypass must never be armable in a production build")
	}
	if armAllowed(func(string) *flag.Flag { return testFlag() }) {
		// sanity of the probe itself (would make the next test vacuous)
	} else {
		t.Fatal("probe lookup unexpectedly refused — the testFlag stand-in is broken")
	}
}

func TestArmAllowedTestBinaryLookupAllows(t *testing.T) {
	if !armAllowed(flag.Lookup) {
		t.Fatal("armAllowed(flag.Lookup) = false inside a go-test binary — the guard would lock out its own sensitivity-matrix test")
	}
}

func TestArmBypassPanicsOnProductionLookup(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("arming under the nil lookup (the production shape) did not panic — the TEST-ONLY contract is broken")
		}
	}()
	armBypass(nilLookup, true)
}

func TestArmBypassTestLookupArmsAndDisarms(t *testing.T) {
	armBypass(flag.Lookup, true)
	if !tenancyBypassOn() {
		t.Fatal("armed via the test-binary lookup but tenancyBypassOn reports false")
	}
	armBypass(flag.Lookup, false)
	if tenancyBypassOn() {
		t.Fatal("disarmed but tenancyBypassOn reports true")
	}
}
