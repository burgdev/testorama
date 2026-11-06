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
