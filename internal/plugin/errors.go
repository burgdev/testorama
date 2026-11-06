package plugin

// errors.go — the plugin package's error vocabulary. Version refusals and
// protocol failures must name BOTH sides (host and plugin) so an operator
// can tell at a glance whether to upgrade the plugin or the host.

import (
	"errors"
	"fmt"
	"time"
)

// Sentinel errors wrapped/returned by the host.
var (
	// ErrPluginDead: the plugin process is not running (crashed or never
	// started). Callers apply the fail policy.
	ErrPluginDead = errors.New("plugin process not running")
	// ErrCircuitOpen: the circuit breaker tripped (N consecutive failures)
	// and the plugin was auto-disabled. A reload or restart re-arms it.
	ErrCircuitOpen = errors.New("plugin circuit breaker open (auto-disabled after repeated failures)")
	// ErrNotRunning: the plugin exists but is not in the running state.
	ErrNotRunning = errors.New("plugin is not running")
	// ErrNotFound: no such plugin id.
	ErrNotFound = errors.New("plugin not found")
	// ErrHostDisabled: the plugin host itself is disabled by config.
	ErrHostDisabled = errors.New("plugin host disabled by config")
	// ErrFormatUnavailable: a format's provider plugin is down (disabled,
	// crashed or still starting). NEVER a generic unknown-format, never
	// fallthrough to another format, never a silent detection skip —
	// callers surface it as a distinct 503 (review round 1).
	ErrFormatUnavailable = errors.New("format plugin unavailable")
)

// FormatUnavailableError names the format whose plugin cannot serve it.
// Type + state ride along so the API layer can answer 503 with the
// exact reason instead of a misleading 422.
type FormatUnavailableError struct {
	FormatID string
	PluginID string
	State    State
	LastErr  string
}

// Error implements error (the message is the contract: "format plugin X
// unavailable" + why).
func (e *FormatUnavailableError) Error() string {
	var msg string
	if e.FormatID != "" {
		msg = fmt.Sprintf("format %s unavailable: format plugin %s is %s", e.FormatID, e.PluginID, e.State)
	} else {
		msg = fmt.Sprintf("format plugin %s unavailable: %s", e.PluginID, e.State)
	}
	if e.LastErr != "" {
		msg += " (" + e.LastErr + ")"
	}
	return msg
}

// Unwrap exposes the sentinel for errors.Is.
func (e *FormatUnavailableError) Unwrap() error { return ErrFormatUnavailable }

// RequiredPluginError: a plugin the operator marked REQUIRED (bundled
// first-party plugins — junit/OTR are required functionality) failed to
// reach running at startup. The host fails loudly instead of serving a
// degraded format set.
type RequiredPluginError struct {
	PluginID string
	State    State
	LastErr  string
}

func (e *RequiredPluginError) Error() string {
	msg := fmt.Sprintf("required plugin %s is %s at startup", e.PluginID, e.State)
	if e.LastErr != "" {
		msg += ": " + e.LastErr
	}
	return msg
}

// IncompatibleError is a version-negotiation refusal. It always names the
// plugin (id + its declared range) and the host (current API + supported
// range) — "clean error naming both sides".
type IncompatibleError struct {
	PluginID      string
	PluginName    string
	PluginVersion string
	PluginRange   string // what the plugin declared
	GotVersion    string // what the plugin process reported (handshake only)
	HostAPI       string // host's current plugin API version
	HostRange     string // host's supported range
}

// Error implements error.
func (e *IncompatibleError) Error() string {
	side := "manifest declares"
	if e.GotVersion != "" {
		side = "process reports"
	}
	what := e.PluginRange
	if e.GotVersion != "" {
		what = e.GotVersion
	}
	return fmt.Sprintf(
		"plugin %s %s (version %s) is incompatible with this host: %s api %q, host plugin API is %s (supported range %q) — refusing to load; upgrade the plugin or pick a host within its range",
		e.PluginID, e.PluginName, e.PluginVersion, side, what, e.HostAPI, e.HostRange)
}

// ProtocolError: the plugin process violated the wire contract (bad JSON,
// framing overrun, handshake mismatch, batch length mismatch). Carries the
// captured stderr tail — the plugin author's own output — for triage.
type ProtocolError struct {
	PluginID string
	Detail   string
	Stderr   string
}

// Error implements error.
func (e *ProtocolError) Error() string {
	msg := fmt.Sprintf("plugin %s: protocol error: %s", e.PluginID, e.Detail)
	if e.Stderr != "" {
		msg += "; plugin stderr tail: " + e.Stderr
	}
	return msg
}

// TimeoutError: a hook call exceeded its per-call budget (default 5 s,
// spec 07). Timeouts count toward the circuit breaker.
type TimeoutError struct {
	PluginID string
	Method   string
	Timeout  time.Duration
}

// Error implements error.
func (e *TimeoutError) Error() string {
	return fmt.Sprintf("plugin %s: method %s timed out after %s", e.PluginID, e.Method, e.Timeout)
}

// DigestError: the pinned entrypoint digest does not match (supply-chain
// pinning, spec 07 security model).
type DigestError struct {
	PluginID string
	Path     string
	Want     string
	Got      string
}

// Error implements error.
func (e *DigestError) Error() string {
	return fmt.Sprintf("plugin %s: entrypoint digest mismatch for %s: pinned %s, on disk %s — refusing to start (supply-chain pin)", e.PluginID, e.Path, e.Want, e.Got)
}

// EntrypointError: the entrypoint failed a supply-chain gate that is
// not a digest comparison — today, a symlinked entrypoint (a re-pointable
// symlink between digest check and exec; see design.md D-S1.6). Like a
// digest mismatch, it is permanent: restarting cannot fix the path.
type EntrypointError struct {
	PluginID string
	Path     string
	Reason   string
}

// Error implements error.
func (e *EntrypointError) Error() string {
	return fmt.Sprintf("plugin %s: entrypoint %s refused: %s", e.PluginID, e.Path, e.Reason)
}

// isPermanent reports whether an error can never be fixed by restarting:
// version incompatibility, digest pins and entrypoint refusals are
// deterministic, so the host disables the plugin immediately instead of
// retrying.
func isPermanent(err error) bool {
	var inc *IncompatibleError
	var dig *DigestError
	var ent *EntrypointError
	return errors.As(err, &inc) || errors.As(err, &dig) || errors.As(err, &ent)
}
