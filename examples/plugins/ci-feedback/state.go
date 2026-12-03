package main

// state.go — the plugin's persisted post evidence. One JSON file
// (atomic temp+rename writes, 0600): the recent event ids (delivery
// dedupe — the router is at-least-once) and one record per (project,
// testrun, target) carrying whether that surface already saw this run
// and how many transport attempts it burned.
//
// Correctness under the at-least-once contract does NOT rest on this
// file: a lost or stale record only forgets THAT a run posted — the
// existence probe against the CI API (check runs carry
// external_id = testorama:<run>; GitLab statuses are listed by the
// run-unique name <status_name>/<run> the engine composes)
// re-derives it before any post, so a replay, even across a crash
// between post and state save, never double-posts. The event-id ring
// is an optimization; the probe is the real replay guard.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// stateVersion guards future format changes (a future reader can
// migrate; today a mismatched version starts fresh).
const stateVersion = 1

// seenRingCap bounds the event-id dedupe ring (deliveries replay in
// order; 4096 ids is hours of headroom at CI cadence).
const seenRingCap = 4096

// runRecordCap bounds the per-run records: finished runs never change
// (the verdict snapshot is frozen), so the newest N runs are all the
// no-post memory the probe needs as a shortcut.
const runRecordCap = 2048

// target outcome values (the settled set — anything not settled gets
// re-attempted on the next delivery).
const (
	targetPosted  = "posted"
	targetNoRepo  = "no-repo"   // no target repo resolvable for the run
	targetNoSHA   = "no-commit" // no commit sha on the run
	targetRefused = "refused"   // terminal CI refusal (bad token, unknown repo/sha)
	targetGaveUp  = "gave-up"   // transport attempts exhausted — honest give-up
	targetSkipped = "no-target" // poster not configured at delivery time
)

// runRecord is one run's posting state across targets.
type runRecord struct {
	Order    int               `json:"order"`            // insertion sequence (FIFO prune)
	Outcome  map[string]string `json:"outcomes"`         // target ("github"/"gitlab") → settled outcome
	Attempts map[string]int    `json:"attempts"`         // target → transport attempts so far
	Detail   map[string]string `json:"detail,omitempty"` // target → last error/detail
}

// state is the persisted whole.
type state struct {
	Version   int                   `json:"version"`
	Seen      []string              `json:"seen"` // recent event ids, oldest first
	Runs      map[string]*runRecord `json:"runs"` // runKey(project\x00run) → record
	nextOrder int
}

// runKey namespaces run ids per project (a run id is only unique
// inside its project).
func runKey(project, runID string) string { return project + "\x00" + runID }

func newState() *state {
	return &state{Version: stateVersion, Seen: []string{}, Runs: map[string]*runRecord{},
		nextOrder: 1}
}

// seen records one event id (bounded ring; the oldest falls out).
func (s *state) seen(eventID string) {
	s.Seen = append(s.Seen, eventID)
	if len(s.Seen) > seenRingCap {
		s.Seen = s.Seen[len(s.Seen)-seenRingCap:]
	}
}

// hasSeen reports a known event id.
func (s *state) hasSeen(eventID string) bool {
	for _, id := range s.Seen {
		if id == eventID {
			return true
		}
	}
	return false
}

// run returns (creating on first sight) one run's record, pruning the
// FIFO tail when the bound is exceeded.
func (s *state) run(project, runID string) *runRecord {
	k := runKey(project, runID)
	r := s.Runs[k]
	if r == nil {
		r = &runRecord{Order: s.nextOrder, Outcome: map[string]string{},
			Attempts: map[string]int{}, Detail: map[string]string{}}
		s.nextOrder++
		s.Runs[k] = r
		if len(s.Runs) > runRecordCap {
			s.pruneRuns()
		}
	}
	return r
}

// pruneRuns drops the oldest records over the cap (runs are frozen at
// finish; old records only saved the probe a round trip).
func (s *state) pruneRuns() {
	type ke struct {
		key string
		or  int
	}
	over := len(s.Runs) - runRecordCap
	if over <= 0 {
		return
	}
	keep := make([]ke, 0, len(s.Runs))
	for k, r := range s.Runs {
		keep = append(keep, ke{k, r.Order})
	}
	// Partial selection by order (insertion sequence): drop `over`
	// oldest. A simple sort of ≤ runRecordCap+1 entries is cheap and
	// runs only on the boundary.
	for i := 0; i < len(keep); i++ {
		for j := i + 1; j < len(keep); j++ {
			if keep[j].or < keep[i].or {
				keep[i], keep[j] = keep[j], keep[i]
			}
		}
	}
	for _, e := range keep[:over] {
		delete(s.Runs, e.key)
	}
}

// settle records one target's final outcome for a run.
func (r *runRecord) settle(target, outcome, detail string) {
	r.Outcome[target] = outcome
	if detail == "" {
		delete(r.Detail, target)
	} else {
		r.Detail[target] = detail
	}
}

// settled reports whether the target has a terminal outcome (posted,
// refused, gave-up, or an unrecoverable no-*) for this run.
func (r *runRecord) settled(target string) (string, bool) {
	o, ok := r.Outcome[target]
	return o, ok
}

// --- the store ----------------------------------------------------------------

// stateStore loads and persists the evidence state (tests substitute
// an in-memory store; Save must make the write durable before
// returning — the ack that follows claims the evidence is on disk).
type stateStore interface {
	Load() (*state, error)
	Save(*state) error
}

// fileStateStore is the production store: one JSON file, written
// atomically (temp file + rename) with 0600.
type fileStateStore struct {
	path string
}

func (f *fileStateStore) Load() (*state, error) {
	raw, err := os.ReadFile(f.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return newState(), nil // first run
		}
		return nil, fmt.Errorf("read %s: %w", f.path, err)
	}
	var s state
	if err := json.Unmarshal(raw, &s); err != nil {
		// Corrupt (a truncated crash write the rename never shielded, a
		// hand edit): the file carries no usable evidence — start fresh.
		// Correctness never rests on it (the probe re-derives posted
		// runs); only the attempt counters are forgotten.
		return newState(), nil
	}
	if s.Version != stateVersion || s.Runs == nil {
		return newState(), nil // unknown format: fresh (same reasoning)
	}
	if s.Seen == nil {
		s.Seen = []string{}
	}
	return &s, nil
}

func (f *fileStateStore) Save(s *state) error {
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return fmt.Errorf("state dir: %w", err)
	}
	tmp := f.path + ".tmp"
	// Write + Sync + rename: the file's data must be on disk BEFORE the
	// rename publishes it — otherwise a crash can leave the new name
	// pointing at unwritten blocks, and Save's "durable before
	// returning" contract (the ack that follows claims the evidence is
	// on disk) would be a lie. (The rename itself stays atomic; a
	// fresh-start Load self-heals anything short of that.)
	fh, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) //nolint:gosec // G304: f.path is the operator's configuration: the credential's state_path (plugins.yaml, delivered by the host over config.deliver), else state.json under the host-provided TESTORAMA_PLUGIN_DIR (fix-lint-gosec, R-LG-4)
	if err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if _, err := fh.Write(raw); err != nil {
		_ = fh.Close() // an abort path: the write's own error is returned; the close only releases the descriptor (fix-lint-gosec, R-LG-2)
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := fh.Sync(); err != nil {
		_ = fh.Close() // an abort path: the sync's own error is returned; the close only releases the descriptor (fix-lint-gosec, R-LG-2)
		return fmt.Errorf("sync %s: %w", tmp, err)
	}
	if err := fh.Close(); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, f.path); err != nil {
		return fmt.Errorf("rename %s: %w", f.path, err)
	}
	return nil
}

// memStateStore is the in-memory store for tests.
type memStateStore struct {
	s   *state
	err error
}

func (m *memStateStore) Load() (*state, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.s == nil {
		return newState(), nil
	}
	return m.s, nil
}

func (m *memStateStore) Save(s *state) error {
	if m.err != nil {
		return m.err
	}
	m.s = s
	return nil
}
