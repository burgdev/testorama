// Package wait is the one wait helper (openspec add-test-strategy,
// design 17.1, ruling R13). A test waits for a fact through For, and
// declares the wait's bound as what it proves, the quiet time measured
// for that fact, and the multiple that covers a loaded box:
//
//	// The pass leaves running 40 ms after its confirm on a quiet box
//	// (TestDefectCaseRuns, 2026-11-28); fifty times that covers a
//	// loaded box.
//	wait.For(t, wait.Bound{What: "the pass leaves running",
//		Quiet: 40 * time.Millisecond, Multiple: 50}, func() bool {
//		return s.passState(id) == model.PassRunning
//	})
//
// THE BOUND IS THE TYPE. It is Quiet times Multiple, so a declaration
// cannot be written without its measurement and its multiple: law L3
// (every timing bound that is added or widened states its margin and
// what it proves) moves from a comment into the compiler. A Bound with
// a zero Quiet, a Multiple below one, or a product that does not fit a
// Duration is refused before anything is waited on, naming the field
// or the overflow.
//
// WHERE THE QUIET TIME WAS MEASURED. The quiet box and the rig differ
// (the two 20 second oracles that failed on 2026-11-28 under load
// carried quiet margins of 74 to 10,000 times), so the declaration's
// comment says which of the two Quiet is, in one of two forms:
//
//	// quiet box: 40 ms (TestDefectCaseRuns, 2026-11-28)
//	// rig: 40 ms (under scripts/stress-run.sh, 2026-11-28)
//
// IT RECORDS AND NEVER ASSERTS. On success For logs the measured time
// against the bound and the margin, the bound divided by the measured
// time; a margin below ten carries a greppable margin<10x marker on
// that line. No failure ever depends on the measured time: checking it
// would turn a wait into a time oracle, the load-class failure this
// change exists to remove. The record is evidence for the next bound,
// greppable by hand and read by the deferred nightly run (design
// 18.1); no recipe of this change reads it as a verdict.
//
// SCOPE: new and widened waits only. A non-wait bound (a job budget, a
// pool limit) keeps law L3's comment form, and a time oracle stays per
// test: For, which never asserts, cannot express either.
//
// THE CLOCK. For reads only the bound. When the test's own deadline is
// nearer than the bound, the bound still governs: For does not shorten
// its wait to the deadline, and the testing framework ends the test
// when the deadline fires, as it does for any test. A wait whose bound
// exceeds its test's deadline is ended by that timeout, not by the
// helper's message, when its fact never comes.
package wait

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

// defaultEvery is the poll interval when Bound.Every is unset: the
// cadence three of the five helpers this package replaces already used,
// fast enough for a fact that lands within milliseconds and cheap
// enough to run beside -race. A bound shorter than ten intervals is
// polled a tenth of the bound at a time, so no wait has fewer than ten
// looks (and never a zero interval, which would spin).
const defaultEvery = 10 * time.Millisecond

// Bound is a wait's bound: the quiet time measured for the fact, times
// the multiple that covers a loaded box. The bound itself is Limit().
// Every declaration carries a comment saying whether Quiet is the quiet
// box's or the rig's (the package doc).
type Bound struct {
	// What names the fact the wait proves, as a clause: "the pass
	// leaves running". The failure names it; so does the record.
	What string
	// Quiet is the time the fact was measured to take, on a quiet box
	// or under the rig (the declaration's comment says which). Above
	// zero: a zero Quiet is no measurement, and For refuses it.
	Quiet time.Duration
	// Multiple is how many times Quiet the wait allows. One or more;
	// fifty is the design's example for a fact measured at 40 ms.
	Multiple int
	// Every overrides the poll interval. Zero (or below) means the
	// package's default: 10 ms, or a tenth of the bound when the bound
	// is shorter than 100 ms. Whatever the value, no sleep passes the
	// limit, and the last check lands on the limit.
	Every time.Duration
}

// Limit is the bound itself: Quiet times Multiple.
func (b Bound) Limit() time.Duration {
	return b.Quiet * time.Duration(b.Multiple)
}

// problems names every reason the Bound is refused, or returns nil.
func (b Bound) problems() []string {
	var p []string
	if b.Quiet <= 0 {
		p = append(p, fmt.Sprintf("Bound.Quiet is %v: a bound needs the quiet time it was measured at", b.Quiet))
	}
	if b.Multiple < 1 {
		p = append(p, fmt.Sprintf("Bound.Multiple is %d, below one: a bound needs its multiple", b.Multiple))
	}
	// The product is checked once both factors are admissible: a division
	// by a multiple below one would be meaningless, and a refused factor
	// is already named above. It is a division so the check cannot
	// overflow itself; a sign check on the product would pass a wrap to
	// a POSITIVE bound, which waits a wrong time instead of refusing.
	if b.Multiple > 0 && b.Quiet > math.MaxInt64/time.Duration(b.Multiple) {
		p = append(p, fmt.Sprintf("Bound.Quiet %v times Bound.Multiple %d overflows: the bound does not fit a Duration", b.Quiet, b.Multiple))
	}
	return p
}

// every is the poll interval: Bound.Every when it is above zero, else
// the default.
func (b Bound) every() time.Duration {
	if b.Every > 0 {
		return b.Every
	}
	if tenth := b.Limit() / 10; tenth < defaultEvery {
		return max(tenth, time.Nanosecond)
	}
	return defaultEvery
}

// record is the success line: the measured time against the bound, with
// the quiet time and the multiple it was declared as, the number of
// checks the measurement's granularity comes from, the margin, and the
// marker when the margin is below ten. A fact seen by the first check
// has no measurable time and an infinite margin.
func (b Bound) record(took time.Duration, checks int) string {
	line := fmt.Sprintf("wait: %s: %v of the %v bound (quiet %v x %d), %d checks",
		b.What, took, b.Limit(), b.Quiet, b.Multiple, checks)
	if took <= 0 {
		return line + ", margin=inf"
	}
	margin := float64(b.Limit()) / float64(took)
	if margin < 10 {
		return fmt.Sprintf("%s, margin=%.1fx margin<10x", line, margin)
	}
	return fmt.Sprintf("%s, margin=%.1fx", line, margin)
}

// The package's clock and sleep are variables so that the package's own
// tests replace them and never read the wall clock: a unit test is
// deterministic (the strategy's own definition), and a wait is then
// arithmetic. Only those tests assign them, and a test that assigns
// them must not call t.Parallel: the variables are unexported and each
// test binary has its own copy, so two packages cannot interfere, but
// two parallel tests of THIS package would restore each other's clock
// and read the other's time. None does today; this names the hazard a
// future one must not create.
var (
	now   = time.Now
	sleep = time.Sleep
)

// For waits for cond to hold within Bound's limit and fails the test
// when it does not. Call it on the test's own goroutine: a failed wait
// ends through Fatalf, which the testing package allows only there.
//
// cond is checked at once, then at every poll interval (Bound.Every, or
// the default), and once more exactly on the limit: a fact that arrives
// at the limit is seen. A refused Bound fails the test at once, naming
// the field, and cond is never called. On success the measured time is
// logged against the bound (the record); the measurement is never
// asserted. A panic in cond is neither caught nor recorded: it
// propagates as any test's panic does, and no record line is logged.
// Every is the caller's cadence and is not floored: a nanosecond on a
// long bound spins, a sleep of a nanosecond being no sleep, which is
// the caller's choice.
func For(t testing.TB, b Bound, cond func() bool) {
	t.Helper()
	if problems := b.problems(); len(problems) > 0 {
		t.Fatalf("wait: refused bound for %q: %s", b.What, strings.Join(problems, "; "))
		return
	}
	limit := b.Limit()
	every := b.every()
	start := now()
	deadline := start.Add(limit)
	checks := 0
	for {
		checks++
		if cond() {
			t.Log(b.record(now().Sub(start), checks))
			return
		}
		remaining := deadline.Sub(now())
		if remaining <= 0 {
			break
		}
		if every > remaining {
			sleep(remaining)
		} else {
			sleep(every)
		}
	}
	t.Fatalf("wait: %s: not met within the %v bound (quiet %v x %d), %d checks",
		b.What, limit, b.Quiet, b.Multiple, checks)
}
