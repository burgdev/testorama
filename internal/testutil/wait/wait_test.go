package wait

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"
)

// spyTB records what For does to a testing.TB. Helper, Log and Fatalf
// are modelled, the only methods For may call; the embedded nil
// interface makes any other call panic, so a method For was never
// given cannot be reached unnoticed. Fatalf records and RETURNS where a
// real testing.TB ends the goroutine: a For that kept running after
// failing shows up as extra cond calls, clock reads or log lines.
type spyTB struct {
	testing.TB
	helper int
	logs   []string
	fatal  string
}

func (s *spyTB) Helper() { s.helper++ }

func (s *spyTB) Log(args ...any) { s.logs = append(s.logs, fmt.Sprint(args...)) }

func (s *spyTB) Fatalf(format string, args ...any) {
	if s.fatal != "" {
		panic(fmt.Sprintf("Fatalf called twice in one wait: %q then %q",
			s.fatal, fmt.Sprintf(format, args...)))
	}
	s.fatal = fmt.Sprintf(format, args...)
}

func (s *spyTB) failed() bool { return s.fatal != "" }

// fakeClock replaces the package's clock and sleep for one test: now
// reports the fake time, sleep advances it by exactly its argument. For's
// loop becomes arithmetic, and these tests never read the wall clock.
type fakeClock struct {
	t     time.Duration
	reads int
	slept []time.Duration
}

// install replaces the package's clock and sleep for the test. The
// installing test must not call t.Parallel (the variables' comment in
// wait.go): two parallel tests of this package would share one clock.
func (c *fakeClock) install(t *testing.T) {
	t.Helper()
	oldNow, oldSleep := now, sleep
	now = func() time.Time { c.reads++; return time.Unix(0, int64(c.t)) }
	sleep = func(d time.Duration) { c.slept = append(c.slept, d); c.t += d }
	t.Cleanup(func() { now, sleep = oldNow, oldSleep })
}

// at is a condition that holds once the fake clock reaches d.
func (c *fakeClock) at(d time.Duration) func() bool {
	return func() bool { return c.t >= d }
}

// ORACLE (a), design 17.1: a Bound without its quiet time or its
// multiple is refused at once. At once means cond is never called, the
// clock is never read and nothing is slept; the failure names the
// field, and names the other field only when it is refused too.
func TestForRefusesABoundWithoutItsMeasurement(t *testing.T) {
	cases := []struct {
		name    string
		bound   Bound
		named   []string
		unnamed []string
	}{
		{"zero Quiet",
			Bound{What: "the pass leaves running", Multiple: 50},
			[]string{"Bound.Quiet"}, []string{"Bound.Multiple"}},
		{"negative Quiet",
			Bound{What: "the pass leaves running", Quiet: -time.Millisecond, Multiple: 50},
			[]string{"Bound.Quiet", "-1ms"}, []string{"Bound.Multiple"}},
		{"zero Multiple",
			Bound{What: "the pass leaves running", Quiet: 40 * time.Millisecond},
			[]string{"Bound.Multiple"}, []string{"Bound.Quiet"}},
		{"Multiple below one",
			Bound{What: "the pass leaves running", Quiet: 40 * time.Millisecond, Multiple: -1},
			[]string{"Bound.Multiple", "-1"}, []string{"Bound.Quiet"}},
		{"neither",
			Bound{What: "the pass leaves running"},
			[]string{"Bound.Quiet", "Bound.Multiple"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var c fakeClock
			c.install(t)
			s := &spyTB{}
			calls := 0
			For(s, tc.bound, func() bool { calls++; return true })
			if !s.failed() {
				t.Fatalf("the bound was not refused: fatal %q, logs %q", s.fatal, s.logs)
			}
			for _, part := range append([]string{tc.bound.What}, tc.named...) {
				if !strings.Contains(s.fatal, part) {
					t.Errorf("the refusal does not name %q: %q", part, s.fatal)
				}
			}
			for _, part := range tc.unnamed {
				if strings.Contains(s.fatal, part) {
					t.Errorf("the refusal names %q, which is not the problem: %q", part, s.fatal)
				}
			}
			if calls != 0 {
				t.Errorf("cond was called %d time(s): a refused bound waits for nothing", calls)
			}
			if c.reads != 0 || len(c.slept) != 0 {
				t.Errorf("the clock was read %d time(s) and slept %d time(s): a refused bound waits for nothing",
					c.reads, len(c.slept))
			}
			if len(s.logs) != 0 {
				t.Errorf("a refused bound records nothing, got %q", s.logs)
			}
			if s.helper != 1 {
				t.Errorf("Helper was called %d time(s), want once on entry", s.helper)
			}
		})
	}
}

// ORACLE (a'), THE OVERFLOW (the review's note 2 on task 3.0): a Bound
// whose Quiet times Multiple does not fit a Duration is refused at once,
// naming the overflow, and cond is never called. Two products, because a
// guard on the SIGN of the limit catches only the first: an hour times ten
// million wraps NEGATIVE (THE MUTANT, the guard removed: For checks once
// and fails naming the negative bound; the red is recorded in the change),
// and a second times 18,446,744,074 wraps POSITIVE, to a 290 ms bound (the
// mutant waits 290 ms for a bound the caller wrote as centuries; its red
// is recorded too). Each case first proves its product overflows on this
// platform, so a wider Duration cannot make the oracle pass vacuously.
func TestForRefusesABoundWhoseProductOverflows(t *testing.T) {
	cases := []struct {
		name    string
		bound   Bound
		wrapped time.Duration
	}{
		{"an hour times ten million wraps negative",
			Bound{What: "the pass leaves running", Quiet: time.Hour, Multiple: 10_000_000},
			-893488147419103232},
		{"a second times 18446744074 wraps positive",
			Bound{What: "the pass leaves running", Quiet: time.Second, Multiple: 18_446_744_074},
			290448384},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.bound.Limit(); got != tc.wrapped {
				t.Fatalf("Limit() = %v, want the wrapped %v: this product no longer overflows, and the oracle proves nothing", got, tc.wrapped)
			}
			var c fakeClock
			c.install(t)
			s := &spyTB{}
			calls := 0
			For(s, tc.bound, func() bool { calls++; return false })
			if !s.failed() {
				t.Fatalf("the overflowing bound was not refused: fatal %q, logs %q", s.fatal, s.logs)
			}
			if !strings.HasPrefix(s.fatal, "wait: refused bound for "+strconv.Quote(tc.bound.What)+": ") {
				t.Errorf("the failure is not a refusal naming the fact: %q", s.fatal)
			}
			for _, part := range []string{"overflow", "Bound.Quiet", tc.bound.Quiet.String(), "Bound.Multiple", strconv.Itoa(tc.bound.Multiple)} {
				if !strings.Contains(s.fatal, part) {
					t.Errorf("the refusal does not name %q: %q", part, s.fatal)
				}
			}
			if strings.Contains(s.fatal, "not met within") {
				t.Errorf("the overflowing bound was waited on and failed as a negative or wrapped bound: %q", s.fatal)
			}
			if calls != 0 {
				t.Errorf("cond was called %d time(s): a refused bound waits for nothing", calls)
			}
			if c.reads != 0 || len(c.slept) != 0 {
				t.Errorf("the clock was read %d time(s) and slept %d time(s): a refused bound waits for nothing",
					c.reads, len(c.slept))
			}
			if len(s.logs) != 0 {
				t.Errorf("a refused bound records nothing, got %q", s.logs)
			}
		})
	}
}

// ORACLE (b): a condition that never holds fails with the four parts in
// the message: what it waited for, the bound, the quiet time and the
// multiple. The wait ran to its limit exactly: a check at 0, 10, ...
// 2000 ms, the last one on the limit.
func TestForFailsNamingWhatBoundQuietAndMultiple(t *testing.T) {
	var c fakeClock
	c.install(t)
	s := &spyTB{}
	b := Bound{What: "the pass leaves running", Quiet: 40 * time.Millisecond, Multiple: 50}
	calls := 0
	For(s, b, func() bool { calls++; return false })
	if !s.failed() {
		t.Fatalf("a condition that never held did not fail the test: %q", s.logs)
	}
	for _, part := range []string{"the pass leaves running", "the 2s bound", "quiet 40ms", "x 50"} {
		if !strings.Contains(s.fatal, part) {
			t.Errorf("the failure lacks %q: %q", part, s.fatal)
		}
	}
	if want := "wait: the pass leaves running: not met within the 2s bound (quiet 40ms x 50), 201 checks"; s.fatal != want {
		t.Errorf("failure = %q, want %q", s.fatal, want)
	}
	if len(s.logs) != 0 {
		t.Errorf("a failed wait records no margin: %q", s.logs)
	}
	if calls != 201 || len(c.slept) != 200 || c.t != 2*time.Second {
		t.Fatalf("checks %d, sleeps %d, clock %v: want 201 checks over 200 sleeps ending on the 2s limit",
			calls, len(c.slept), c.t)
	}
	for i, d := range c.slept {
		if d != 10*time.Millisecond {
			t.Fatalf("sleep %d = %v, want the default 10ms", i, d)
		}
	}
}

// ORACLE (c): the margin<10x marker prints for a wait at a FIFTH of
// the bound and not for one at a TWENTIETH (the two readings of "a
// tenth" told apart), nor for one at exactly a tenth (below ten is
// strict). Every success records the measured time against the bound,
// with the quiet time, the multiple and the margin, through the
// injected clock; a fact seen by the first check has an infinite
// margin and no marker.
func TestForRecordsTheMarginAndMarksBelowTen(t *testing.T) {
	cases := []struct {
		name   string
		at     time.Duration
		record string
	}{
		{"a fifth of the bound", 400 * time.Millisecond,
			"wait: the pass leaves running: 400ms of the 2s bound (quiet 40ms x 50), 41 checks, margin=5.0x margin<10x"},
		{"a tenth of the bound", 200 * time.Millisecond,
			"wait: the pass leaves running: 200ms of the 2s bound (quiet 40ms x 50), 21 checks, margin=10.0x"},
		{"a twentieth of the bound", 100 * time.Millisecond,
			"wait: the pass leaves running: 100ms of the 2s bound (quiet 40ms x 50), 11 checks, margin=20.0x"},
		{"the first check", 0,
			"wait: the pass leaves running: 0s of the 2s bound (quiet 40ms x 50), 1 checks, margin=inf"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var c fakeClock
			c.install(t)
			s := &spyTB{}
			For(s, Bound{What: "the pass leaves running", Quiet: 40 * time.Millisecond, Multiple: 50}, c.at(tc.at))
			if s.failed() {
				t.Fatalf("a wait that held failed: %q", s.fatal)
			}
			if len(s.logs) != 1 || s.logs[0] != tc.record {
				t.Fatalf("record = %q, want %q", s.logs, tc.record)
			}
		})
	}
}

// ORACLE (d), THE MUTANT (law L4): a slow, passing wait. The fact lands
// a third of the way into the bound, so the margin is 3x and the marker
// prints; the wait PASSES. A helper that asserted the measured multiple
// (the mutant: a Fatalf on a margin below ten, planted in wait.go in a
// scratch edit) fails this test naming the margin; that red is recorded
// in the change. The helper records and never asserts.
func TestForNeverFailsAPassingWaitOnItsMargin(t *testing.T) {
	var c fakeClock
	c.install(t)
	s := &spyTB{}
	For(s, Bound{What: "the child greets", Quiet: 30 * time.Millisecond, Multiple: 10}, c.at(100*time.Millisecond))
	if s.failed() {
		t.Fatalf("a passing wait failed on its margin: %q", s.fatal)
	}
	want := "wait: the child greets: 100ms of the 300ms bound (quiet 30ms x 10), 11 checks, margin=3.0x margin<10x"
	if len(s.logs) != 1 || s.logs[0] != want {
		t.Fatalf("record = %q, want %q", s.logs, want)
	}
}

// For on a real *testing.T: the spy above models the interface, this is
// the interface. The record goes to the test's log (visible with -v);
// a slow wait that holds passes on the real testing.T as it does on the
// spy. The wall clock is still never read.
func TestForOnARealTestingTLogsTheRecord(t *testing.T) {
	var c fakeClock
	c.install(t)
	For(t, Bound{What: "the pass leaves running", Quiet: 40 * time.Millisecond, Multiple: 50}, c.at(400*time.Millisecond))
}

// The poll: the last check lands on the limit (a fact that arrives
// exactly then is seen), Every is bounded by the limit (a 30 ms cadence
// on a 2 s bound takes 66 steps of 30 ms and one of 20 ms; a cadence
// above the limit is one sleep), and a bound shorter than 100 ms is
// polled a tenth of itself at a time.
func TestForPollsToTheLimit(t *testing.T) {
	t.Run("a fact on the limit is seen", func(t *testing.T) {
		var c fakeClock
		c.install(t)
		s := &spyTB{}
		For(s, Bound{What: "w", Quiet: 40 * time.Millisecond, Multiple: 50}, func() bool { return c.t == 2*time.Second })
		if s.failed() {
			t.Fatalf("the fact arrived on the limit and was not seen: %q", s.fatal)
		}
		want := "wait: w: 2s of the 2s bound (quiet 40ms x 50), 201 checks, margin=1.0x margin<10x"
		if len(s.logs) != 1 || s.logs[0] != want {
			t.Fatalf("record = %q, want %q", s.logs, want)
		}
	})
	t.Run("Every is bounded by the limit", func(t *testing.T) {
		var c fakeClock
		c.install(t)
		s := &spyTB{}
		For(s, Bound{What: "w", Quiet: 40 * time.Millisecond, Multiple: 50, Every: 30 * time.Millisecond}, func() bool { return false })
		if !s.failed() {
			t.Fatalf("a condition that never held did not fail: %q", s.logs)
		}
		if want := "wait: w: not met within the 2s bound (quiet 40ms x 50), 68 checks"; s.fatal != want {
			t.Errorf("failure = %q, want %q", s.fatal, want)
		}
		if n := len(c.slept); n != 67 || c.t != 2*time.Second {
			t.Fatalf("sleeps %d, clock %v: want 67 sleeps ending on the 2s limit", n, c.t)
		}
		for i, d := range c.slept {
			want := 30 * time.Millisecond
			if i == len(c.slept)-1 {
				want = 20 * time.Millisecond
			}
			if d != want {
				t.Fatalf("sleep %d = %v, want %v", i, d, want)
			}
		}
	})
	t.Run("a cadence above the limit is one sleep", func(t *testing.T) {
		var c fakeClock
		c.install(t)
		s := &spyTB{}
		For(s, Bound{What: "w", Quiet: time.Millisecond, Multiple: 20, Every: 5 * time.Second}, func() bool { return false })
		if !s.failed() {
			t.Fatalf("a condition that never held did not fail: %q", s.logs)
		}
		if want := "wait: w: not met within the 20ms bound (quiet 1ms x 20), 2 checks"; s.fatal != want {
			t.Errorf("failure = %q, want %q", s.fatal, want)
		}
		if len(c.slept) != 1 || c.slept[0] != 20*time.Millisecond {
			t.Errorf("sleeps = %v, want one of 20ms, the limit", c.slept)
		}
	})
	t.Run("a short bound is polled a tenth of itself", func(t *testing.T) {
		var c fakeClock
		c.install(t)
		s := &spyTB{}
		For(s, Bound{What: "w", Quiet: time.Millisecond, Multiple: 20}, func() bool { return false })
		if !s.failed() {
			t.Fatalf("a condition that never held did not fail: %q", s.logs)
		}
		if want := "wait: w: not met within the 20ms bound (quiet 1ms x 20), 11 checks"; s.fatal != want {
			t.Errorf("failure = %q, want %q", s.fatal, want)
		}
		if len(c.slept) != 10 || c.t != 20*time.Millisecond {
			t.Fatalf("sleeps %d, clock %v: want 10 sleeps of 2ms", len(c.slept), c.t)
		}
		for i, d := range c.slept {
			if d != 2*time.Millisecond {
				t.Fatalf("sleep %d = %v, want 2ms, a tenth of the bound", i, d)
			}
		}
	})
}
