package plugin

// errors.go — the plugin package's error vocabulary. Version refusals and
// protocol failures must name BOTH sides (host and plugin) so an operator
// can tell at a glance whether to upgrade the plugin or the host.

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Sentinel errors wrapped/returned by the host.
var (
	// ErrPluginDead: the request was written to a plugin process that
	// then died before it answered, UNPLANNED — returned only after the
	// request was written. A refusal before any byte reached a process is
	// ErrNotSent, and a written call the host itself abandoned by stopping
	// the process is ErrStopped, never this: a caller can tell a plugin
	// that crashed from one that was merely not there or was stopped.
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
	// ErrNotSent: the call was refused before any byte reached a plugin
	// process — the plugin is not running (loaded, starting, restarting
	// or stopped), the handle the caller holds is no longer the live
	// process, a respawn is in progress, or the process was replaced
	// under the call between its gate and its write. Nothing was
	// delivered, so nothing is the plugin's doing: transient, never
	// counted against it. The detector surface answers it wrapped in
	// ErrDetectorUnavailable (the triage bridge's no-outcome arm); the
	// hook and format surfaces answer it directly.
	ErrNotSent = errors.New("plugin request not sent")
	// ErrDetectorUnavailable: the detector surface's refusal when no call
	// can be served — the plugin is not Running (loaded, starting,
	// restarting, stopping or stopped: there is no live process to call),
	// the process was replaced before the write, a deliberate stop
	// abandoned the written call (ErrStopped), or the plugin is running
	// but the named detector has no valid describe (declared, never
	// described — the plugin negotiated below 1.2.0 — or not declared at
	// all). Every such refusal is transient and counts nothing against the
	// plugin; the reason rides in the wrapping text, and the not-running
	// and stopped refusals wrap ErrNotSent with it.
	ErrDetectorUnavailable = errors.New("plugin detector unavailable")
	// ErrStopped: the request was written, and the host then stopped the
	// process deliberately (an operator's disable, a reload, the server's
	// stop: design 2.1, THE SENT CONTRACT). Not sent for a breaker's
	// purposes — nothing is the plugin's doing — and returned errors wrap
	// ErrNotSent with it, so either name classifies it. Never returned for
	// an unplanned death, which is ErrPluginDead.
	ErrStopped = errors.New("plugin process stopped by the host")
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
// version incompatibility, digest pins, entrypoint refusals and a removed
// deprecated method are deterministic, so the host disables the plugin
// immediately instead of retrying. A refused detector.describe is
// deliberately ABSENT (a ProtocolError wrapped in DetectorDescribeError): its arc is three
// restarts and THEN the breaker (design 2.1). A refused detector.rules
// is absent too, and never reaches this function: it is not a spawn
// failure at all (registerRules).
func isPermanent(err error) bool {
	var inc *IncompatibleError
	var dig *DigestError
	var ent *EntrypointError
	var dep *DeprecatedMethodRemovedError
	return errors.As(err, &inc) || errors.As(err, &dig) || errors.As(err, &ent) || errors.As(err, &dep)
}

// DeprecatedMethodRemovedError: a plugin negotiated a plugin API below
// the minor a capability's current wire method appeared in, and the
// deprecated method that once served such a plugin is GONE (the
// deprecation law: two protocol minors after the deprecation,
// MethodDeprecationsRemovedIn). One case today: provider:results.format
// negotiated below 1.1.0 on a 1.3.0 host — the 1.0.x id/name format
// registration call was removed at 1.3.0 together with the host's
// one-cycle adapter for it, so the spawn is refused with the removal
// NAMED, permanently (add-plugin-supplied-rules, design R-R2). Like a
// wrong api range it is deterministic: the host disables the plugin at
// once instead of retrying, and the fix is the plugin's — answer a
// version that speaks format.describe, or widen nothing and upgrade.
// Method names the removed method (the deprecation, in words an author
// can grep), Negotiated what the process answered.
type DeprecatedMethodRemovedError struct {
	PluginID   string
	Capability string
	Method     string
	RemovedIn  string
	Negotiated string
	Needs      string // the plugin API minor the capability's current surface speaks
}

// Error implements error (the message is the contract: the plugin, the
// removed method, the minor it died in, the version negotiated, the fix).
func (e *DeprecatedMethodRemovedError) Error() string {
	return fmt.Sprintf(
		"plugin %s: capability %s negotiated plugin API %s, below %s: the deprecated %s method was removed at plugin API %s (two protocol minors after its deprecation) and this host no longer serves it — refusing to start; a %s plugin speaks plugin API %s or later and registers through format.describe, so upgrade the plugin or narrow its api range to a version it implements",
		e.PluginID, e.Capability, e.Negotiated, e.Needs, e.Method, e.RemovedIn, e.Capability, e.Needs)
}

// DetectorDescribeError wraps a refused detector.describe. It IS the
// ProtocolError it wraps (errors.As finds it) and it is NOT permanent:
// the supervisor restarts the plugin — its types read down, transient —
// and the host breaker disables it on the third consecutive refusal.
// The type exists so the supervisor can audit each refusal on its own.
type DetectorDescribeError struct {
	ProtocolError *ProtocolError
}

// Error implements error.
func (e *DetectorDescribeError) Error() string { return e.ProtocolError.Error() }

// Unwrap exposes the ProtocolError for errors.As and errors.Is.
func (e *DetectorDescribeError) Unwrap() error { return e.ProtocolError }

// echoCap bounds every plugin-supplied value a refusal detail, a log
// line, an audit detail or lastErr repeats (the review of record, W-2:
// refusal details reached the audit table unbounded, 4 MiB per row).
const echoCap = 64

// echo renders a plugin-supplied value for a refusal detail, a log line,
// an audit detail or lastErr: quoted, so a reader can tell its extent and
// a control or bidirectional character shows as an escape, and cut to
// echoCap bytes on a rune boundary, with an ellipsis when it was cut.
// ONE helper for every such echo, so none is missed.
func echo(s string) string {
	if len(s) <= echoCap {
		return strconv.Quote(s)
	}
	return strconv.Quote(TruncateUTF8(s, echoCap)) + "\u2026"
}

// detailCap bounds a whole refusal detail: it may carry the plugin's own
// error text from the wire.
const detailCap = 512

// capDetail cuts a refusal detail to detailCap bytes on a rune boundary.
func capDetail(s string) string {
	if len(s) <= detailCap {
		return s
	}
	return TruncateUTF8(s, detailCap) + "\u2026"
}

// SchemaExpansionError: a described configSchema expands, over its
// subschema and reference graph, past the bound (design 5.3, row G16):
// validating a config against it would not be bounded in time, and the
// grouping step re-validates configs. A reference cycle counts once.
type SchemaExpansionError struct {
	Expansion int64
	Bound     int
}

// SchemaKeywordError: a described configSchema uses a keyword the wire
// refuses outright (design 5.3, row G16, the ruling at 054c8780):
// $dynamicRef or $recursiveRef, in a keyword position anywhere in the
// document. The validator resolves them at validation time (to the
// outermost $dynamicAnchor of that name in scope), so no static cost can
// see where they go, and an 18-level chain of 2.5 KB validated the empty
// config for seconds while computing an expansion of 5. A config schema
// has no use for dynamic recursion: a rule that cannot be escaped beats
// a model that must be kept exact. At is the keyword's position, its
// JSON pointer in the schema.
type SchemaKeywordError struct {
	Keyword string
	At      string
}

// Error implements error.
func (e *SchemaKeywordError) Error() string {
	return "the config schema uses the keyword " + e.Keyword + " at " + echo(e.At) +
		": a config schema has no use for dynamic recursion, and a reference resolved at validation time cannot be bounded at describe"
}

// Error implements error.
func (e *SchemaExpansionError) Error() string {
	n := strconv.FormatInt(e.Expansion, 10)
	if e.Expansion >= expansionSaturation {
		n = "at least " + n
	}
	return "the config schema expands to " + n + " subschema applications over its reference graph (a reference cycle counted once), over the bound of " +
		strconv.Itoa(e.Bound) + ": validating a config against it would not be bounded in time"
}

// ExternalSchemaRefError: a described configSchema named a reference
// OUTSIDE itself — a file, a URL, a relative spelling that resolves to
// another location, a remote $schema — and the hermetic compile refused
// it (design 5.3, row G15). It carries the reference and nothing else:
// the host opened no file and dialed no URL, so not one byte of whatever
// the reference names can ride into the error, and from there into the
// audit row. The URL is rendered quoted, which also neutralizes any
// control or bidirectional character a plugin put into its reference.
type ExternalSchemaRefError struct {
	URL string
}

// SchemaDialectError: a described configSchema declared a dialect other
// than 2020-12 (design 2.2: "configSchema is JSON Schema draft 2020-12
// or null"). Asked is the $schema value as the plugin wrote it — the
// refusal names it, so the plugin's author sees what to change.
type SchemaDialectError struct {
	Asked string
}

// Error implements error.
func (e *SchemaDialectError) Error() string {
	return "the config schema declares dialect " + strconv.Quote(e.Asked) +
		"; the detector wire speaks JSON Schema draft 2020-12 only: write " + strconv.Quote(DetectorSchemaDialect) +
		" (a trailing # is tolerated), or leave $schema out"
}

// Error implements error.
func (e *ExternalSchemaRefError) Error() string {
	return "external schema reference refused: " + strconv.Quote(e.URL) +
		" (only references inside the described schema resolve; the host reads no file and makes no request on a plugin's behalf)"
}
