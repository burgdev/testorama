// tenancyguard.go — the SENSITIVITY-GUARD seam (openspec add-security-gates
// task 4.6, tenancy-isolation spec "Matrix proves its own sensitivity"):
// a test-only hook that deliberately bypasses ONE tenant predicate — the
// ORG STAMP the middleware resolves for every request — and exists so a
// guard test can prove the isolation suite FAILS while it is on (a
// matrix that cannot fail proves nothing).
//
// What the bypass does: with it armed, the middleware stamps the
// INSTANCE scope ("") instead of the principal's org. The org predicate
// every org-scoped query composes (orgEq) and the org-plane orgScope
// check both ride that stamp, so arming it makes a cross-tenant request
// that the suite expects to 404 answer 200 with the foreign tenant's
// data instead — exactly the failure the matrix exists to catch.
//
// Why it can never bite production: the arm function PANICS outside a
// go-test binary (the -test.v flag does not exist in any production
// build), and the bypass state itself is an unexported atomic no config
// file, env var or wire surface can reach. It is the "test-only hook"
// the spec demands — not an edit to production SQL.
package auth

import (
	"flag"
	"sync/atomic"
)

// tenancyBypassArmed is the guard state (false everywhere but inside an
// armed guard test).
var tenancyBypassArmed atomic.Bool

// ArmTenancyBypassForTest arms/disarms the sensitivity-guard bypass.
// Panics outside a go-test binary: flag.Lookup("test.v") is nil in every
// production build (the testing package registers it), so no operator,
// config or environment can ever reach this state — only a test can.
func ArmTenancyBypassForTest(on bool) {
	armBypass(flag.Lookup, on)
}

// armAllowed reports whether the bypass may be armed under the given
// flag lookup: only a go-test binary registers the test.v flag, so a
// lookup that answers nil (the production shape) never allows it.
func armAllowed(lookup func(string) *flag.Flag) bool {
	return lookup("test.v") != nil
}

// armBypass is the arm gate under a caller-supplied lookup — the seam
// that makes the production PANIC provable inside a go-test binary
// (where flag.Lookup itself always answers allowed): drive it with a
// nil-answering lookup and the guard must refuse exactly as it does in
// every production build.
func armBypass(lookup func(string) *flag.Flag, on bool) {
	if !armAllowed(lookup) {
		panic("auth: the tenancy sensitivity bypass is a TEST-ONLY hook; it cannot be armed outside a go-test binary")
	}
	tenancyBypassArmed.Store(on)
}

// tenancyBypassOn reports the guard state (hot path: one atomic load,
// false on every production request by construction).
func tenancyBypassOn() bool {
	return tenancyBypassArmed.Load()
}
