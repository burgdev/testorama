package plugin

// protocol.go — the plugin wire protocol (openspec: add-plugin-system,
// slice 1). DOCUMENTED FOR NON-GO AUTHORS in docs/explanation/plugins.md;
// examples/plugins/hello implements it with stdlib-only Go.
//
// Transport: JSON-RPC 2.0 over the plugin process's stdin/stdout, one
// JSON message per line (newline-delimited — same framing family as MCP
// stdio). stderr is host-captured for diagnostics, never protocol.
// Max message size: 64 MiB per line. Direction host→plugin carries
// requests and notifications; plugin→host carries responses and (only)
// the "log" notification — plugin→host REQUESTS do not exist in v1 (no
// callbacks; the scoped API client lands with slice 2).
//
// Lifecycle on the wire:
//
//	host → plugin: initialize (request)     params:  {host, api, capabilities}
//	plugin → host: result {plugin, api, capabilities}
//	host → plugin: initialized (notification)
//	… normal hook traffic …
//	host → plugin: shutdown (notification)  plugin must exit 0 promptly

import (
	"encoding/json"

	"github.com/burgdev/testorama/internal/model"
)

// Host-side plugin API version (the wire contract's own semver). A plugin
// declares the range of these it supports via manifest `api:`; the host
// refuses incompatible plugins naming both sides (IncompatibleError).
//
//	v1.0.0 — slice 1: initialize/health/transform/importFormats/
//	         issueTemplate/requestEvent + shutdown.
const (
	// PluginAPI is the host's CURRENT plugin API version.
	PluginAPI = "1.0.0"
	// PluginAPIRange is the range of plugin API versions this host can
	// speak (major-pinned).
	PluginAPIRange = ">=1.0.0 <2.0.0"
)

// Wire method names.
const (
	MethodInitialize        = "initialize"            // request
	NotifInitialized        = "initialized"           // notification
	MethodHealthCheck       = "health.check"          // request
	MethodTransformApply    = "transform.apply"       // request
	MethodImportFormatsList = "importFormats.list"    // request
	MethodIssuePrefill      = "issueTemplate.prefill" // request
	MethodRequestEvent      = "requestEvent.handle"   // request
	// MethodEventDeliver pushes one routed event to a subscribed plugin
	// (add-notifications). A REQUEST, not a notification: the response is
	// the plugin's ack — the router's audit trail needs "the channel took
	// it", which fire-and-forget cannot prove.
	MethodEventDeliver = "event.deliver" // request (events capability)
	NotifShutdown      = "shutdown"      // notification (host→plugin)
	NotifLog           = "log"           // notification (plugin→host)
	// NotifConfigDeliver pushes the plugin's named credential (the
	// imports.yaml pattern: plugins.yaml `credential: <name>` resolved
	// server-side) over the private stdio wire right after `initialized` —
	// never through the subprocess environment (which stays non-secret by
	// construction) and never through the manifest.
	NotifConfigDeliver = "config.deliver" // notification (host→plugin)
)

// Standard JSON-RPC error codes the host itself produces. Plugins may use
// any code; -32601 from a plugin means it does not implement the hook.
const (
	rpcCodeParse     = -32700
	rpcCodeMethodNF  = -32601
	rpcCodeInternal  = -32603
	rpcCodeIncompat  = -32000 // host: version negotiation failed
	rpcCodePluginErr = -32001 // plugin: hook-level failure
)

// --- envelope -----------------------------------------------------------------

// rpcRequest is a request (ID != 0) or notification (ID == 0). Params
// is ALWAYS emitted (no omitempty): the documented envelope carries
// params, and a plugin parsing req.params must never face an absent or
// null field because the host happened to pass an empty value.
type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

// rpcResponse is one response frame from the plugin.
type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// rpcError is the JSON-RPC error object.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Error renders the JSON-RPC error for logs and hook failures.
func (e *rpcError) Error() string {
	return jsonRPCErrorString(e.Code, e.Message)
}

func jsonRPCErrorString(code int, msg string) string {
	return "(" + itoa(code) + ") " + msg
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [24]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// --- initialize ----------------------------------------------------------------

// HostInfo identifies the host in the initialize handshake.
type HostInfo struct {
	Name    string `json:"name"`    // "testorama"
	Version string `json:"version"` // host build version
}

// InitializeParams is the host→plugin initialize request params.
type InitializeParams struct {
	Host         HostInfo `json:"host"`
	API          string   `json:"api"`          // the host plugin API version to speak
	Capabilities []string `json:"capabilities"` // capabilities the host offers
}

// PluginInfo identifies the plugin process.
type PluginInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

// InitializeResult is the plugin's answer: identity, the API version it
// will actually speak (v1: MUST echo the host's), and its capabilities.
type InitializeResult struct {
	Plugin       PluginInfo `json:"plugin"`
	API          string     `json:"api"`
	Capabilities []string   `json:"capabilities"`
}

// --- health ---------------------------------------------------------------------

// HealthResult is the health.check response. Status: "ok" | "degraded".
type HealthResult struct {
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
}

// --- transform ------------------------------------------------------------------

// transformParams carries the normalized batch to the plugin.
type transformParams struct {
	Results []model.Result `json:"results"`
}

// transformResult carries the FULL mutated batch back. Contract: same
// length, same stable keys — plugins may add labels/properties, never
// rewrite identities (spec 02: transforms mutate the normalized view).
type transformResult struct {
	Results []model.Result `json:"results"`
}

// --- import formats (add-remote-import D1: registry hook) ------------------------

// ImportFormat is one registered import format descriptor. The actual
// Format implementation (Sniff/Import) is host-side plumbing owned by
// the remote-import change; plugins register IDs there.
type ImportFormat struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// importFormatsResult answers importFormats.list.
type importFormatsResult struct {
	Formats []ImportFormat `json:"formats"`
}

// --- issue template / prefill ------------------------------------------------------

// IssueContext is the case-side input for issue prefill (spec 12 tracker
// adapters consume the output; today a plugin supplies title/body seeds).
type IssueContext struct {
	Project    string        `json:"project"`
	TestRunRef string        `json:"testrun_ref,omitempty"`
	Result     *model.Result `json:"result,omitempty"`
}

// IssuePrefill is the plugin's suggestion for a new issue.
type IssuePrefill struct {
	Title  string   `json:"title"`
	Body   string   `json:"body"`
	Labels []string `json:"labels,omitempty"`
}

// issuePrefillResult mirrors IssuePrefill (kept separate so the wire
// stays a stable contract while the host-side type evolves).
type issuePrefillResult struct {
	Title  string   `json:"title"`
	Body   string   `json:"body"`
	Labels []string `json:"labels,omitempty"`
}

// --- request events (triage mutations) ----------------------------------------------

// RequestEvent is the general "something is being requested / mutated"
// hook (triage mutations today: label/status changes on cases and
// defects). Plugins are advisory in v1: they answer with suggested
// mutations the caller applies through the recorded pipeline (spec 03
// determinism — trust is not a license to bypass it).
type RequestEvent struct {
	Type       string         `json:"type"`  // e.g. triage.mutate
	Actor      string         `json:"actor"` // user:<id> | system | plugin:<id>
	Project    string         `json:"project"`
	Subject    RequestSubject `json:"subject"`
	Op         string         `json:"op,omitempty"`      // e.g. label.add
	Payload    map[string]any `json:"payload,omitempty"` // op-specific detail
	OccurredAt int64          `json:"occurred_at"`       // unix ms
}

// RequestSubject names what the event is about.
type RequestSubject struct {
	Kind string `json:"kind"` // testrun | testcase | defect | result
	ID   string `json:"id"`
}

// RequestResponse is the plugin's verdict/suggestion. Action: "allow"
// (no objection), "deny" (object, with reason) or "suggest" (mutations).
type RequestResponse struct {
	Action    string     `json:"action"` // allow | deny | suggest
	Mutations []Mutation `json:"mutations,omitempty"`
	Reason    string     `json:"reason,omitempty"`
}

// Mutation is one suggested triage mutation.
type Mutation struct {
	Op    string `json:"op"` // label.add | label.remove | status.set | defect.suggest
	Path  string `json:"path,omitempty"`
	Value string `json:"value,omitempty"`
}

// requestEventResult mirrors RequestResponse on the wire.
type requestEventResult struct {
	Action    string     `json:"action"`
	Mutations []Mutation `json:"mutations,omitempty"`
	Reason    string     `json:"reason,omitempty"`
}

// --- event delivery (add-notifications) --------------------------------------------

// EventMessage is one routed event pushed to a subscribed plugin. The
// payload is the canonical event_outbox row verbatim (e.g. testrun.finished
// carries reason + presented verdict + counters; defect.state_changed
// carries from/to) — the plugin interprets, the host stays channel-agnostic.
type EventMessage struct {
	ID         string         `json:"id"`          // event outbox id (dedupe/order key)
	Type       string         `json:"type"`        // e.g. testrun.finished
	Project    string         `json:"project"`     // project id
	TestRun    string         `json:"testrun"`     // testRun id ("" when not run-scoped)
	Actor      string         `json:"actor"`       // system | user:<id> | plugin:<id>
	OccurredAt int64          `json:"occurred_at"` // unix ms
	Payload    map[string]any `json:"payload"`
}

// EventNotification is the routing context around one delivered event:
// WHICH subscription matched, WHO it is for, and HOW the channel should
// render it. Recipient is the channel address (an email address for the
// email plugin); the host does not interpret it.
type EventNotification struct {
	SubscriptionID string `json:"subscription_id"`
	Audience       string `json:"audience"`         // user:<id> | group:<name> | raw principal actor
	Recipient      string `json:"recipient"`        // channel address (e.g. email); may be ""
	Digest         string `json:"digest"`           // immediate | per-run | daily (digest context for rendering)
	BatchCount     int    `json:"batch_count"`      // digest batches: events folded into this delivery
	Reason         string `json:"reason,omitempty"` // routing note (e.g. digest flush)
}

// EventDeliverParams is the event.deliver request params.
type EventDeliverParams struct {
	Event        EventMessage      `json:"event"`
	Notification EventNotification `json:"notification"`
}

// EventDeliverResult is the plugin's ack. Accepted=false with a Detail is
// a terminal channel refusal (bad address, unconfigured sink) — the router
// audits it as failed rather than retrying.
type EventDeliverResult struct {
	Accepted bool   `json:"accepted"`
	Detail   string `json:"detail,omitempty"`
}

// eventDeliverResult mirrors EventDeliverResult on the wire.
type eventDeliverResult struct {
	Accepted bool   `json:"accepted"`
	Detail   string `json:"detail,omitempty"`
}
