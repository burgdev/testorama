// The tracker plane: the async engine behind the tracker surface.
//
// OUT (defect → tracker): an event_outbox tailer (its own cursor, the
// triage consumer's lane) watches defect.created / defect.state_changed
// and enqueues tracker_jobs per applicable definition — create-on-
// transition, comment/close on transition. Enqueueing happens AFTER the
// triage transaction committed, so a tracker outage can never fail or
// slow a defect mutation: failures land on the job row (visible status).
//
// IN (tracker → defect): HandleWebhook (webhook.go), called by the HTTP
// surface — signature-verified, replay-deduped, mapping/marker-resolved.
//
// Delivery semantics: at-least-once with exactly-once shaping — create is
// idempotent through the (defect, tracker) mapping; comment/close dedupe
// on the outbox event id (a consumer replay re-enqueues the same dedupe
// key and the unique index swallows it).
package tracker

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/netguard"
	"github.com/burgdev/testorama/internal/triage"
)

// Job ops and states.
const (
	OpCreate  = "create_issue"
	OpComment = "comment"
	OpClose   = "close"

	StatePending = "pending"
	StateRunning = "running"
	StateDone    = "done"
	StateFailed  = "failed"

	maxAttempts    = 8
	staleRunningMS = 10 * 60 * 1000 // requeue a running row after 10 min (crashed worker)
	defaultPoll    = 500 * time.Millisecond
	tailBatch      = 200

	// Retention: done jobs and webhook dedupe rows are a debugging
	// window, not an archive — the periodic sweep (Sweep, riding the
	// worker tick) bounds their growth.
	doneJobRetention = 7 * 24 * time.Hour
	webhookRetention = 30 * 24 * time.Hour
	sweepEvery       = 10 * time.Minute

	// errStreakStop mirrors the live manager / triage consumer: a loop
	// whose passes fail this many times in a row stops itself (a lone
	// poller must not spin forever against a dead DB — tests close
	// pools under running servers).
	errStreakStop = 5
)

// nowFunc is injectable time (tests pin it).
var nowFunc = time.Now

// Job is one queued outbound operation (the visible status surface).
type Job struct {
	ID        string          `json:"id"`
	ProjectID string          `json:"projectId"`
	Tracker   string          `json:"tracker"`
	DefectID  string          `json:"defectId"`
	Op        string          `json:"op"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	State     string          `json:"state"`
	Attempts  int             `json:"attempts"`
	LastError string          `json:"lastError,omitempty"`
	CreatedAt int64           `json:"createdAt"`
	UpdatedAt int64           `json:"updatedAt"`
	DoneAt    *int64          `json:"doneAt,omitempty"`
}

// Plane is the tracker engine (store + queue + tailer).
type Plane struct {
	db      *db.DB
	tri     *triage.Service
	store   *Store
	vars    func(ctx context.Context) map[string]string
	baseURL string
	log     *slog.Logger
	audit   func(ctx context.Context, actor, action, target string, before, after any)
	poll    time.Duration
	// allowHosts is the operator's egress allowlist (fix-b4-musts
	// B4-02: [trackers] allow_private_hosts): hosts/CIDRs the guarded
	// outbound lane may dial despite the default private-deny. The
	// guard itself is ALWAYS on — the trackers.netguard opt-in is
	// retired (the default flipped).
	allowHosts []string

	// whLimit guards the public webhook mount per source IP (flood
	// control that runs before the body read — see ratelimit.go).
	whLimit *ipLimiter

	// clients caches one outbound *Client per tracker name so the
	// rate_per_min pacing state (Client.last) survives across jobs — a
	// fresh client per job would reset the min-interval clock every call.
	clientMu sync.Mutex
	clients  map[string]*cachedClient

	mu        sync.Mutex
	cursor    string
	lastSweep int64
	tailState loopState // the tailer's OWN failure bookkeeping (never reset by the sibling)
	workState loopState // the worker's OWN failure bookkeeping
}

// PlaneOptions tunes the plane (server wiring; tests shrink the poll).
type PlaneOptions struct {
	Vars    func(ctx context.Context) map[string]string
	BaseURL string
	Poll    time.Duration
	Audit   func(ctx context.Context, actor, action, target string, before, after any)
	// WebhookRatePerMin overrides the per-IP webhook admission budget
	// (0 = default 60/min; see ratelimit.go).
	WebhookRatePerMin int
	// AllowPrivateHosts is the operator egress allowlist for on-prem
	// tracker targets (config [trackers] allow_private_hosts, fix-
	// b4-musts B4-02): hosts like "jira.corp.local", IP literals or
	// CIDRs the guarded lane may dial at private addresses. The SSRF
	// netguard itself is ALWAYS on for tracker egress (the old
	// Netguard opt-in is retired); this list — the operator's, never a
	// tenant's — is the on-prem Jira Data Center lane.
	AllowPrivateHosts []string
}

// NewPlane builds the engine.
func NewPlane(d *db.DB, tri *triage.Service, store *Store, opts PlaneOptions) *Plane {
	p := &Plane{db: d, tri: tri, store: store, vars: opts.Vars, baseURL: opts.BaseURL,
		log: slog.Default(), audit: opts.Audit, poll: opts.Poll, allowHosts: opts.AllowPrivateHosts}
	if p.vars == nil {
		p.vars = func(context.Context) map[string]string { return nil }
	}
	if p.poll <= 0 {
		p.poll = defaultPoll
	}
	p.whLimit = newIPLimiter(opts.WebhookRatePerMin)
	p.clients = map[string]*cachedClient{}
	return p
}

// AllowWebhook admits one inbound webhook delivery from ip (the HTTP
// handler's flood guard; false → 429 with Retry-After).
func (p *Plane) AllowWebhook(ip string) bool { return p.whLimit.Allow(ip) }

// --- outbound client cache -----------------------------------------------------------

// cachedClient is one tracker's outbound HTTP lane plus the def
// fingerprint it was built from.
type cachedClient struct {
	fp string
	c  *Client
}

// clientFor returns the cached lane for def, rebuilt when a
// client-shaping field changed (token rotation, base URL move, pacing
// edit); template/label edits deliberately keep the lane (and its pacing
// clock) alive.
func (p *Plane) clientFor(def *Def) *Client {
	fp := defFingerprint(def)
	p.clientMu.Lock()
	defer p.clientMu.Unlock()
	if cc := p.clients[def.Name]; cc != nil && cc.fp == fp {
		return cc.c
	}
	cc := &cachedClient{fp: fp, c: NewClient(*def, netguard.Options{AllowHosts: p.allowHosts})}
	p.clients[def.Name] = cc
	return cc.c
}

// defFingerprint hashes the fields that shape outbound calls.
func defFingerprint(d *Def) string {
	raw := strings.Join([]string{d.Name, d.Type, d.BaseURL, d.Repo, d.Project, d.Token,
		strconv.Itoa(d.TimeoutMS), strconv.Itoa(d.RatePerMin)}, "\x00")
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:8])
}

// Start runs the tailer + worker loops (call once; ctx ends them).
func (p *Plane) Start(ctx context.Context) {
	p.initCursor(ctx)
	go p.loop(ctx, p.poll, p.tailOnce, &p.tailState)
	go p.loop(ctx, p.poll, p.workOnce, &p.workState)
}

// loopState is ONE loop's failure bookkeeping. Deliberately PER-LOOP
// (review fix round): a shared streak let a succeeding sibling reset a
// failing loop's counter — a half-dead plane (tailer fine, worker
// erroring, or vice versa) retried forever without ever reaching the
// streak cap. Each loop now streaks, backs off and stops on its own
// health alone.
type loopState struct {
	mu      sync.Mutex
	errRun  int
	stopped bool
}

func (ls *loopState) noteErr(err error, log *slog.Logger) {
	ls.mu.Lock()
	defer ls.mu.Unlock()
	ls.errRun++
	if ls.errRun == errStreakStop {
		ls.stopped = true
		log.Error("tracker plane loop stopping after repeated failures", "err", err.Error())
	}
}

func (ls *loopState) clearErrs() {
	ls.mu.Lock()
	ls.errRun = 0
	ls.mu.Unlock()
}

func (ls *loopState) isStopped() bool {
	ls.mu.Lock()
	defer ls.mu.Unlock()
	return ls.stopped
}

func (ls *loopState) count() int {
	ls.mu.Lock()
	defer ls.mu.Unlock()
	return ls.errRun
}

// loopsStopped reports whether BOTH loops self-terminated (the
// regression test's observable; production callers never need it).
func (p *Plane) loopsStopped() bool {
	return p.tailState.isStopped() && p.workState.isStopped()
}

// loop drives one periodic pass. The plane owns the tail end of its DB
// lifetime: a CLOSED pool is terminal ("sql: database is closed" never
// recovers in-process — one loud line, the loop exits, the spam stops),
// and any other error backs off exponentially with the same streak-stop
// rule the live manager and triage consumer already apply — tracked on
// THIS loop's state alone.
func (p *Plane) loop(ctx context.Context, every time.Duration, fn func(context.Context) error, ls *loopState) {
	wait := every
	for {
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		if err := fn(ctx); err != nil {
			if closedDB(err) {
				ls.mu.Lock()
				ls.stopped = true
				ls.mu.Unlock()
				p.log.Error("tracker plane stopping: database is closed", "err", err.Error())
				return
			}
			p.log.Warn("tracker plane pass failed (retrying)", "err", err.Error())
			ls.noteErr(err, p.log)
			if ls.isStopped() {
				return
			}
			wait = passBackoff(every, ls.count())
			continue
		}
		ls.clearErrs()
		wait = every
	}
}

// closedDB reports whether err is database/sql's closed-pool sentinel.
// The sentinel is unexported ("sql: database is closed"), so the match
// is by message — pool-level, so it holds for every driver/dialect.
func closedDB(err error) bool {
	return err != nil && strings.Contains(err.Error(), "database is closed")
}

// passBackoff spaces failed passes exponentially (2^n × interval, capped
// at 30×) — the triage consumer's schedule.
func passBackoff(base time.Duration, tries int) time.Duration {
	if tries < 1 {
		tries = 1
	}
	d := base * time.Duration(1<<min(tries, 5))
	if d > 30*base {
		d = 30 * base
	}
	return d
}

// Step runs one tail pass + one work pass — the deterministic drain tests
// and the manual "flush now" path use instead of waiting on the loop.
func (p *Plane) Step(ctx context.Context) error {
	if err := p.tailOnce(ctx); err != nil {
		return err
	}
	return p.workOnce(ctx)
}

// --- enqueueing --------------------------------------------------------------------

// Enqueue inserts one job; a duplicate (tracker, defect, dedupe) pending/
// running/done row is a no-op (the unique index swallows the replay).
func (p *Plane) Enqueue(ctx context.Context, project, tracker, defectID, op, dedupe string, payload map[string]any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	now := nowMillis()
	id := ids.New()
	_, err = p.db.Write.ExecContext(ctx, p.db.Rebind(
		`INSERT INTO tracker_jobs (id, project_id, tracker, defect_id, op, payload, state, attempts, dedupe_key, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, 'pending', 0, ?, ?, ?)
		 ON CONFLICT DO NOTHING`), id, project, tracker, defectID, op, string(raw), dedupe, now, now)
	if err != nil {
		return "", fmt.Errorf("enqueue tracker job: %w", err)
	}
	return id, nil
}

// EnqueueCreate is the manual + tailer create lane (dedupe "" — the
// mapping and the pending-guard index own create idempotence).
func (p *Plane) EnqueueCreate(ctx context.Context, project, tracker, defectID string) (string, error) {
	return p.Enqueue(ctx, project, tracker, defectID, OpCreate, "", nil)
}

// Jobs lists the queue (newest first) by state filter.
func (p *Plane) Jobs(ctx context.Context, project, tracker, state string, limit int) ([]*Job, error) {
	where, args := []string{"project_id = ?", "tracker = ?"}, []any{project, tracker}
	if state != "" && state != "all" {
		where = append(where, "state = ?")
		args = append(args, state)
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := p.db.Read.QueryContext(ctx, p.db.Rebind(
		`SELECT id, project_id, tracker, COALESCE(defect_id,''), op, payload, state, attempts,
		        COALESCE(last_error,''), created_at, updated_at, done_at
		 FROM tracker_jobs WHERE `+joinAnd(where)+` ORDER BY created_at DESC, id LIMIT ?`),
		append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []*Job
	for rows.Next() {
		var (
			j       Job
			done    sql.NullInt64
			payload string
		)
		if err := rows.Scan(&j.ID, &j.ProjectID, &j.Tracker, &j.DefectID, &j.Op, &payload, &j.State,
			&j.Attempts, &j.LastError, &j.CreatedAt, &j.UpdatedAt, &done); err != nil {
			return nil, err
		}
		if payload != "" && payload != "{}" {
			j.Payload = json.RawMessage(payload)
		}
		if done.Valid {
			v := done.Int64
			j.DoneAt = &v
		}
		out = append(out, &j)
	}
	return out, rows.Err()
}

func joinAnd(parts []string) string {
	out := ""
	for i, s := range parts {
		if i > 0 {
			out += " AND "
		}
		out += s
	}
	return out
}

// --- tailer: defect events → jobs ----------------------------------------------------

func (p *Plane) initCursor(ctx context.Context) {
	var cur string
	if err := p.db.Read.QueryRowContext(ctx,
		`SELECT last_event_id FROM tracker_consumer WHERE id = 1`).Scan(&cur); err != nil {
		p.log.Warn("tracker tailer cursor init failed; tailing from the oldest retained event", "err", err.Error())
		cur = ""
	}
	p.mu.Lock()
	p.cursor = cur
	p.mu.Unlock()
}

func (p *Plane) persistCursor(ctx context.Context, last string) error {
	if _, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
		`UPDATE tracker_consumer SET last_event_id = ?, updated_at = ? WHERE id = 1`),
		last, nowMillis()); err != nil {
		return err
	}
	p.mu.Lock()
	if last > p.cursor {
		p.cursor = last
	}
	p.mu.Unlock()
	return nil
}

// tailOnce tails defect.created / defect.state_changed and enqueues the
// per-definition ops. Idempotent per event (dedupe keys) — a replay after
// a crash re-enqueues nothing new.
func (p *Plane) tailOnce(ctx context.Context) error {
	p.mu.Lock()
	cursor := p.cursor
	p.mu.Unlock()
	if cursor != "" {
		var one int
		err := p.db.Read.QueryRowContext(ctx,
			p.db.Rebind(`SELECT 1 FROM event_outbox WHERE id = ?`), cursor).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			cursor = "" // pruned window — restart from the oldest retained
			p.mu.Lock()
			p.cursor = ""
			p.mu.Unlock()
		} else if err != nil {
			return err
		}
	}
	rows, err := p.db.Read.QueryContext(ctx, p.db.Rebind(
		`SELECT id, event_type, project_id, payload FROM event_outbox
		 WHERE id > ? AND event_type IN ('defect.created','defect.state_changed')
		 ORDER BY id LIMIT ?`), cursor, tailBatch)
	if err != nil {
		return err
	}
	type evt struct {
		id, typ, project, payload string
	}
	var batch []evt
	for rows.Next() {
		var e evt
		if err := rows.Scan(&e.id, &e.typ, &e.project, &e.payload); err != nil {
			rows.Close()
			return err
		}
		batch = append(batch, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	lastOK := cursor
	for _, e := range batch {
		if err := p.tailEvent(ctx, e.id, e.typ, e.project, e.payload); err != nil {
			p.log.Warn("tracker tailer: event held (transient)", "eventId", e.id, "err", err.Error())
			if lerr := p.persistCursor(ctx, lastOK); lerr != nil {
				return lerr
			}
			return nil // hold short of the event; next pass retries
		}
		lastOK = e.id
	}
	if lastOK != cursor {
		return p.persistCursor(ctx, lastOK)
	}
	return nil
}

// tailEvent maps one defect event onto the applicable definitions.
func (p *Plane) tailEvent(ctx context.Context, eventID, typ, project, payload string) error {
	var pl struct {
		DefectID string `json:"defectId"`
		State    string `json:"state"` // defect.created
		From     string `json:"from"`  // defect.state_changed
		To       string `json:"to"`
	}
	if err := json.Unmarshal([]byte(payload), &pl); err != nil {
		return nil // poison payload — skip (never retry)
	}
	if pl.DefectID == "" {
		return nil
	}
	state := pl.To
	if state == "" {
		state = pl.State
	}
	defs, err := p.store.EffectiveFor(ctx, "", project)
	if err != nil {
		return err
	}
	for i := range defs {
		def := defs[i]
		link, lerr := p.store.LinkByDefect(ctx, def.Name, pl.DefectID)
		if lerr != nil {
			return lerr
		}
		switch {
		case link != nil:
			// Mapped defect: comment or close per the definition's maps.
			if target, ok := def.CloseMap[state]; ok && target != "" {
				if _, err := p.Enqueue(ctx, project, def.Name, pl.DefectID, OpClose,
					eventID, map[string]any{"to": state, "from": pl.From, "state": target}); err != nil {
					return err
				}
			} else if pl.From != "" || pl.To != "" { // transitions only, not defect.created
				if _, err := p.Enqueue(ctx, project, def.Name, pl.DefectID, OpComment,
					eventID, map[string]any{"to": state, "from": pl.From}); err != nil {
					return err
				}
			}
		case state == def.CreateOn:
			// Unmapped defect reaching the create state — file the issue.
			if _, err := p.EnqueueCreate(ctx, project, def.Name, pl.DefectID); err != nil {
				return err
			}
		}
	}
	return nil
}

// --- worker: jobs → tracker calls ------------------------------------------------------

// workOnce requeues stale running rows, claims due jobs, executes them.
func (p *Plane) workOnce(ctx context.Context) error {
	now := nowMillis()
	if _, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
		`UPDATE tracker_jobs SET state = 'pending', updated_at = ?
		 WHERE state = 'running' AND updated_at < ?`), now, now-staleRunningMS); err != nil {
		return err
	}
	rows, err := p.db.Read.QueryContext(ctx, p.db.Rebind(
		`SELECT id, tracker, COALESCE(defect_id,''), op, payload, attempts, updated_at, state
		 FROM tracker_jobs WHERE state IN ('pending','failed') ORDER BY created_at LIMIT 20`))
	if err != nil {
		return err
	}
	type cand struct {
		id, tracker, defect, op, payload, state string
		attempts                                int
		updated                                 int64
	}
	var cands []cand
	for rows.Next() {
		var c cand
		if err := rows.Scan(&c.id, &c.tracker, &c.defect, &c.op, &c.payload, &c.attempts, &c.updated, &c.state); err != nil {
			rows.Close()
			return err
		}
		cands = append(cands, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, c := range cands {
		if c.state == StateFailed {
			// backoff: 500ms << attempts, capped at 30s
			backoff := int64(500) << uint(min(c.attempts, 6))
			if backoff > 30000 {
				backoff = 30000
			}
			if nowMillis()-c.updated < backoff {
				continue
			}
		}
		if err := p.claimAndRun(ctx, c.id, c.tracker, c.defect, c.op, c.payload); err != nil {
			p.log.Warn("tracker job failed", "job", c.id, "op", c.op, "err", err.Error())
		}
	}
	p.sweepTick(ctx)
	return nil
}

// claimAndRun claims one job (pending, or failed+due) and executes it.
func (p *Plane) claimAndRun(ctx context.Context, id, tracker, defect, op, payload string) error {
	now := nowMillis()
	res, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
		`UPDATE tracker_jobs SET state = 'running', attempts = attempts + 1, updated_at = ?
		 WHERE id = ? AND (state = 'pending' OR (state = 'failed' AND attempts < ?))`),
		now, id, maxAttempts)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil // claimed elsewhere / exhausted
	}
	jerr := p.runJob(ctx, tracker, defect, op, payload)
	return p.finishJob(ctx, id, jerr)
}

// finishJob records the outcome (failed jobs stay visible with last_error;
// exhausted attempts park as failed — surfaced by the jobs API).
func (p *Plane) finishJob(ctx context.Context, id string, jerr error) error {
	now := nowMillis()
	if jerr == nil {
		_, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
			`UPDATE tracker_jobs SET state = 'done', done_at = ?, updated_at = ?, last_error = '' WHERE id = ?`),
			now, now, id)
		return err
	}
	var wait *errWaitCreate
	if errors.As(jerr, &wait) {
		// A create is still in flight for this (tracker, defect): go back
		// to pending without burning an attempt slot.
		_, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
			`UPDATE tracker_jobs SET state = 'pending', updated_at = ?, last_error = ? WHERE id = ?`),
			now, jerr.Error(), id)
		return err
	}
	// A terminal 4xx (except 408/429 — transient by contract) fails
	// identically on every retry: park immediately instead of burning the
	// backoff schedule. Parking = failed with attempts pinned at the cap,
	// which keeps the claim query away; the HTTP status stays visible in
	// last_error.
	parked := terminalCallError(jerr)
	if parked {
		_, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
			`UPDATE tracker_jobs SET state = 'failed', attempts = ?, updated_at = ?, last_error = ? WHERE id = ?`),
			maxAttempts, now, truncateErr(jerr.Error()), id)
		if err == nil && p.audit != nil {
			p.audit(ctx, triage.ActorSystem, "tracker.job.parked", "tracker-job:"+id, nil,
				map[string]any{"error": truncateErr(jerr.Error())})
		}
		return err
	}
	_, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
		`UPDATE tracker_jobs SET state = 'failed', updated_at = ?, last_error = ? WHERE id = ?`),
		now, truncateErr(jerr.Error()), id)
	if p.audit != nil {
		p.audit(ctx, triage.ActorSystem, "tracker.job.failed", "tracker-job:"+id, nil,
			map[string]any{"error": truncateErr(jerr.Error())})
	}
	return err
}

// terminalCallError reports whether jerr is a non-2xx tracker response
// the retry loop must not re-attempt: 4xx (except 408 request-timeout and
// 429 rate-limit, which are transient) is deterministic — a 401 stays a
// 401 through all eight attempts.
func terminalCallError(jerr error) bool {
	var ce *CallError
	if !errors.As(jerr, &ce) {
		return false
	}
	return ce.Status >= 400 && ce.Status < 500 && ce.Status != 408 && ce.Status != 429
}

// --- retention sweep ---------------------------------------------------------------

// Sweep runs the retention pass now: done jobs older than 7 days and
// webhook dedupe rows older than 30 days. Pending/running/failed jobs and
// recent rows are never touched (the failure surface is the point of the
// queue). Cheap by design: both DELETEs ride indexes; the worker tick
// calls it at most once per sweepEvery (see sweepTick).
func (p *Plane) Sweep(ctx context.Context) error {
	now := nowMillis()
	if _, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
		`DELETE FROM tracker_jobs WHERE state = 'done' AND updated_at < ?`),
		now-doneJobRetention.Milliseconds()); err != nil {
		return err
	}
	_, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
		`DELETE FROM tracker_webhook_events WHERE received_at < ?`),
		now-webhookRetention.Milliseconds())
	return err
}

// sweepTick is Sweep gated to one pass per sweepEvery (idle passes cost
// one mutex round-trip, no SQL).
func (p *Plane) sweepTick(ctx context.Context) {
	now := nowMillis()
	p.mu.Lock()
	if now-p.lastSweep < sweepEvery.Milliseconds() {
		p.mu.Unlock()
		return
	}
	p.lastSweep = now
	p.mu.Unlock()
	if err := p.Sweep(ctx); err != nil {
		p.log.Warn("tracker retention sweep failed (retrying next tick)", "err", err.Error())
	}
}

// errWaitCreate parks a comment/close behind an in-flight create.
type errWaitCreate struct{ msg string }

func (e *errWaitCreate) Error() string { return e.msg }

func truncateErr(s string) string {
	if len(s) > 500 {
		return s[:500] + "…"
	}
	return s
}

// runJob executes one claimed job against its tracker.
func (p *Plane) runJob(ctx context.Context, tracker, defectID, op, payloadRaw string) error {
	// ORG-SCOPED RESOLUTION (audit-4 residual, add-audit-followups): the
	// def lookup walks the DEFECT's org layer (the defect → project → org
	// chain), never the whole instance. trackers.name is a global PK, so
	// a name freed by delete can be RE-CREATED by another org — the
	// instance-wide lookup would then run this org's queued job through
	// the foreign def (its repo, its token). Foreign → "was removed":
	// fail closed exactly like a deleted definition.
	org, haveOrg, oerr := p.store.DefectOrg(ctx, defectID)
	if oerr != nil {
		return oerr // store failure: fail the job (retried), never act blind
	}
	if !haveOrg {
		return nil // defect (or its project) gone — nothing to act on
	}
	def, ok := p.store.Def(ctx, org, tracker)
	if !ok {
		return fmt.Errorf("tracker definition %q was removed", tracker)
	}
	if !def.Enabled {
		return fmt.Errorf("tracker %q is disabled", tracker)
	}
	var payload struct {
		From  string `json:"from"`
		To    string `json:"to"`
		State string `json:"state"`
	}
	_ = json.Unmarshal([]byte(payloadRaw), &payload)

	link, err := p.store.LinkByDefect(ctx, tracker, defectID)
	if err != nil {
		return err
	}

	switch op {
	case OpCreate:
		if link != nil {
			return nil // idempotent: the issue exists
		}
		return p.runCreate(ctx, def, defectID)
	case OpComment, OpClose:
		if link == nil {
			// Behind an in-flight create? Park; else nothing to do.
			if p.createInFlight(ctx, tracker, defectID) {
				return &errWaitCreate{msg: "waiting for issue creation"}
			}
			return nil
		}
		d, err := p.store.LoadDefect(ctx, defectID)
		if err != nil || d == nil {
			return nil // defect gone — nothing to act on
		}
		d.FromState, d.ToState = payload.From, payload.To
		run, err := p.store.LatestTestRun(ctx, defectID, p.baseURL)
		if err != nil {
			return err
		}
		if op == OpComment {
			text, rerr := RenderComment(def, d, run, p.vars(ctx), p.baseURL)
			if rerr != nil {
				return rerr
			}
			return p.clientFor(def).Comment(ctx, link.IssueKey, text)
		}
		target := payload.State
		if target == "" {
			target = def.CloseMap[payload.To]
		}
		if target == "" {
			return nil
		}
		if cerr := p.clientFor(def).SetState(ctx, link.IssueKey, target); cerr != nil {
			return cerr
		}
		return p.store.TouchLinkState(ctx, tracker, link.IssueKey, target)
	default:
		return fmt.Errorf("unknown op %q", op)
	}
}

// runCreate renders + files the issue, records the link-back mapping.
func (p *Plane) runCreate(ctx context.Context, def *Def, defectID string) error {
	d, err := p.store.LoadDefect(ctx, defectID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // defect deleted — nothing to file (noop, not a failure)
	}
	if err != nil {
		return err
	}
	run, err := p.store.LatestTestRun(ctx, defectID, p.baseURL)
	if err != nil {
		return err
	}
	title, body, _, rerr := RenderIssue(def, d, run, p.vars(ctx), p.baseURL)
	if rerr != nil {
		return rerr
	}
	key, url, cerr := p.clientFor(def).CreateIssue(ctx, title, body, def.Labels)
	if cerr != nil {
		return cerr
	}
	if _, serr := p.store.SaveLink(ctx, &IssueLink{
		ProjectID: d.ProjectID, Tracker: def.Name, DefectID: d.ID,
		IssueKey: key, IssueURL: url, State: "open",
	}); serr != nil {
		return serr
	}
	if p.audit != nil {
		p.audit(ctx, triage.ActorSystem, "tracker.issue.created",
			"defect:"+d.ID, nil, map[string]any{"tracker": def.Name, "issue": key, "url": url})
	}
	p.log.Info("tracker issue created", "tracker", def.Name, "defect", d.ID, "issue", key)
	return nil
}

// createInFlight reports a pending/running create for (tracker, defect).
func (p *Plane) createInFlight(ctx context.Context, tracker, defectID string) bool {
	var one int
	err := p.db.Read.QueryRowContext(ctx, p.db.Rebind(
		`SELECT 1 FROM tracker_jobs WHERE tracker = ? AND defect_id = ? AND op = 'create_issue'
		 AND state IN ('pending','running') LIMIT 1`), tracker, defectID).Scan(&one)
	return err == nil
}
