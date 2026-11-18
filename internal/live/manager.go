// Package live implements the SSE event stream (spec 05): one multiplexed
// stream per session, ids from the event_outbox, Last-Event-ID resume with
// resume:reset on window overflow, view-only testrun.progress (coalesced
// ≤1/s per testRun) and project.activity frames, and the heartbeat-timeout
// finish detection loop (spec 05 finish detection, reason: timeout).
package live

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/obs"
)

// Options tunes the live loops; zero values take the defaults.
type Options struct {
	// PollInterval is the outbox tail / progress poll interval (200ms).
	PollInterval time.Duration
	// Window is the event_outbox retention size (4096, spec 05).
	Window int
	// HeartbeatTimeout is the inactivity timeout for live testRuns (15m).
	HeartbeatTimeout time.Duration
	// SweepInterval is the finisher + prune interval (30s).
	SweepInterval time.Duration
	// Notify selects the outbox LISTEN/NOTIFY bridge mode ("auto" |
	// "on" | "off" — TESTORAMA_SSE_NOTIFY, openspec add-serverless-
	// deploy task 3). auto bridges on Postgres and keeps plain polling on
	// SQLite (honest degradation); on forces the bridge (config refuses a
	// sqlite DSN); off disables it everywhere. Empty = off (hand-built
	// Options keep the historical poll-only behavior).
	Notify string
	// Metrics feeds the testRun-duration histogram from the timeout
	// finisher (spec 11); nil = unmetered (bare-constructor tests).
	Metrics *obs.Metrics
}

const (
	defaultPoll     = 200 * time.Millisecond
	defaultWindow   = 4096
	defaultTimeout  = 15 * time.Minute
	defaultSweep    = 30 * time.Second
	progressMinSend = time.Second // testrun.progress coalescing bound
	activityEvery   = 2 * time.Second
	errStreakStop   = 5
)

// Frame is one SSE frame (view-only frames carry no id: they are not
// resumable — they never enter the outbox, spec 01/05).
type Frame struct {
	ID        string
	Event     string
	Data      []byte // pre-marshaled JSON
	ProjectID string
	TestRunID string
}

type subscriber struct {
	topics  map[string]struct{}
	since   string // Last-Event-ID seed; only the handler goroutine mutates
	sinceMu sync.Mutex
	ch      chan Frame
	done    chan struct{}
	once    sync.Once
}

func (s *subscriber) matches(f Frame) bool {
	if len(s.topics) == 0 {
		return true // no topics = all (an all-projects shape; the auth
		// middleware denies it to scoped keys before subscribing)
	}
	if _, ok := s.topics["*"]; ok {
		// Match-all. Subscribe normalizes mixed sets, so "*" here means
		// the set is exactly {"*"} — the global-stream shape the auth
		// middleware only lets unrestricted principals request.
		return true
	}
	if f.ProjectID != "" {
		if _, ok := s.topics["project."+f.ProjectID]; ok {
			return true
		}
	}
	if f.TestRunID != "" {
		if _, ok := s.topics["testrun."+f.TestRunID]; ok {
			return true
		}
	}
	return false
}

func (s *subscriber) close() { s.once.Do(func() { close(s.done) }) }

// Since returns the last sent event id (handler goroutine only).
func (s *subscriber) Since() string {
	s.sinceMu.Lock()
	defer s.sinceMu.Unlock()
	return s.since
}

// SetSince advances the resume cursor (handler goroutine only; the mutex
// keeps the race detector happy for future readers).
func (s *subscriber) SetSince(id string) {
	s.sinceMu.Lock()
	s.since = id
	s.sinceMu.Unlock()
}

// Frames is the frame channel (consume in the handler loop).
func (s *subscriber) Frames() <-chan Frame { return s.ch }

// Done closes when the subscriber is dropped (overflow/manager stop).
func (s *subscriber) Done() <-chan struct{} { return s.done }

type progressState struct {
	seq      int64 // last emitted result_seq
	total    int64 // last emitted total
	lastSent time.Time
	pending  bool
}

type activityState struct {
	lifecycle string
	seen      bool
}

// Manager owns the SSE hub, the outbox tailer, and the finisher loop.
type Manager struct {
	db  *db.DB
	opt Options
	log *slog.Logger

	mu      sync.Mutex
	subs    map[*subscriber]struct{}
	stopped bool
	errRun  int
	maxID   string // tailer high-water mark (lexically ordered ids)

	progMu    sync.Mutex
	progress  map[string]*progressState
	activity  map[string]activityState
	actSilent time.Time // last activity-frame emission time (rate cap)

	// waker is the bridge's wake channel (nil unless the notify bridge
	// is armed — bridge.go); notified counts notifications received.
	waker    wake
	notified atomic.Int64
}

// New builds the manager.
func New(d *db.DB, opt Options) *Manager {
	if opt.PollInterval <= 0 {
		opt.PollInterval = defaultPoll
	}
	if opt.Window <= 0 {
		opt.Window = defaultWindow
	}
	if opt.HeartbeatTimeout <= 0 {
		opt.HeartbeatTimeout = defaultTimeout
	}
	if opt.SweepInterval <= 0 {
		opt.SweepInterval = defaultSweep
	}
	m := &Manager{db: d, opt: opt, log: slog.Default(),
		subs: map[*subscriber]struct{}{}, progress: map[string]*progressState{},
		activity: map[string]activityState{}}
	if m.bridgeEnabled() {
		m.waker = newWake()
	}
	return m
}

// Start testRuns the poll and sweep loops until ctx is canceled. The
// tailer cursor is initialized to the current outbox max FIRST — otherwise
// the first poll would replay the whole retained window as live frames to
// every subscriber connected since boot. The loops also stop themselves
// after repeated DB failures (tests close the DB under the manager; a lone
// reader should not spin forever).
func (m *Manager) Start(ctx context.Context) {
	m.initCursor(ctx)
	go m.tailLoop(ctx)
	go m.loop(ctx, m.opt.SweepInterval, m.sweepOnce)
	// The outbox bridge (add-serverless-deploy task 3): armed AFTER the
	// loops — the trigger ensure is best-effort DDL and the listener is a
	// latency path; polling already carries correctness meanwhile.
	m.startBridge(ctx)
}

// initCursor seeds the tailer high-water mark from the outbox (best effort:
// on error the tailer starts at the oldest retained event, the previous
// behavior).
func (m *Manager) initCursor(ctx context.Context) {
	var max sql.NullString
	if err := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
		`SELECT MAX(id) FROM event_outbox`)).Scan(&max); err != nil {
		m.log.Warn("live tailer cursor init failed; tailing from the oldest retained event", "err", err.Error())
		return
	}
	m.mu.Lock()
	m.maxID = max.String
	m.mu.Unlock()
}

// tailLoop is the outbox tail's driver: the poll ticker every
// PollInterval (the correctness fallback — a missed notification must
// never lose a frame) OR the bridge's wake channel the moment another
// instance commits outbox rows (bridge.go — near-instant cross-instance
// fan-out). The wake is coalesced (buffered 1) and drained before each
// pass so a burst of notifications costs one tail query.
func (m *Manager) tailLoop(ctx context.Context) {
	t := time.NewTicker(m.opt.PollInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-m.drainWake():
		}
		if ctx.Err() != nil {
			return
		}
		if err := m.pollOnce(ctx); err != nil {
			m.noteErr(err)
			if m.isStopped() {
				return
			}
			continue
		}
		m.clearErrs()
	}
}

// drainWake returns the bridge wake channel when armed and drains any
// pending signal left over from the previous pass (a nil channel blocks
// forever in select — the bridge-less manager skips the case entirely).
func (m *Manager) drainWake() <-chan struct{} {
	if m.waker == nil {
		return nil
	}
	select {
	case <-m.waker:
	default:
	}
	return m.waker
}

func (m *Manager) loop(ctx context.Context, every time.Duration, fn func(context.Context) error) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := fn(ctx); err != nil {
				m.noteErr(err)
				if m.isStopped() {
					return
				}
				continue
			}
			m.clearErrs()
		}
	}
}

func (m *Manager) noteErr(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errRun++
	if m.errRun == errStreakStop {
		m.stopped = true
		m.log.Error("live manager stopping after repeated failures", "err", err.Error())
		m.closeSubsLocked()
	}
}

func (m *Manager) clearErrs() {
	m.mu.Lock()
	m.errRun = 0
	m.mu.Unlock()
}

func (m *Manager) isStopped() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stopped
}

func (m *Manager) closeSubsLocked() {
	for sub := range m.subs {
		sub.close()
	}
}

// Subscribe registers a subscriber (topics: project.<id> / testRun.<id> / "*";
// empty = all) seeded with the client's Last-Event-ID.
//
// "*" semantics are explicit: "*" (or an empty list) is match-all and is
// only legitimate for an unrestricted principal — the auth middleware
// rejects those shapes for scoped keys. A set MIXING "*" with explicit
// topics ("*,project.mine") is a scoped subscription trying to widen
// itself into a global stream (matches() treats any set holding "*" as
// match-all); that is an error here and "*" is stripped at this boundary
// so the subscriber matches ONLY the explicit topics. Defense in depth:
// no caller bug or middleware regression can turn a mixed set into a
// cross-project leak.
func (m *Manager) Subscribe(topics []string, lastEventID string) *subscriber {
	set := make(map[string]struct{}, len(topics))
	for _, t := range topics {
		if t != "" {
			set[t] = struct{}{}
		}
	}
	if _, star := set["*"]; star && len(set) > 1 {
		m.log.Warn("live subscribe: '*' mixed with explicit topics; " +
			"stripping '*' so the set cannot match all")
		delete(set, "*")
	}
	sub := &subscriber{topics: set, since: lastEventID, ch: make(chan Frame, 1024), done: make(chan struct{})}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopped {
		sub.close()
		return sub
	}
	m.subs[sub] = struct{}{}
	return sub
}

// Unsubscribe removes the subscriber.
func (m *Manager) Unsubscribe(sub *subscriber) {
	m.mu.Lock()
	delete(m.subs, sub)
	m.mu.Unlock()
	sub.close()
}

func (m *Manager) broadcast(f Frame) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for sub := range m.subs {
		if !sub.matches(f) {
			continue
		}
		select {
		case sub.ch <- f:
		default:
			// Overflow: drop the subscriber; the client reconnects with
			// Last-Event-ID and replays from the outbox (spec 05).
			m.log.Warn("sse subscriber overflow; closing for reconnect")
			sub.close()
			delete(m.subs, sub)
		}
	}
}

// pollOnce tails the outbox, then diffs live-testRun counters for
// testrun.progress and outbox testRun events for project.activity.
func (m *Manager) pollOnce(ctx context.Context) error {
	if err := m.tail(ctx); err != nil {
		return err
	}
	if err := m.emitProgress(ctx); err != nil {
		return err
	}
	return nil
}

// tailBatch bounds one tail poll's broadcast batch (and its scan): the
// cursor-exhaustion rule below compares against it by name.
const tailBatch = 1000

// tail reads new outbox rows past the high-water mark, broadcasts them,
// and derives project.activity summaries from testRun lifecycle events.
// Frames of HIDDEN runs are never broadcast (openspec add-deletion-hiding:
// hidden entities vanish from SSE): the read itself filters them — the
// cursor still advances past skipped rows, so an unhide never replays the
// hidden period (the unhide event itself rides the stream).
//
// FRAME COALESCING (fix-b5-tier3, B5-06): per-result result.ingested rows
// never ride the wire — the SQL filter (not a Go-side skip) drops them, so
// one poll can LEAP past a 50k-row commit burst instead of paging 1,000
// rows per 200ms tick. The one summary frame per committed batch is
// batch.ingested (emitted after the per-result rows in the same tx, so its
// id carries the cursor past the whole burst); testrun.progress keeps
// ticking counters ≤1/s. The rows themselves stay in the outbox for the
// DIRECT tailers (triage consumer, notify router, tracker plane) and for
// the replay window's honesty.
//
// CURSOR EXHAUSTION (fix-ledger-go, the tier-3 note): the cursor used to
// move only on broadcast rows, so a poll whose scan returned ONLY
// filtered rows (a standing result.ingested burst, a hidden run's span)
// re-scanned them on every tick — the tail's steady-state cost scaled
// with the burst, forever (measured: 4ms/poll over a 50k burst on
// SQLite, worse on Postgres round trips). The fix rides the SAME single
// statement: the query unions one sentinel row carrying the table's
// MAX(id) — the scan boundary in this statement's snapshot, so no
// between-statements commit can be leapt over (ULIDs are time-ordered
// with same-millisecond randomness; a separate MAX query could skip a
// visible row committed in between with a smaller id). A batch that did
// NOT fill the limit exhausted the table in that snapshot: every row
// past the last visible one was examined and filtered, so the cursor
// may advance to the sentinel's max — skipped rows can never become
// visible (an unhide rides its own event), and never re-scanning them
// is the point. A FULL batch may have unexamined visible rows past it;
// only its last visible id advances the cursor then.
func (m *Manager) tail(ctx context.Context) error {
	m.mu.Lock()
	cursor := m.maxID
	m.mu.Unlock()
	rows, err := m.db.Read.QueryContext(ctx, m.db.Rebind(
		`WITH visible AS (
			SELECT e.id, e.event_type, e.project_id, e.testrun_id, e.actor, e.payload
			FROM event_outbox e WHERE e.id > ?
			AND e.event_type <> ?
			AND (e.testrun_id = '' OR NOT EXISTS
				(SELECT 1 FROM testruns h WHERE h.id = e.testrun_id AND h.hidden = 1))
			ORDER BY e.id LIMIT `+strconv.Itoa(tailBatch)+`)
		SELECT id, event_type, project_id, testrun_id, actor, payload FROM visible
		UNION ALL
		SELECT '', '', '', '', '', COALESCE(MAX(id), '') FROM event_outbox
		ORDER BY id`),
		cursor, events.ResultIngested)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	type evt = outboxEvt
	var batch []outboxEvt
	scanMax := cursor // the table's max id in this statement's snapshot
	for rows.Next() {
		var e outboxEvt
		if err := rows.Scan(&e.id, &e.typ, &e.project, &e.testRun, &e.actor, &e.payload); err != nil {
			return err
		}
		if e.id == "" { // the sentinel row: e.payload carries the scan boundary
			scanMax = e.payload
			continue
		}
		batch = append(batch, e)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, e := range batch {
		data := payloadMap(e.payload)
		data["type"] = e.typ
		if e.actor != "" {
			data["actor"] = e.actor
		}
		if e.project != "" {
			data["project"] = e.project
		}
		if e.testRun != "" {
			data["testrun"] = e.testRun
		}
		raw, merr := json.Marshal(data)
		if merr != nil {
			continue
		}
		m.broadcast(Frame{ID: e.id, Event: e.typ, Data: raw, ProjectID: e.project, TestRunID: e.testRun})
	}
	// project.activity (view-only feed badge) rides testRun lifecycle events;
	// emitted after the batch so the tail loop never blocks on per-event
	// enrichment reads.
	for _, e := range batch {
		if e.typ == events.TestRunStarted || e.typ == events.TestRunFinished || e.typ == events.TestRunClosedEvent {
			m.emitActivity(e)
		}
	}
	if n := len(batch); n > 0 {
		m.mu.Lock()
		if batch[n-1].id > m.maxID {
			m.maxID = batch[n-1].id
		}
		// CURSOR EXHAUSTION (see tail's doc): an under-limit batch
		// exhausted the table in this statement's snapshot — the filtered
		// rows past the last visible one were examined and are safe to
		// skip forever (and skipping them is the point).
		if n < tailBatch && scanMax > m.maxID {
			m.maxID = scanMax
		}
		m.mu.Unlock()
	} else if scanMax > cursor {
		// No visible row at all this poll, but the scan still walked the
		// table (the sentinel proves exhaustion): advance past the pure
		// filtered span or every future tick re-scans it.
		m.mu.Lock()
		if scanMax > m.maxID {
			m.maxID = scanMax
		}
		m.mu.Unlock()
	}
	return nil
}

// payloadMap decodes an outbox payload into a non-nil map. Payloads may be
// "null" (e.g. testrun.closed carries no payload) or non-object legacy
// rows — those become empty maps so routing fields can still be merged.
func payloadMap(payload string) map[string]any {
	data := map[string]any{}
	if err := json.Unmarshal([]byte(payload), &data); err != nil || data == nil {
		return map[string]any{}
	}
	return data
}

// highWater returns the tailer cursor (also used as the resume baseline).
func (m *Manager) highWater() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.maxID
}

// MaxID returns the current high-water mark (connection-time snapshot).
func (m *Manager) MaxID() string { return m.highWater() }

// outboxEvt is one tailer row.
type outboxEvt struct {
	id, typ, project, testRun, actor, payload string
}

// emitActivity sends one project.activity summary (view-only feed badge,
// rate-capped) for a testRun lifecycle transition observed on the outbox.
// The summary is built from the outbox row alone — no per-event DB read in
// the tail loop (counters/verdict refresh comes from the next list fetch).
func (m *Manager) emitActivity(e outboxEvt) {
	m.progMu.Lock()
	if time.Since(m.actSilent) < activityEvery {
		m.progMu.Unlock()
		return
	}
	m.actSilent = time.Now()
	m.progMu.Unlock()
	if e.project == "" || e.testRun == "" {
		return
	}
	kind := "finished"
	switch e.typ {
	case events.TestRunStarted:
		kind = "started"
	case events.TestRunClosedEvent:
		kind = "closed"
	}
	payload := payloadMap(e.payload)
	summary := map[string]any{"kind": kind, "testrunId": e.testRun}
	if ref, ok := payload["externalRef"].(string); ok && ref != "" {
		summary["externalRef"] = ref
	}
	if title, ok := payload["title"].(string); ok && title != "" {
		summary["title"] = title
	}
	if reason, ok := payload["reason"].(string); ok && reason != "" {
		summary["reason"] = reason
	}
	m.broadcast(Frame{Event: "project.activity", Data: mustJSON(summary), ProjectID: e.project, TestRunID: e.testRun})
}

// emitProgress diffs live-testRun counters and sends coalesced
// testrun.progress frames (≤1/s per testRun; pending diffs always flush).
func (m *Manager) emitProgress(ctx context.Context) error {
	// Full counters ride the frame (add-ui-complete): the testRuns table
	// patches rows in place from the payload — total alone could not tick
	// the status counters or pass rate.
	rows, err := m.db.Read.QueryContext(ctx, m.db.Rebind(
		`SELECT id, project_id, result_seq, cnt_total, cnt_passed, cnt_failed,
		        cnt_broken, cnt_skipped, cnt_unknown
		 FROM testruns WHERE lifecycle = 'live' AND hidden = 0`))
	if err != nil {
		return err
	}
	type liveTestRun struct {
		id, project                                   string
		seq, total                                    int64
		passed, failed, broken, skipped, unknownCount int64
	}
	var live []liveTestRun
	for rows.Next() {
		var l liveTestRun
		if err := rows.Scan(&l.id, &l.project, &l.seq, &l.total,
			&l.passed, &l.failed, &l.broken, &l.skipped, &l.unknownCount); err != nil {
			_ = rows.Close()
			return err
		}
		live = append(live, l)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	m.progMu.Lock()
	seen := map[string]bool{}
	for _, l := range live {
		seen[l.id] = true
		st, ok := m.progress[l.id]
		if !ok {
			m.progress[l.id] = &progressState{seq: l.seq, total: l.total, lastSent: time.Now()}
			continue // baseline; emit on the next change
		}
		if st.seq != l.seq || st.total != l.total {
			st.pending = true
		}
		if st.pending && time.Since(st.lastSent) >= progressMinSend {
			st.seq, st.total, st.pending = l.seq, l.total, false
			st.lastSent = time.Now()
			f := Frame{Event: "testrun.progress", TestRunID: l.id, ProjectID: l.project,
				Data: mustJSON(map[string]any{"testrun": l.id, "project": l.project, "seq": l.seq, "total": l.total,
					"passed": l.passed, "failed": l.failed, "broken": l.broken,
					"skipped": l.skipped, "unknown": l.unknownCount})}
			m.progMu.Unlock()
			m.broadcast(f)
			m.progMu.Lock()
		}
	}
	for id := range m.progress {
		if !seen[id] {
			delete(m.progress, id)
		}
	}
	m.progMu.Unlock()
	return nil
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
