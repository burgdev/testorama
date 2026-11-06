package notify

import "context"

// Digest modes (subscription.digest).
const (
	DigestImmediate = "immediate" // deliver each matching event at once
	DigestPerRun    = "per-run"   // buffer run-scoped events, flush at testrun.finished
	DigestDaily     = "daily"     // buffer, flush once a day (jobs registry)
)

// SubscribableEvents is the closed set of event_outbox types the router
// tails. It mirrors plugin.SubscribableEvents (the wire contract): the
// two re-declare the set independently so neither package imports the
// other's data plane. A type absent here is never routed.
var SubscribableEvents = []string{
	"testrun.finished",
	"defect.created",
	"defect.updated",
	"defect.state_changed",
	// schedule.failed joins with add-scheduling: a scheduled action whose
	// consecutive-failure streak reached the alert threshold (payload
	// carries the schedule, the action and the streak).
	"schedule.failed",
	// gate.outcome joins with add-quality-gates: a gate policy evaluated
	// at a run's finish (passed or violated - payload carries outcome,
	// verdict, violatedCount and the full result; predicates like
	// "outcome != passed" filter it).
	"gate.outcome",
	// case.comment.* joins with add-case-collaboration (slice 3.1): a
	// comment was created, edited or soft-deleted on a test case. Payload
	// carries caseId + commentId (+ author on create, by on delete) -
	// predicates can filter by case. Run-less events: per-run digests
	// flush on the next pass (the defect rule), immediate/daily work as
	// everywhere; visibility gates them at PROJECT scope (run-4: no
	// event class skips the boundary).
	"case.comment.created",
	"case.comment.edited",
	"case.comment.deleted",
}

// WildcardEvent in a subscription's EventType matches every subscribable type.
const WildcardEvent = "*"

// Subscription is one routing rule: WHO (Audience) wants WHICH events,
// to WHICH channel plugin, filtered by Predicate, batched per Digest,
// bounded by quiet hours + Muted.
type Subscription struct {
	ID         string `json:"id"`
	Audience   string `json:"audience"`   // user:<id> | group:<name> | project:<id>
	ProjectID  string `json:"projectId"`  // "" = all projects
	EventType  string `json:"eventType"`  // a SubscribableEvents entry, or "*"
	Channel    string `json:"channel"`    // channel plugin id
	Recipient  string `json:"recipient"`  // channel address (email, …)
	Predicate  string `json:"predicate"`  // "" = match all
	Digest     string `json:"digest"`     // immediate | per-run | daily
	QuietStart int    `json:"quietStart"` // minutes since local midnight; -1 = unset
	QuietEnd   int    `json:"quietEnd"`
	Muted      bool   `json:"muted"`
	CreatedBy  string `json:"createdBy"`
	CreatedAt  int64  `json:"createdAt"`
	UpdatedAt  int64  `json:"updatedAt"`
}

// Event is one outbox row the router routes (mirrors events.Event /
// plugin.EventMessage).
type Event struct {
	ID         string
	Type       string
	ProjectID  string
	TestRunID  string
	Actor      string
	OccurredAt int64
	Payload    map[string]any
}

// Delivery is one routed notification handed to a channel: the event, the
// matched subscription, and digest batching context.
type Delivery struct {
	Event        Event
	Subscription Subscription
	BatchCount   int    // events folded into this delivery (1 for immediate)
	Reason       string // routing note (e.g. "per-run flush", "daily digest")
}

// Ack is a channel's response: Accepted=false is a terminal refusal
// (audited as refused, never retried).
type Ack struct {
	Accepted bool
	Detail   string
}

// Deliverer pushes one routed notification to a named channel plugin. The
// server's adapter bridges this to the plugin event dispatcher; tests use
// a stub. A transport error (non-nil error) is distinct from a terminal
// channel refusal (Ack.Accepted=false, nil error).
type Deliverer interface {
	Deliver(ctx context.Context, channel string, d Delivery) (Ack, error)
}

// AuditFunc records one routing decision (best-effort). Mirrors the
// tracker plane's audit seam.
type AuditFunc func(ctx context.Context, actor, action, target string, before, after any)
