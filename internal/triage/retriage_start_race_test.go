package triage

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// THE START'S ANSWER IS A SNAPSHOT UNDER THE LOCK (fix-server-battery-
// bound R1). StartReTriage and StartFingerprintReTriage register the run
// under retriMu, kick the project's lane, and answer the run's status.
// The lane's goroutine writes the same status under retriMu
// (retriageProgress after each chunk, the done write at the end), so an
// answer copied AFTER the lock's release is a data race with the lane.
//
// WHY THE PIN DRIVES THE LANE ITSELF: with the real lane the verdict
// rides the interleaving. The test goroutine's own later poll of
// retriMu hands the lane a happens-before edge that covers the start's
// read, so the race detector sees the race only when the lane's write
// lands before that poll (B's run saw it on some runs and not on
// others; the same mutant passed -count=3 against the real lane). Here
// the project's lane is pre-occupied (the kick only queues), and a
// stand-in lane goroutine publishes progress through the real
// retriageProgress in a loop, the way the lane's chunks do. After the
// start answers, the test loads (never stores to) an atomic counter and
// waits for TWO more publishes: the second one is a write that follows
// the start's answer in real time and has no synchronization edge from
// the test goroutine (a load does not release), so a read of run.status
// after the lock's release is flagged by -race on that write, every
// run. The fixed start reads only under the lock, and the detector is
// silent. Mutant: `st := run.status` moved back after the unlock reds
// both tests with `WARNING: DATA RACE` (write at retriageProgress, read
// at the Start). Without -race the pin sees nothing: the project's
// focused runner (just testf) always runs -race.

// publishLane starts the stand-in lane goroutine for defectID's run and
// answers a stop that joins it. The lane of project p1 is pre-occupied,
// so the kick queues behind it and no real pass runs.
func publishLane(t *testing.T, s *Service, project, defectID string) (published *atomic.Int64, stop func()) {
	t.Helper()
	s.retriMu.Lock()
	old := s.retriLanes
	s.retriLanes = map[string]*retriageLane{project: {running: true}}
	s.retriMu.Unlock()
	// THE PLANTED LANE IS RELEASED (fix-test-mechanics-batch-8): it never
	// lowers `running` by itself (no goroutine runs it), so the environment's
	// drain — registered before this, run after it — would wait out its
	// bound on a lane that cannot go idle. The release is the plant's
	// inverse: the map as it stood, with the queued kick that never ran.
	t.Cleanup(func() {
		s.retriMu.Lock()
		s.retriLanes = old
		s.retriMu.Unlock()
	})

	published = new(atomic.Int64)
	var halt atomic.Bool
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		var n int64
		for !halt.Load() {
			s.retriMu.Lock()
			run := s.retri[retriageKey(project, defectID)]
			s.retriMu.Unlock()
			if run == nil {
				runtime.Gosched()
				continue
			}
			n++
			s.retriageProgress(run, n, 0, 0)
			published.Add(1)
			runtime.Gosched()
		}
	}()
	return published, func() { halt.Store(true); wg.Wait() }
}

// awaitTwoPublishes waits (lock-free: loads only) for two progress
// writes after the one it reads first.
func awaitTwoPublishes(t *testing.T, published *atomic.Int64) {
	t.Helper()
	c0 := published.Load()
	deadline := time.Now().Add(30 * time.Second)
	for published.Load() < c0+2 {
		if time.Now().After(deadline) {
			t.Fatal("the stand-in lane never published progress")
		}
		runtime.Gosched()
	}
}

func TestStartFingerprintReTriageAnswersASnapshotUnderTheLock(t *testing.T) {
	e := newMatchEnv(t)
	e.seedResultFull(t, "r1", "c1", "failed", "boom start race", "at Start.Race.first (s.ts:1)")
	seedDefect(t, &e.consumerEnv, "d1", "p1", "new")
	published, stop := publishLane(t, e.svc, "p1", "d1")
	defer stop()

	fps := map[fpShape]string{{fpType: FPTypeTop, hash: "h-start-race"}: "d1"}
	st, err := e.svc.StartFingerprintReTriage(context.Background(), "human", "p1", "d1", "confirm", fps)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != ReTriageRunning {
		t.Fatalf("the start answers the registration's status: state = %q, want %q", st.State, ReTriageRunning)
	}
	awaitTwoPublishes(t, published)
}

func TestStartReTriageAnswersASnapshotUnderTheLock(t *testing.T) {
	e := newMatchEnv(t)
	e.seedResultFull(t, "r1", "c1", "failed", "boom start race", "at Start.Race.first (s.ts:1)")
	seedDefect(t, &e.consumerEnv, "d1", "p1", "new")
	published, stop := publishLane(t, e.svc, "p1", "d1")
	defer stop()

	st, err := e.svc.StartReTriage(context.Background(), "human", "p1", "d1", "rerun")
	if err != nil {
		t.Fatal(err)
	}
	if st.State != ReTriageRunning {
		t.Fatalf("the start answers the registration's status: state = %q, want %q", st.State, ReTriageRunning)
	}
	awaitTwoPublishes(t, published)
}
