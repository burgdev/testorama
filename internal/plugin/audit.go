package plugin

// audit.go — lifecycle audit (spec 11 audit surface; consumed by the
// server's audit writer in slice 2, in-memory/test sinks until then).

import "time"

// Audit actions. One audit row per lifecycle transition.
const (
	AuditDiscovered     = "plugin.discovered"      // manifest found on disk
	AuditLoaded         = "plugin.loaded"          // manifest validated + version negotiated
	AuditRejected       = "plugin.rejected"        // refused at load or first start (permanent)
	AuditStarted        = "plugin.started"         // process up, handshake complete
	AuditRestarted      = "plugin.restarted"       // crash → backoff → up again
	AuditCrashed        = "plugin.crashed"         // process exited on its own
	AuditTimedOut       = "plugin.timed_out"       // a hook call exceeded its budget
	AuditCircuitOpened  = "plugin.circuit_open"    // auto-disabled after N consecutive failures
	AuditStopped        = "plugin.stopped"         // host unload (graceful or forced)
	AuditHeartbeat      = "plugin.heartbeat"       // periodic health.check fan-out (slice 2a)
	AuditFormatRejected = "plugin.format_rejected" // scratch output failed validation (add-plugin-platform)
	AuditAPIDisabled    = "plugin.api_disabled"    // operator stop via the admin API (slice 2b)
	AuditAPIEnabled     = "plugin.api_enabled"     // operator re-arm via the admin API (slice 2b)
	// AuditDetectorDescribeRejected: a detector.describe answer failed
	// its validation (a protocol error at registration — NOT permanent:
	// the plugin restarts, and the host breaker disables it on the
	// third consecutive refusal). One row per refused spawn.
	AuditDetectorDescribeRejected = "plugin.detector_describe_rejected"
	// AuditRulesRejected: a detector.rules answer was refused (plugin API
	// 1.3.0, add-plugin-supplied-rules): structural garbage or a refused
	// field (a target, a mode, the routing flag, a priority). NOT a spawn
	// failure and never a breaker count: the plugin runs on without its
	// rules for that spawn, its other capabilities untouched. One row per
	// refused spawn, the detail naming the field (bounded by capDetail,
	// every echoed value through echo).
	AuditRulesRejected = "plugin.rules_rejected"
	// AuditDetectorOwnerChanged: a plugin type's OWNER changed because
	// the previous owner's manifest left the plugin directory and the
	// reload recomputed the id-sorted ownership over the remaining
	// manifests (design 2.2). PluginID is the NEW owner; From/To carry
	// the old and new owner ids. A first sight writes no row.
	AuditDetectorOwnerChanged = "detector.plugin.owner_changed"
	// AuditDetectorConflict: a plugin type is declared by MORE than one
	// loaded manifest (design 2.2: the id-sorted first owns it, the others
	// read conflict). PluginID is the owner; From names the losers (comma-
	// separated, sorted); To is the type; the detail says it in words.
	// Written at FIRST SIGHT (a conflict is worth a row when a generation
	// is not a change) and again on each change of the winner or the loser
	// set against the PREVIOUS load: a conflict that resolves and returns
	// is a new event, a second row (P-13).
	AuditDetectorConflict = "detector.plugin.conflict"
)

// AuditEvent is one lifecycle audit row.
type AuditEvent struct {
	Time     time.Time
	Actor    string // "system" (lifecycle is host-driven in slice 1)
	Action   string // Audit* constants
	PluginID string
	From     string // state before ("" for the first transition)
	To       string // state after
	Detail   string
}

// AuditFunc receives lifecycle events; nil = no auditing (tests).
type AuditFunc func(AuditEvent)

// audit emits one event (nil sink is a no-op).
func (h *Host) audit(action, pluginID, from, to, detail string) {
	if h.auditFn == nil {
		return
	}
	h.auditFn(AuditEvent{
		Time:     time.Now().UTC(),
		Actor:    "system",
		Action:   action,
		PluginID: pluginID,
		From:     from,
		To:       to,
		Detail:   detail,
	})
}
