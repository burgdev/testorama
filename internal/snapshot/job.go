package snapshot

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Debounce is the design's settle window: mutations must stop for this
// long before a snapshot is written, so a burst of triage edits coalesces
// into one version instead of one version per keystroke batch.
const Debounce = 30 * time.Second

// PollInterval is the job's tick cadence (the ops registry schedules the
// job at this interval; a mutation settles into a snapshot after at most
// debounce + one interval).
const PollInterval = 15 * time.Second

// JobName is the ops-registry job name (audit rows, job.finished events).
const JobName = "state-snapshot"

// pending tracks a project's dirty state between ticks.
type pending struct {
	fp    string // cheap fingerprint at first sight of this state
	since time.Time
}

// Debouncer is the event-driven snapshot writer's settle engine. The
// "subscription" is a cheap-fingerprint poll of every snapshotted table
// (counts + max timestamps — any insert, update or DELETE moves it,
// without coupling to audit action names); a changed fingerprint arms the
// project, and once it has been stable for the debounce window the
// snapshot is serialized and written as the next meta/{project}/state-v{n}
// version. The full content hash (stored in the pointer) suppresses
// no-op writes when the cheap fingerprint moved but the content did not.
//
// Single writer: the registry runs this behind the jobs DB lease, so any
// number of worker processes share the lane with exactly one executor —
// the in-memory pending map never races a second writer.
type Debouncer struct {
	ser      *Serializer
	store    *Store
	debounce time.Duration
	now      func() time.Time

	mu      sync.Mutex
	pending map[string]pending
}

// NewDebouncer builds the settle engine (tests shrink the debounce window
// and pin the clock).
func NewDebouncer(ser *Serializer, store *Store, debounce time.Duration, now func() time.Time) *Debouncer {
	if debounce <= 0 {
		debounce = Debounce
	}
	if now == nil {
		now = time.Now
	}
	return &Debouncer{ser: ser, store: store, debounce: debounce, now: now, pending: map[string]pending{}}
}

// Tick is one poll pass — the ops job's Run. It is also callable directly
// (`job run state-snapshot`) for operators who want a pass now. The
// returned map is the job summary (audit row + job.finished payload).
func (d *Debouncer) Tick(ctx context.Context) (map[string]any, error) {
	projects, err := Projects(ctx, d.ser.d)
	if err != nil {
		return nil, err
	}
	summary := map[string]any{"job": JobName, "checked": len(projects), "written": 0, "versions": map[string]int{}}
	for _, project := range projects {
		v, err := d.tickProject(ctx, project)
		if err != nil {
			return summary, fmt.Errorf("snapshot: project %s: %w", project, err)
		}
		if v > 0 {
			summary["written"] = summary["written"].(int) + 1
			summary["versions"].(map[string]int)[project] = v
		}
	}
	return summary, nil
}

// tickProject advances one project's state machine. Returns the version
// written this pass (0 = nothing written).
func (d *Debouncer) tickProject(ctx context.Context, project string) (int, error) {
	fp, err := d.ser.CheapFingerprint(ctx, project)
	if err != nil {
		return 0, err
	}
	d.mu.Lock()
	pend, armed := d.pending[project]
	if !armed || pend.fp != fp {
		// Fresh (or changed-again) dirt: (re)arm the debounce window.
		d.pending[project] = pending{fp: fp, since: d.now()}
		d.mu.Unlock()
		return 0, nil
	}
	d.mu.Unlock()
	if d.now().Sub(pend.since) < d.debounce {
		return 0, nil // still settling — a later tick fires the write
	}
	snap, err := d.ser.Serialize(ctx, project)
	if err != nil {
		return 0, err // e.g. ErrTooLarge — loud, lands in the audit row
	}
	ptr, err := d.store.Pointer(ctx, project)
	if err != nil {
		return 0, err
	}
	if ptr != nil && ptr.Fingerprint == ContentHash(snap.Sections) {
		// Cheap fingerprint moved, content identical (e.g. a patterns
		// view resolving differently): spend no version, just disarm.
		d.mu.Lock()
		delete(d.pending, project)
		d.mu.Unlock()
		return 0, nil
	}
	v, _, err := d.store.Write(ctx, project, snap)
	if err != nil {
		return 0, err
	}
	d.mu.Lock()
	delete(d.pending, project)
	d.mu.Unlock()
	return v, nil
}
