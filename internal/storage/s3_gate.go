package storage

// s3_gate.go — the write gate at the wire (openspec add-storage-backpressure,
// design section 1): one Gate per *S3, hence per process, bounding the
// storage WRITES in flight. A Put is not one request (five 8 MiB parts at a
// time above 16 MiB) and the SDK's retries are new requests, so a gate
// around the Storage method would bound CALLERS, not writes: the gate sits
// under the S3 client's transport (s3_wire.go), and classifies by METHOD —
// PUT, POST (the multipart's create and complete) and DELETE take a slot,
// GET and HEAD never do (reads take no slot and never wait: a burst of
// report refreshes must not make an ingest answer 429 for a read load).

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

// The gate's two classes on the in-flight gauge.
const (
	ClassWrite = "write"
	ClassRead  = "read"
)

// Gate bounds the concurrent storage writes per process.
type Gate struct {
	limit int
	wait  time.Duration
	slots chan struct{}
	// report is the wire plane's reporter slot (set by openS3With through
	// observed): the in-flight gauge moves on a reservation's take and
	// release too, not only on a write's (the code review's Q7). nil: a bare
	// gate reports nothing.
	report *reporterSlot

	inflight atomic.Int64 // slots held now (the write gauge)
	high     atomic.Int64 // the high-water mark of slots held (the tests read it)
	waited   atomic.Int64 // acquisitions that found no free slot at once
}

// newGate builds a gate of limit slots; a wait of 0 or less means the
// default (the caller passes the configured inflight_wait, validated at
// boot to be 100ms or more; the zero value is the config default).
func newGate(limit int, wait time.Duration) *Gate {
	if limit < 1 {
		limit = 1
	}
	if wait <= 0 {
		wait = DefaultInflightWait
	}
	return &Gate{limit: limit, wait: wait, slots: make(chan struct{}, limit)}
}

// Limit is the bound ([storage] max_inflight).
func (g *Gate) Limit() int { return g.limit }

// Wait is the bounded wait a write gives the gate ([storage] inflight_wait).
func (g *Gate) Wait() time.Duration { return g.wait }

// Inflight is the count of slots held now.
func (g *Gate) Inflight() int64 { return g.inflight.Load() }

// HighWater is the most slots ever held at once.
func (g *Gate) HighWater() int64 { return g.high.Load() }

// Waited is the count of acquisitions that found no free slot at once (a
// part of ONE multipart upload never counts here: its uploader's
// concurrency is the limit, so its parts take their slots in turn).
func (g *Gate) Waited() int64 { return g.waited.Load() }

// observed hands the gate the wire plane's reporter slot, so its gauge
// follows a reservation's take and release (an ingest-only process reads
// its reserved slots while the transaction runs). Set once at construction.
func (g *Gate) observed(report *reporterSlot) { g.report = report }

// reportInflight reports the write class's in-flight count (nil-safe).
func (g *Gate) reportInflight() {
	if g.report != nil {
		g.report.inflight(ClassWrite, g.Inflight())
	}
}

// acquire takes one slot, waiting at most wait (0: until ctx ends). It
// answers a *BusyError when no slot came in time, or ctx's own error when
// the caller's context ended first (never a verdict).
func (g *Gate) acquire(ctx context.Context, wait time.Duration) error {
	// The fast path: a free slot at once.
	select {
	case g.slots <- struct{}{}:
		g.entered()
		return nil
	default:
	}
	g.waited.Add(1)
	if wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case g.slots <- struct{}{}:
			g.entered()
			return nil
		case <-timer.C:
			return &BusyError{Wait: wait, Inflight: int(g.inflight.Load()), Limit: g.limit}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	select {
	case g.slots <- struct{}{}:
		g.entered()
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// release returns one slot.
func (g *Gate) release() {
	g.inflight.Add(-1)
	<-g.slots
}

func (g *Gate) entered() {
	n := g.inflight.Add(1)
	for {
		h := g.high.Load()
		if n <= h || g.high.CompareAndSwap(h, n) {
			return
		}
	}
}

// Hold takes one slot and returns its release: the tests' holder, and any
// caller that must keep a writer's place (a wait of 0 holds until ctx ends).
func (g *Gate) Hold(ctx context.Context) (func(), error) {
	if err := g.acquire(ctx, 0); err != nil {
		return nil, err
	}
	var once sync.Once
	return func() { once.Do(g.release) }, nil
}

// Reservation is k slots of the gate held for one batch's transaction (the
// admission, design section 1): the transaction's own writes take the
// reservation's permits instead of the gate's wait, so they are never
// refused and never park the writer on a slot. The permits are k because
// the uploader's concurrency is k under the gate.
type Reservation struct {
	gate    *Gate
	permits chan struct{}
	k       int
	once    sync.Once
}

// K is the count of slots the reservation holds.
func (r *Reservation) K() int { return r.k }

// Ctx returns ctx stamped with the reservation: every S3 request derived
// from it (the SDK carries the operation context to the wire) takes one of
// the reservation's permits.
func (r *Reservation) Ctx(ctx context.Context) context.Context {
	return context.WithValue(ctx, reservationKey{}, r)
}

// Release returns the slots to the gate (idempotent). The gauge moves with
// them: the reservation's end is a write-class change the reporter must see.
func (r *Reservation) Release() {
	r.once.Do(func() {
		for i := 0; i < r.k; i++ {
			r.gate.release()
		}
		r.gate.reportInflight()
	})
}

// acquire takes one permit, waiting until one is free or ctx ends (a
// permit is the reservation's own: no busy answer exists here).
func (r *Reservation) acquire(ctx context.Context) error {
	select {
	case <-r.permits:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Reservation) release() { r.permits <- struct{}{} }

type reservationKey struct{}

// reservationFrom reads the stamp.
func reservationFrom(ctx context.Context) *Reservation {
	r, _ := ctx.Value(reservationKey{}).(*Reservation)
	return r
}

// Reserve takes k slots with the gate's bounded wait, all-or-nothing: a
// *BusyError (nothing held) when the gate cannot spare k in time. k is
// clamped to [1, limit]. The window is ONE deadline for the whole k: a
// slot whose remainder is zero or less meets a SPENT window and answers
// ErrBusy there — never acquire's zero form, which is Hold's unbounded
// wait (the code review's D1: an earlier timed slot of the same
// reservation can end at the deadline's edge and leave the next one
// nothing). The refusal's Inflight counts the OTHER writers' slots; the
// gauge moves with the take, the release and an abort alike.
func (g *Gate) Reserve(ctx context.Context, k int) (*Reservation, error) {
	if k < 1 {
		k = 1
	}
	if k > g.limit {
		k = g.limit
	}
	deadline := time.Now().Add(g.wait)
	held := 0
	aborted := func(err error) (*Reservation, error) {
		// An aborted reservation returns what it took.
		for ; held > 0; held-- {
			g.release()
		}
		g.reportInflight()
		return nil, err
	}
	for held < k {
		remain := time.Until(deadline)
		if remain <= 0 {
			// The window is spent: acquire's zero form is Hold's unbounded
			// wait, never the admission's.
			return aborted(&BusyError{Wait: g.wait, Inflight: int(g.Inflight()) - held, Limit: g.limit})
		}
		if err := g.acquire(ctx, remain); err != nil {
			var busy *BusyError
			if errors.As(err, &busy) && held > 0 {
				busy.Inflight -= held // this reservation's provisional slots are no other writer's
			}
			return aborted(err)
		}
		held++
	}
	held = 0 // the reservation owns the slots from here
	r := &Reservation{gate: g, permits: make(chan struct{}, k), k: k}
	for i := 0; i < k; i++ {
		r.permits <- struct{}{}
	}
	g.reportInflight()
	return r, nil
}

// AdmitFunc is the ingest's admission seam (ingest.Options.Admit): it
// reserves k slots for a batch's transaction, returns the context its
// writes run under and the release, or a *BusyError (the admission 429,
// nothing written). A nil AdmitFunc admits without a gate.
type AdmitFunc func(ctx context.Context, k int) (context.Context, func(), error)

// Admit is the gate's AdmitFunc: Reserve, then the stamped context and the
// release.
func (g *Gate) Admit(ctx context.Context, k int) (context.Context, func(), error) {
	r, err := g.Reserve(ctx, k)
	if err != nil {
		return ctx, nil, err
	}
	return r.Ctx(ctx), r.Release, nil
}
