package storage

// s3_gate_test.go — the gate at the wire (openspec add-storage-backpressure,
// design section 9): pin 1 THE LIMIT HOLDS, pin 2 THE BOUNDED WAIT, pin 3
// READS NEVER WAIT, the multipart pin (design section 2) and THE RESERVATION
// (design section 1, its storage half: (*Gate).Reserve under a holder). The
// fake S3 is the backend; the real SDK client, gate and retryer run.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// keyOfWorker names a putEach key (the pins read a key's attempts back):
// worker w's i-th key; the first n%workers workers take one key more.
func keyOfWorker(prefix string, n, workers, w, i int) string {
	per, extra := n/workers, n%workers
	if w >= extra {
		return fmt.Sprintf("%s/%d-%d.json", prefix, w, i+per)
	}
	return fmt.Sprintf("%s/%d-%d.json", prefix, w, i)
}

// workerCount is how many keys worker w puts of n over workers.
func workerCount(n, workers, w int) int {
	per, extra := n/workers, n%workers
	if w < extra {
		return per + 1
	}
	return per
}

// putEach runs n puts from workers, each on its own key, and hands every
// answer to fn (concurrently; fn syncs its own).
func putEach(ctx context.Context, st *S3, prefix string, n, workers int, fn func(err error)) {
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < workerCount(n, workers, w); i++ {
				_, err := st.Put(ctx, keyOfWorker(prefix, n, workers, w, i), strings.NewReader("x"))
				fn(err)
			}
		}(w)
	}
	wg.Wait()
}

// putMany runs n puts from workers, each on its own key, and answers the
// first error (nil when every object landed).
func putMany(ctx context.Context, st *S3, prefix string, n, workers int) error {
	var mu sync.Mutex
	var first error
	putEach(ctx, st, prefix, n, workers, func(err error) {
		if err == nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if first == nil {
			first = err
		}
	})
	return first
}

// TestPin1TheLimitHolds: 200 puts from eight workers against a backend that
// delays every PUT 50ms, at max_inflight 2 — every object lands and the
// backend's high-water mark of concurrent writes is at most 2 (the gate's
// too). Mutant: the acquire removed, the high-water exceeds 2.
func TestPin1TheLimitHolds(t *testing.T) {
	st, fake := openFake(t, OpenOptions{MaxInflight: 2, InflightWait: 30 * time.Second})
	fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == "PUT" {
			return 50 * time.Millisecond
		}
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := putMany(ctx, st, "pin1", 200, 8); err != nil {
		t.Fatalf("a put failed under the bound: %v", err)
	}
	if n := fake.Count("PUT"); n != 200 {
		t.Errorf("the backend saw %d PUTs, want 200", n)
	}
	if hw := fake.WritesHighWater(); hw > 2 {
		t.Errorf("the backend's high-water of concurrent writes = %d, want at most 2", hw)
	}
	if hw := st.gate.HighWater(); hw > 2 {
		t.Errorf("the gate's high-water = %d, want at most 2", hw)
	}
	if st.gate.Inflight() != 0 {
		t.Errorf("slots left held after the run: %d", st.gate.Inflight())
	}
	t.Logf("200 puts landed; backend high-water %d, gate high-water %d, gate waits %d",
		fake.WritesHighWater(), st.gate.HighWater(), st.gate.Waited())
}

// TestPin2TheWaitIsBounded: one holder takes the only slot (inflight_wait
// 200ms); three more puts answer ErrBusy within about 200ms each and the
// backend receives nothing of them. Mutant: the wait unbounded, the puts
// wait for the holder.
func TestPin2TheWaitIsBounded(t *testing.T) {
	st, fake := openFake(t, OpenOptions{MaxInflight: 1, InflightWait: 200 * time.Millisecond})
	release, err := st.gate.Hold(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	type answer struct {
		err      error
		elapsed  time.Duration
		fromGate bool
	}
	var wg sync.WaitGroup
	answers := make([]answer, 3)
	for i := range answers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			start := time.Now()
			_, err := st.Put(ctx, fmt.Sprintf("pin2/%d.json", i), strings.NewReader("x"))
			var busy *BusyError
			answers[i] = answer{err: err, elapsed: time.Since(start), fromGate: errors.As(err, &busy)}
		}(i)
	}
	wg.Wait()
	for i, a := range answers {
		if !errors.Is(a.err, ErrBusy) {
			t.Errorf("put %d answered %v, want ErrBusy (nothing sent)", i, a.err)
			continue
		}
		if a.elapsed < 150*time.Millisecond || a.elapsed > 600*time.Millisecond {
			t.Errorf("put %d answered ErrBusy after %s, want about the 200ms wait", i, a.elapsed)
		}
	}
	if n := fake.Count("PUT"); n != 0 {
		t.Errorf("the backend received %d PUTs, want none", n)
	}
	// The refusal names its facts: the wait, the writes in flight, the bound.
	var busy *BusyError
	if !errors.As(answers[0].err, &busy) || busy.Wait != 200*time.Millisecond || busy.Inflight != 1 || busy.Limit != 1 {
		t.Errorf("the refusal's facts = %+v, want wait 200ms, inflight 1, limit 1", busy)
	}
	// The SDK refused it too: one attempt per refused put, no retry.
	for i := range answers {
		if n := fake.Attempts("PUT", fmt.Sprintf("/testorama/pin2/%d.json", i)); n != 0 {
			t.Errorf("put %d reached the backend %d times", i, n)
		}
	}
	t.Logf("three puts answered ErrBusy after %s, %s, %s; the backend saw nothing",
		answers[0].elapsed, answers[1].elapsed, answers[2].elapsed)
}

// TestPin3ReadsNeverQueueBehindWriters: the same holder; a Get and an Exists
// on the fast fake answer within milliseconds, never having taken a slot.
// Mutant: reads made to take slots, they wait.
func TestPin3ReadsNeverQueueBehindWriters(t *testing.T) {
	st, fake := openFake(t, OpenOptions{MaxInflight: 1, InflightWait: time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := st.Put(ctx, "pin3/a.txt", strings.NewReader("hello")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	waitedBefore := st.gate.Waited()
	release, err := st.gate.Hold(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	start := time.Now()
	rc, err := st.Get(ctx, "pin3/a.txt")
	if err != nil {
		t.Fatalf("get under a held gate: %v", err)
	}
	_ = rc.Close()
	getTook := time.Since(start)
	start = time.Now()
	ok, err := st.Exists(ctx, "pin3/a.txt")
	if err != nil || !ok {
		t.Fatalf("exists under a held gate = %v %v", ok, err)
	}
	headTook := time.Since(start)
	if getTook > 200*time.Millisecond || headTook > 200*time.Millisecond {
		t.Errorf("get took %s and exists %s under a held gate: reads waited", getTook, headTook)
	}
	if st.gate.Waited() != waitedBefore {
		t.Errorf("the reads waited at the gate: %d → %d", waitedBefore, st.gate.Waited())
	}
	if n := fake.Count("GET"); n != 1 {
		t.Errorf("GETs = %d, want 1 (the seed was a write)", n)
	}
	if n := fake.Count("HEAD"); n != 1 {
		t.Errorf("HEADs = %d, want 1", n)
	}
	t.Logf("get %s, exists %s under a held gate", getTook, headTook)
}

// TestMultipartUploadCountsByItsParts: one object above the multipart
// threshold (40 MiB: five 8 MiB parts) uploads at max_inflight 2 against a
// backend that delays every part 300ms — never more than two of its part
// requests are in flight at once, its control requests (the create and the
// complete POSTs) take their slots in turn, no part queues at the gate, and
// the object lands. Mutant: the five-at-a-time uploader restored, three of
// its parts queue at the gate (Waited rises; the object still lands under
// the part-wait rule — the design's "fails busy" is the inflight_wait form
// the rule replaced; recorded in the handoff).
func TestMultipartUploadCountsByItsParts(t *testing.T) {
	st, fake := openFake(t, OpenOptions{MaxInflight: 2, InflightWait: 5 * time.Second})
	fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == "PUT" && r.URL.Query().Has("partNumber") {
			return 300 * time.Millisecond
		}
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	big := bytes.Repeat([]byte("m"), 40*MiB)
	obj, err := st.Put(ctx, "mp/big.bin", bytes.NewReader(big))
	if err != nil {
		t.Fatalf("the multipart object failed: %v", err)
	}
	if obj.Size != int64(len(big)) {
		t.Errorf("size = %d", obj.Size)
	}
	if n := fake.Count("PUT"); n != 5 {
		t.Errorf("the object issued %d part PUTs, want 5", n)
	}
	if hw := fake.MethodHighWater("PUT"); hw > 2 {
		t.Errorf("%d of the object's parts were in flight at once, want at most 2", hw)
	}
	if hw := fake.MethodHighWater("POST"); hw > 1 {
		t.Errorf("%d of the object's control POSTs were in flight at once, want them in turn", hw)
	}
	if hw := fake.WritesHighWater(); hw > 2 {
		t.Errorf("the backend's high-water of concurrent writes = %d, want at most 2", hw)
	}
	if st.gate.Waited() != 0 {
		t.Errorf("%d of the object's own requests queued at the gate: the uploader's concurrency must be min(5, max_inflight)", st.gate.Waited())
	}
	if st.gate.Inflight() != 0 {
		t.Errorf("slots left held after the upload: %d", st.gate.Inflight())
	}
	t.Logf("40 MiB landed in 5 parts; part high-water %d, control POSTs %d, gate waits %d",
		fake.MethodHighWater("PUT"), fake.Count("POST"), st.gate.Waited())
}

// TestGateReserveUnderAHolder: THE RESERVATION's gate half (design section
// 1). Two holders hold every other slot of a 4-slot gate; a batch reserves
// k = 2 at once, the gate counts 4 in flight; a second reservation in the
// same window answers ErrBusy within the wait, holding nothing; the release
// returns both slots and a third reservation lands.
func TestGateReserveUnderAHolder(t *testing.T) {
	g := newGate(4, 200*time.Millisecond)
	ctx := context.Background()
	h1, err := g.Hold(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer h1()
	h2, err := g.Hold(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer h2()

	res, err := g.Reserve(ctx, 2)
	if err != nil {
		t.Fatalf("reserve under two holders: %v", err)
	}
	if res.K() != 2 || g.Inflight() != 4 || g.HighWater() != 4 {
		t.Errorf("k=%d inflight=%d high=%d, want 2 4 4", res.K(), g.Inflight(), g.HighWater())
	}
	bctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	start := time.Now()
	if _, err := g.Reserve(bctx, 2); !errors.Is(err, ErrBusy) {
		t.Fatalf("a second reservation under a full gate answered %v, want ErrBusy", err)
	}
	if el := time.Since(start); el < 150*time.Millisecond || el > 600*time.Millisecond {
		t.Errorf("the second reservation answered after %s, want about the 200ms wait", el)
	}
	if g.Inflight() != 4 {
		t.Errorf("the refused reservation changed the gate: inflight=%d, want 4", g.Inflight())
	}
	res.Release()
	res.Release() // idempotent
	if g.Inflight() != 2 {
		t.Errorf("after the release inflight=%d, want 2 (the holders)", g.Inflight())
	}
	res3, err := g.Reserve(ctx, 2)
	if err != nil {
		t.Fatalf("reserve after the release: %v", err)
	}
	res3.Release()
}

// TestGateReserveFloorsASpentWindow: THE RESERVATION's window is floored
// (the code review's D1). acquire reads a wait of zero or less as Hold's
// UNBOUNDED form, so a reservation whose window is spent at a later slot
// must answer ErrBusy there — never wait for the caller's context. Leg A,
// deterministic: a 2-slot gate at a 1ns wait, one slot held for good; a
// reservation of k = 2 takes the free slot on the fast path and meets the
// spent window at the second — ErrBusy at once, holding nothing, through
// Reserve and through Admit (the ingest's seam). Mutant: the floor removed,
// the admission waits the caller's 2s and answers the context's deadline.
// Leg B, the config-legal edge (the review's own reproduction): a 100ms
// wait, both slots held, one holder releasing at the window's edge: of 120
// trials every answer is ErrBusy within the wait, none the caller's.
func TestGateReserveFloorsASpentWindow(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for _, seam := range []string{"Reserve", "Admit"} {
		t.Run(seam, func(t *testing.T) {
			g := newGate(2, time.Nanosecond)
			release, err := g.Hold(context.Background()) // the holder never lets go
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			start := time.Now()
			var aerr error
			if seam == "Reserve" {
				_, aerr = g.Reserve(ctx, 2)
			} else {
				_, _, aerr = g.Admit(ctx, 2)
			}
			if !errors.Is(aerr, ErrBusy) {
				t.Fatalf("the admission answered %v after %s, want ErrBusy at the window's end", aerr, time.Since(start))
			}
			if el := time.Since(start); el > time.Second {
				t.Errorf("the admission answered after %s: it waited past the spent window", el)
			}
			var busy *BusyError
			if !errors.As(aerr, &busy) || busy.Inflight != 1 || busy.Limit != 2 {
				t.Errorf("the refusal's facts = %v, want the holder's 1 of 2", aerr)
			}
			if n := g.Inflight(); n != 1 {
				t.Errorf("slots held after the refusal: %d, want the holder's 1 alone (the aborted reservation returns what it took)", n)
			}
		})
	}

	// Leg B: the legal 100ms window, a holder releasing at its edge.
	const trials = 120
	var wg sync.WaitGroup
	errs := make(chan error, trials)
	for i := 0; i < trials; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			g := newGate(2, 100*time.Millisecond)
			h1, _ := g.Hold(context.Background())
			defer h1()
			h2, _ := g.Hold(context.Background())
			// The release lands within [−0.5, +1.5] ms of the deadline the
			// reservation is about to compute.
			time.AfterFunc(100*time.Millisecond+time.Duration(rand.Intn(2000)-500)*time.Microsecond, h2) //nolint:gosec // G404: the release time's jitter spreads a test's timing over the window's edge; it is no secret and needs no entropy
			bctx, bcancel := context.WithTimeout(context.Background(), time.Second)
			defer bcancel()
			start := time.Now()
			_, err := g.Reserve(bctx, 2)
			if err == nil {
				return // the window spared both slots: a legal outcome
			}
			if !errors.Is(err, ErrBusy) || time.Since(start) > 700*time.Millisecond {
				errs <- fmt.Errorf("the admission answered %w after %s, want ErrBusy within the 100ms window", err, time.Since(start))
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

// TestTheInflightGaugeFollowsTheReservation: the write gauge moves on a
// reservation's take and release, not only on a write's end (the code
// review's Q7). On an ingest-only process the reserved slots ARE the
// writes in flight: the admission of k = 2 on a 4-slot gate reports 2 at
// once (before any wire request), a write under the reservation leaves it
// 2 while the reservation stands, a refused second admission reports the
// gate as it is, and the release reports 0. Mutants: the take's report
// removed, the gauge is never written before the first write's end; the
// release's report removed, it reads 2 after the slots returned.
func TestTheInflightGaugeFollowsTheReservation(t *testing.T) {
	st, _ := openFake(t, OpenOptions{MaxInflight: 4, InflightWait: 200 * time.Millisecond})
	rep := newCountingReporter()
	SetWireReporter(st, rep)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if n, ok := rep.gauge(ClassWrite); ok {
		t.Fatalf("the gauge was reported before any take: write=%d", n)
	}
	bctx, release, err := st.gate.Admit(ctx, 2)
	if err != nil {
		t.Fatalf("admission: %v", err)
	}
	defer release()
	if n, _ := rep.gauge(ClassWrite); n != 2 {
		t.Fatalf("after the admission of k = 2 the write gauge reads %d, want 2 (the reservation's slots are the writes in flight)", n)
	}
	if _, err := st.Put(bctx, "gauge/one.json", strings.NewReader("x")); err != nil {
		t.Fatalf("a write under the reservation: %v", err)
	}
	if n, _ := rep.gauge(ClassWrite); n != 2 {
		t.Errorf("after a reserved write ended the gauge reads %d, want 2: the reservation still holds its slots", n)
	}
	// Two more admissions fill the gate; a third is refused and the abort
	// reports the gate as it stands (the refuser took nothing).
	h, _ := st.gate.Hold(ctx)
	defer h()
	_, rrelease, err := st.gate.Admit(ctx, 1)
	if err != nil {
		t.Fatalf("the second admission: %v", err)
	}
	defer rrelease()
	if _, _, err := st.gate.Admit(ctx, 1); !errors.Is(err, ErrBusy) {
		t.Fatalf("an admission into a full gate answered %v, want ErrBusy", err)
	}
	if n, _ := rep.gauge(ClassWrite); n != 4 {
		t.Errorf("after a refused admission the gauge reads %d, want 4 (the gate full, the refuser holding nothing)", n)
	}
	rrelease()
	h()
	release()
	if n, _ := rep.gauge(ClassWrite); n != 0 {
		t.Errorf("after the releases the gauge reads %d, want 0: the release must report", n)
	}
	if st.gate.Inflight() != 0 {
		t.Errorf("slots held at the end: %d", st.gate.Inflight())
	}
}

// TestReservationCarriesTheTransactionsWrites: THE RESERVATION end to end
// at the wire. Three holders take every slot but one of a 4-slot gate; a
// batch's admission reserves k = 1, its transaction's PUTs (two workers,
// twenty puts each) run under the stamped context and land with no ErrBusy
// and no wait at the GATE (the second worker waits on the reservation's own
// permit, which is the rule), the high-water at most max_inflight, and a
// second admission in the same window is refused (nothing written).
// Mutant: the stamp ignored, the writes take the gate's one free slot and
// the second worker queues at the gate (Waited rises, then ErrBusy).
func TestReservationCarriesTheTransactionsWrites(t *testing.T) {
	st, fake := openFake(t, OpenOptions{MaxInflight: 4, InflightWait: 300 * time.Millisecond})
	fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == "PUT" {
			return 30 * time.Millisecond
		}
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for i := 0; i < 3; i++ {
		h, err := st.gate.Hold(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer h()
	}

	bctx, release, err := st.gate.Admit(ctx, 1)
	if err != nil {
		t.Fatalf("admission: %v", err)
	}
	defer release()
	waitedBefore := st.gate.Waited()
	// The transaction's writes: two workers, forty puts, under the stamp.
	if err := putMany(bctx, st, "res", 40, 2); err != nil {
		t.Fatalf("a transaction write under the reservation failed: %v", err)
	}
	if st.gate.Waited() != waitedBefore {
		t.Errorf("the transaction's writes queued at the gate (%d → %d); they run under the reservation", waitedBefore, st.gate.Waited())
	}
	if hw := fake.WritesHighWater(); hw > 4 {
		t.Errorf("the backend's high-water = %d, want at most max_inflight 4", hw)
	}
	if hw := fake.MethodHighWater("PUT"); hw > 1 {
		t.Errorf("%d of the transaction's writes were in flight at once, want the reservation's k = 1", hw)
	}
	// A second batch in the same window: the admission 429, nothing written.
	_, _, err = st.gate.Admit(ctx, 1)
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("a second admission answered %v, want ErrBusy", err)
	}
	if n := fake.Count("PUT"); n != 40 {
		t.Errorf("the backend saw %d PUTs, want the first batch's 40 alone", n)
	}
	release()
	if st.gate.Inflight() != 3 {
		t.Errorf("after the release inflight=%d, want the three holders", st.gate.Inflight())
	}
}
