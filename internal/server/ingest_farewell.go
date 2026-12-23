package server

// ingest_farewell.go — the two lines the end of a detached batch can print
// (openspec add-storage-backpressure, design section 3; the code review's
// D3): the batch's goroutine's `ingest: batch finished` (or `… without its
// client`) and the handler's `ingest: client went away; the accepted batch
// continues`. Decided off two reads in two goroutines they could contradict
// each other — a "continues" printed after a "finished" — in a window of
// two statements. The arbiter decides AND prints each line under one
// mutex, so every interleaving reads one story: a departure before the end
// prints "continues", then "finished without its client"; an end before the
// departure prints "finished", and the handler prints nothing.

import (
	"log/slog"
	"sync"
)

// batchFarewell arbitrates the end-of-batch lines of one detached ingest.
type batchFarewell struct {
	mu       sync.Mutex
	gone     bool // the client left before the batch's line printed
	finished bool // the batch's line printed
}

// depart marks the client's departure and prints the handler's line —
// unless the batch's line already printed (it says the batch ended;
// nothing is left to continue, nothing to say). The line prints under the
// mutex: a batch ending while it prints queues behind it and prints after.
func (f *batchFarewell) depart(log *slog.Logger, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.finished {
		return // the batch finished as the client left: nothing to write, nothing to say
	}
	f.gone = true
	log.Info("ingest: client went away; the accepted batch continues", args...)
}

// finish prints the batch's line: `ingest: batch finished without its
// client` when the client left before the end, `ingest: batch finished`
// otherwise. Printed under the mutex, in the order the story happened.
func (f *batchFarewell) finish(log *slog.Logger, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.finished = true
	if f.gone {
		log.Info("ingest: batch finished without its client", args...)
		return
	}
	log.Info("ingest: batch finished", args...)
}
