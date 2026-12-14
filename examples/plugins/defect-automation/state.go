package main

// state.go — the plugin's persisted rule state. One JSON file (atomic
// temp+rename writes, 0600): the recent event ids (delivery dedupe —
// the router is at-least-once) and one tracker per (project, defect)
// carrying the consecutive-green streak, the run ids backing it (the
// evidence AND the idempotency key: a replayed run never counts twice),
// and the human-reopen exemption flag.
//
// Correctness under the at-least-once contract does NOT rest on this
// file: a lost or stale file only forgets PENDING evidence (a streak in
// flight), never an action — resolved defects are closed, and closed
// defects are never re-resolved (the open list does not contain them).
// The event-id ring is an optimization; the per-defect run-evidence set
// is the real replay guard.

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

// evidenceCap bounds the per-defect run-evidence list — the newest N
// runs are all the proof and all the idempotency the rule needs.
func evidenceCap(n int) int {
	if n < 1 {
		n = 1
	}
	if n > maxAutoResolveAfterRuns {
		return maxAutoResolveAfterRuns
	}
	return n
}

// defectTracker is one defect's automation state.
type defectTracker struct {
	Streak int      `json:"streak"` // consecutive green runs (evidence-backed)
	Runs   []string `json:"runs"`   // the run ids backing the streak (newest last)
	Exempt bool     `json:"exempt"` // human re-opened: no auto-resolve this lifetime
}

// state is the persisted whole.
type state struct {
	Version int                       `json:"version"`
	Seen    []string                  `json:"seen"` // recent event ids, oldest first
	Defects map[string]*defectTracker `json:"defects"`
}

// defectKey namespaces defect ids per project (a defect id is only
// unique inside its project — the cross-project law starts here).
func defectKey(project, defectID string) string { return project + "\x00" + defectID }

func newState() *state {
	return &state{Version: stateVersion, Seen: []string{}, Defects: map[string]*defectTracker{}}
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

// tracker returns (creating on first sight) one defect's tracker.
func (s *state) tracker(project, defectID string) *defectTracker {
	k := defectKey(project, defectID)
	t := s.Defects[k]
	if t == nil {
		t = &defectTracker{}
		s.Defects[k] = t
	}
	return t
}

// drop forgets one defect entirely (closed lifetime — the streak AND
// the exemption end with it).
func (s *state) drop(project, defectID string) {
	delete(s.Defects, defectKey(project, defectID))
}

// countRun records one green run in a defect's streak if not already
// counted (idempotent by run id). cap bounds the evidence list.
//
// INVARIANT (evicted-replay is inert): once a run id falls out of the
// capped Runs window it could be re-counted by a replayed delivery —
// but eviction requires cap distinct newer greens without a reset, so
// any live tracker holding a full window has Streak ≥ cap ≥ N. At that
// point the defect is either exempt (the bump changes nothing: exempt
// defects never resolve) or already resolved-and-dropped (the tracker
// is gone; the closed defect is never re-resolved). A re-count can
// never carry a defect ACROSS the resolve threshold it hadn't already
// crossed.
func (t *defectTracker) countRun(runID string, cap int) {
	for _, r := range t.Runs {
		if r == runID {
			return // replayed delivery: never count twice
		}
	}
	t.Streak++
	t.Runs = append(t.Runs, runID)
	if len(t.Runs) > cap {
		t.Runs = t.Runs[len(t.Runs)-cap:]
	}
}

// reset zeroes the streak (any failure of any linked case).
func (t *defectTracker) reset() {
	t.Streak = 0
	t.Runs = nil
}

// --- the store ----------------------------------------------------------------

// stateStore loads and persists the rule state (tests substitute an
// in-memory store; Save must make the write durable before returning —
// the ack that follows claims the evidence is on disk).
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
		// Correctness never rests on it (closed defects are never
		// re-resolved); only in-flight streaks are forgotten.
		return newState(), nil
	}
	if s.Version != stateVersion || s.Defects == nil {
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
	// pointing at unwritten blocks, and Save's "durable before returning"
	// contract (the ack that follows claims the evidence is on disk)
	// would be a lie. (The rename itself stays atomic; a fresh-start
	// Load self-heals anything short of that.)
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
