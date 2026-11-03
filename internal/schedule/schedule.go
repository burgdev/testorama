// Package schedule implements project-scoped scheduled actions (openspec
// add-scheduling): cron-or-every-N+anchor cadences whose FIRE enqueues
// the EXISTING job shapes (today: the remote-import job) — the package
// owns the entity, the next-run math, the catch-up policy, the
// consecutive-failure counter and the tick; execution stays with the
// jobs registry (internal/ops) and the server's action planes. The tick
// itself is one registry job (schedule.tick), DB-leased: a second worker
// against the same DB never double-fires.
package schedule

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Action types. Today exactly one exists: a server-side URL import —
// the same job POST /api/v1/projects/{p}/remote-import enqueues. Test-
// plan execution rides the future manual-testing change and will join
// this set.
const (
	ActionImport = "import"

	// EventFailed is the outbox event type emitted when a schedule's
	// consecutive-failure count reaches the alert threshold: a generic
	// project-scoped event the notify router can match (add-notifications
	// subscribable set).
	EventFailed = "schedule.failed"
)

// Action is one schedule's payload. Credential is a NAME reference into
// imports.yaml (values never cross the API — the remote-import rule);
// Finish defaults to true (a URL import is a complete snapshot).
type Action struct {
	Type       string `json:"type"`
	URL        string `json:"url"`
	Format     string `json:"format,omitempty"`
	Ref        string `json:"ref,omitempty"`
	Credential string `json:"credential,omitempty"`
	Finish     *bool  `json:"finish,omitempty"`
}

// Schedule is one project-scoped scheduled action (migration 00022).
// Cadence is cron OR every-N(+anchor): exactly one of Cron / Every is
// set. Times are unix ms; NextRunAt is the due slot the tick compares
// against (persisted, so downtime is detectable as a stale slot).
type Schedule struct {
	ID        string
	ProjectID string
	Name      string

	Cron   string        // 5-field cron, "" when Every > 0
	Every  time.Duration // > 0 = every-N cadence, 0 when Cron set
	Anchor string        // optional "HH:MM" (24h, local) with Every — the spec-09 maintenance-window semantics

	Action  Action
	Enabled bool

	LastRunAt   int64  // last FIRE (ms) — enqueue time, not settle time
	NextRunAt   int64  // next due slot (ms)
	LastOutcome string // "" | ok | error — last SETTLED fire

	ConsecutiveFailures int
	PendingJob          string // import job id awaiting settle ("remote-import:<id>")
	PendingSince        int64  // when PendingJob was fired (ms)

	CreatedBy string
	CreatedAt int64
	UpdatedAt int64
}

// Cadence bounds: the floor keeps a mis-typed cron-to-every conversion
// from stampeding the tick (a schedule is a background courtesy, not a
// hot loop); the ceiling keeps NextRun's anchored-window walk bounded.
const (
	MinEvery   = time.Minute
	MaxEvery   = 365 * 24 * time.Hour
	MaxNameLen = 200
	MaxRefLen  = 200
)

// Validate applies the write-time rules shared by create and update.
func (s Schedule) Validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("schedule: name is required")
	}
	if len(s.Name) > MaxNameLen {
		return fmt.Errorf("schedule: name must be at most %d characters, got %d", MaxNameLen, len(s.Name))
	}
	cron, every := s.Cron != "", s.Every > 0
	if cron == every {
		return fmt.Errorf("schedule: exactly one of cron or every is required (cron %q, every %s)",
			s.Cron, s.Every.String())
	}
	if cron {
		if _, err := parseCron(s.Cron); err != nil {
			return err
		}
	}
	if every {
		if s.Every < MinEvery {
			return fmt.Errorf("schedule: every must be at least %s, got %s (a schedule is a background cadence, not a hot loop)", MinEvery, s.Every)
		}
		if s.Every > MaxEvery {
			return fmt.Errorf("schedule: every must be at most %s, got %s", MaxEvery, s.Every)
		}
	}
	if s.Anchor != "" {
		if !every {
			return fmt.Errorf("schedule: anchor only applies to an every cadence")
		}
		if _, _, err := parseAnchor(s.Anchor); err != nil {
			return err
		}
	}
	if s.Action.Type != ActionImport {
		return fmt.Errorf("schedule: action.type must be %q (test-plan execution arrives with manual testing)", ActionImport)
	}
	u, err := url.Parse(s.Action.URL)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("schedule: action.url must be an absolute http(s) URL")
	}
	if u.User != nil {
		return fmt.Errorf("schedule: action.url carries user info (user:password@host) — the HTTP client would send it as Basic auth on every fetch and the URL is persisted with the schedule")
	}
	if len(s.Action.Ref) > MaxRefLen {
		return fmt.Errorf("schedule: action.ref must be at most %d characters, got %d", MaxRefLen, len(s.Action.Ref))
	}
	return nil
}

// parseAnchor parses a 24h "HH:MM" wall-clock time (local — the
// deployment's zone, the quiet-hours / maintenance-window rule).
func parseAnchor(s string) (hour, min int, err error) {
	h, m, found := strings.Cut(s, ":")
	if !found {
		return 0, 0, fmt.Errorf("schedule: anchor %q must be HH:MM (24h, local)", s)
	}
	hour, err1 := strconv.Atoi(h)
	min, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || hour < 0 || hour > 23 || min < 0 || min > 59 {
		return 0, 0, fmt.Errorf("schedule: anchor %q must be HH:MM (24h, local)", s)
	}
	return hour, min, nil
}

// nextAnchored returns the first every-N slot strictly after now for a
// cadence anchored at hour:min local: the next occurrence of that
// wall-clock time, then every interval after the anchored slot (the
// spec-09 maintenance-window semantics — the gc anchor's rule). Downtime
// advances whole intervals: no burst replay, ever.
func nextAnchored(now time.Time, hour, min int, every time.Duration) time.Time {
	n := now.Local()
	next := time.Date(n.Year(), n.Month(), n.Day(), hour, min, 0, 0, n.Location())
	for !next.After(n) {
		next = next.Add(every)
	}
	return next
}

// NextRun computes the next due slot strictly after the given instant.
// For a cron cadence that is the expression's next match; for every-N
// it is interval steps (from the anchor's slot when anchored); for a
// plain every-N, a step after `after` (the tick advances from the fired
// SLOT, so the cadence stays stable — no drift from tick jitter).
func (s Schedule) NextRun(after time.Time) (time.Time, error) {
	if s.Cron != "" {
		sp, err := parseCron(s.Cron)
		if err != nil {
			return time.Time{}, err
		}
		return sp.Next(after), nil
	}
	if s.Every <= 0 {
		return time.Time{}, fmt.Errorf("schedule: no cadence")
	}
	if s.Anchor != "" {
		h, m, err := parseAnchor(s.Anchor)
		if err != nil {
			return time.Time{}, err
		}
		return nextAnchored(after, h, m, s.Every), nil
	}
	return after.Add(s.Every), nil
}

// Period is the schedule's nominal gap — the fire-slot distance used by
// the catch-up policy to decide whether a due slot was MISSED (a whole
// period elapsed past it) versus merely pending. For cron it is the
// distance from `from` to the following slot.
func (s Schedule) Period(from time.Time) time.Duration {
	if s.Every > 0 {
		return s.Every
	}
	next, err := s.NextRun(from)
	if err != nil || next.IsZero() {
		return 24 * time.Hour // unparseable/degenerate: assume daily
	}
	following, err := s.NextRun(next)
	if err != nil || following.IsZero() {
		return 24 * time.Hour
	}
	return following.Sub(next)
}

// CatchupPolicy is the deployment-wide rule for slots missed while the
// server was down (config, TESTORAMA_SCHEDULE_CATCHUP; default skip).
type CatchupPolicy string

const (
	// CatchupSkip (default): missed slots are skipped — the next fire
	// waits for the next future slot. The conservative choice: after a
	// 3-day outage a nightly import does not fire a stale snapshot at
	// 09:00 Thursday; it waits for Friday 02:00.
	CatchupSkip CatchupPolicy = "skip"
	// CatchupRunOnce: exactly one catch-up fire at the first tick after
	// boot, however many slots were missed — never a burst replay.
	CatchupRunOnce CatchupPolicy = "run-once"
)

// CatchupFromEnv resolves TESTORAMA_SCHEDULE_CATCHUP (skip | run-once;
// default skip — the proposal's stated default).
func CatchupFromEnv(getenv func(string) string) (CatchupPolicy, error) {
	v := os.Getenv("TESTORAMA_SCHEDULE_CATCHUP")
	if getenv != nil {
		v = getenv("TESTORAMA_SCHEDULE_CATCHUP")
	}
	switch v = strings.TrimSpace(v); v {
	case "":
		return CatchupSkip, nil
	case string(CatchupSkip), string(CatchupRunOnce):
		return CatchupPolicy(v), nil
	}
	return "", fmt.Errorf("schedule: TESTORAMA_SCHEDULE_CATCHUP must be skip or run-once, got %q", v)
}

// DefaultAlertAfter is the consecutive-failure threshold that arms the
// schedule.failed notify event (TESTORAMA_SCHEDULE_ALERT_AFTER; 0
// disables alerting).
const DefaultAlertAfter = 3

// AlertAfterFromEnv resolves TESTORAMA_SCHEDULE_ALERT_AFTER (≥ 0).
func AlertAfterFromEnv(getenv func(string) string) (int, error) {
	v := os.Getenv("TESTORAMA_SCHEDULE_ALERT_AFTER")
	if getenv != nil {
		v = getenv("TESTORAMA_SCHEDULE_ALERT_AFTER")
	}
	if v = strings.TrimSpace(v); v == "" {
		return DefaultAlertAfter, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > 1000 {
		return 0, fmt.Errorf("schedule: TESTORAMA_SCHEDULE_ALERT_AFTER must be an integer 0-1000 (0 disables), got %q", v)
	}
	return n, nil
}
