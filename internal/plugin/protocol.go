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

// The go:generate directive renders the protocol reference artifacts
// from ProtocolDocument() (protodoc.go): schemas/plugin-protocol.v1.json
// and docs/reference/plugin-protocol.md. The drift test fails the lane
// gate when the artifacts are stale.
//go:generate go run ./gendocs -root ../..

// Host-side plugin API version (the wire contract's own semver). A plugin
// declares the range of these it supports via manifest `api:`; the host
// refuses incompatible plugins naming both sides (IncompatibleError).
//
//	v1.0.0 — slice 1: initialize/health/transform/importFormats/
//	         issueTemplate/requestEvent + shutdown.
//	v1.1.0 — add-plugin-platform: capability grammar + resource
//	         registry; format.describe/detect/convert (claim-check:
//	         data rides the scratch dir, small JSON on the wire);
//	         analytics.describe/forwardEvent; progress/cancel
//	         notifications; api-field version negotiation (plugin
//	         returns what it will speak within both ranges; host sends
//	         its own range in apiRange).
//	v1.2.0 — add-detector-plugin-protocol: provider:triage.detector;
//	         detector.describe (the registration-time descriptor set)
//	         and detector.detect (batched, Keys-only, never an
//	         identity); the manifest `detectors:` declaration.
//	v1.3.0 — add-plugin-supplied-rules: provider:triage.rules;
//	         detector.rules (the plugin's proposed tier-0 rules, asked
//	         once per spawn after initialized, carrying no identity and
//	         no target). The 1.0.x importFormats.list adapter is REMOVED
//	         with this minor (the deprecation law's due removal): a
//	         provider:results.format plugin negotiating below 1.1.0 is
//	         refused at spawn, the removal named.
const (
	// PluginAPI is the host's CURRENT plugin API version.
	PluginAPI = "1.3.0"
	// PluginAPIRange is the range of plugin API versions this host can
	// speak (major-pinned).
	PluginAPIRange = ">=1.0.0 <2.0.0"
)

// Wire method names.
const (
	MethodInitialize     = "initialize"            // request
	NotifInitialized     = "initialized"           // notification
	MethodHealthCheck    = "health.check"          // request
	MethodTransformApply = "transform.apply"       // request
	MethodIssuePrefill   = "issueTemplate.prefill" // request
	MethodRequestEvent   = "requestEvent.handle"   // request
	// MethodDeprecationsRemovedIn is the plugin API minor where deprecated
	// WIRE METHODS die (the deprecation law: two protocol minors after
	// the deprecation). The one deprecated method, the 1.0.x format
	// registration call, was REMOVED at 1.3.0 together with the host's
	// one-cycle adapter for it: no method is deprecated today, and a
	// format plugin that negotiates below 1.1.0 is refused at spawn with
	// the removal named (DeprecatedMethodRemovedError). Capability-name
	// aliases are NOT covered: they were dropped outright in alpha
	// (resources.go).
	MethodDeprecationsRemovedIn = "1.3.0"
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

	// Format conversion (add-plugin-platform; gated by the
	// provider:results.format capability). Control plane only: bulk data
	// rides the host-created scratch directory (claim check).
	MethodFormatDescribe = "format.describe" // request → []FormatDescriptor
	MethodFormatDetect   = "format.detect"   // request → verdict + confidence
	MethodFormatConvert  = "format.convert"  // request → small summary JSON

	// Analytics provider (gated by provider:analytics.collector).
	MethodAnalyticsDescribe     = "analytics.describe"     // request
	MethodAnalyticsForwardEvent = "analytics.forwardEvent" // request

	// Detector provider (gated by provider:triage.detector; plugin API
	// 1.2.0, add-detector-plugin-protocol). Both are host→plugin requests.
	// detector.describe is the registration call (once per spawn, after
	// initialized); detector.detect is the batched Keys-only call. No
	// notification is added: the progress notification is deliberately
	// NOT honored for detector.detect (its deadline never moves).
	MethodDetectorDescribe = "detector.describe" // request → DetectorDescribeResult
	MethodDetectorDetect   = "detector.detect"   // request → DetectorDetectResult

	// Rules provider (gated by provider:triage.rules; plugin API 1.3.0,
	// add-plugin-supplied-rules). A host→plugin request, asked ONCE per
	// process spawn after initialized (and after the detector describe
	// when the plugin declares both): the plugin's proposed tier-0 rules.
	// The params are {} — no project, org, case, result or defect id
	// crosses in either direction; a rules plugin supplies a static set.
	// A refused answer is a protocol error that costs the plugin its rules
	// for that spawn and nothing else: its other capabilities keep running.
	MethodDetectorRules = "detector.rules" // request → DetectorRulesResult

	// NotifProgress (plugin→host, during format.convert): resets the
	// convert's deadline. A healthy long convert must never trip the
	// hang breaker — periodic progress proves liveness.
	NotifProgress = "progress" // notification (plugin→host)
	// NotifCancel (host→plugin, during format.convert): abort the call.
	// Sent when the host's caller context ends; the plugin should stop
	// and ignore the pending request id.
	NotifCancel = "cancel" // notification (host→plugin)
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
	// died marks the HOST's own answer to a pending call whose process
	// died before answering (markDead) — never a wire frame. The request
	// was written, so the caller reports ErrPluginDead, the same error as
	// its death-channel arm, whichever of the two its select takes.
	died bool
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
//
// Version negotiation (api law, 1.1.0): the host proposes its CURRENT
// version in `api` and declares its FULL supported range in `apiRange`
// (new in 1.1.0; absent from 1.0.0 hosts — a 1.0.0 plugin ignores it).
// The plugin answers with the version it WILL speak; the host accepts
// any answer inside both ranges (host range ∩ manifest range) and then
// speaks exactly that version. 1.0.0's exact-echo rule survives as a
// special case: a plugin that knows only 1.0.0 answers 1.0.0.
type InitializeParams struct {
	Host         HostInfo `json:"host"`
	API          string   `json:"api"`          // the host's current plugin API version
	Capabilities []string `json:"capabilities"` // capabilities the host offers
	// APIRange is the host's full supported range (">=1.0.0 <2.0.0").
	// Optional for 1.0.0-era wire tolerance: unknown fields are ignored
	// by 1.0.0 plugins, and 1.0.0 hosts never send it.
	APIRange string `json:"apiRange,omitempty"`
}

// PluginInfo identifies the plugin process.
type PluginInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

// InitializeResult is the plugin's answer: identity, the API version
// it will actually speak (within both ranges; 1.0.0 plugins echo the
// host's proposed version), and its capabilities (canonical grammar
// names; bare 1.0.0 names accepted below 1.3.0).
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

// ImportFormat is the id/name pair of one registered import format (the
// aggregation Host.ImportFormats answers; FormatRegistrations carries the
// full descriptors). The actual Format implementation (Sniff/Import) is
// host-side plumbing owned by the remote-import change; plugins register
// IDs there. Since plugin API 1.3.0 every format plugin registers through
// format.describe: the 1.0.x id/name registration call is gone.
type ImportFormat struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// --- format conversion (add-plugin-platform; provider:results.format) ------------
//
// Control plane / data plane split: the wire carries only small JSON;
// the converted batch rides the FILESYSTEM. The host creates a scratch
// directory per convert call, the plugin writes a NATIVE allure-results
// layout into it (flat: *-result.json, attachments, executor.json,
// environment.properties, categories.json), and the host validates the
// layout (no symlinks, no subdirectories, size + file-count caps,
// allure2 result JSON schema) before ingesting through the Emitter/
// batch pipeline. scratchDir is host-created and host-cleaned.

// FormatDescriptor is one format a provider plugin serves (replaces
// the id/name pair importFormats.list returned). Priority orders
// DETECTION: plugins are consulted after every core format, higher
// priority first; equal priority resolves by plugin id (deterministic).
type FormatDescriptor struct {
	ID       string   `json:"id"`                 // registry key + --format value (e.g. "junit")
	Name     string   `json:"name"`               // display name
	Priority int      `json:"priority,omitempty"` // higher = earlier in plugin detection order
	Hints    []string `json:"hints,omitempty"`    // detection hints for humans/docs (e.g. "*.xml testsuites root")
}

// formatDescribeResult answers format.describe: the formats this
// plugin serves (one call per plugin at registration; a plugin may
// serve several formats — detect/convert name the format explicitly).
type formatDescribeResult struct {
	Formats []FormatDescriptor `json:"formats"`
}

// FormatDetectParams asks a plugin to classify one local path (file or
// directory). The plugin reads AT MOST MaxReadBytes per probed file
// and must answer within the detect budget (bounded: size AND time).
type FormatDetectParams struct {
	Format       string `json:"format"`
	Path         string `json:"path"`                   // local path (v1: shared filesystem)
	MaxReadBytes int64  `json:"maxReadBytes,omitempty"` // per-file read cap for the probe (default 64 KiB)
}

// FormatDetectResult is the verdict. Confidence ∈ [0,1]; when several
// plugins claim a source the HIGHEST confidence wins and a confidence
// TIE is an error (never silent first-wins).
type FormatDetectResult struct {
	Detected   bool    `json:"detected"`
	Confidence float64 `json:"confidence"` // meaningful only when Detected
	Detail     string  `json:"detail,omitempty"`
}

// FormatConvertParams asks the plugin to convert one local path and
// write the native allure-results layout into scratchDir (host-created,
// host-cleaned; the plugin must not create or escape it).
type FormatConvertParams struct {
	Format     string `json:"format"`
	Path       string `json:"path"`
	ScratchDir string `json:"scratchDir"`
}

// FormatConvertResult is the SMALL wire summary of a convert (counts,
// warnings, checksums — the data itself is on the filesystem).
type FormatConvertResult struct {
	Results  int      `json:"results"`            // *-result.json files written
	Files    int      `json:"files"`              // every file written
	Warnings []string `json:"warnings,omitempty"` // non-fatal degradations
	// Checksums maps each written file name to its sha256 hex — the host
	// verifies integrity before ingest.
	Checksums map[string]string `json:"checksums,omitempty"`
}

// ProgressParams is the plugin→host progress notification during a
// long format.convert: it RESETS the convert's deadline (a slow but
// healthy convert must never trip the hang breaker). ID is the request
// id the progress belongs to; unknown ids are ignored.
type ProgressParams struct {
	ID      int64  `json:"id"`
	Message string `json:"message,omitempty"`
	Percent int    `json:"percent,omitempty"` // 0-100, optional
}

// CancelParams is the host→plugin cancel notification: abort the
// in-flight request id (the host's caller gave up; stop work, drop the
// pending response).
type CancelParams struct {
	ID int64 `json:"id"`
}

// --- analytics provider (add-plugin-platform; provider:analytics.collector) -------
//
// The shapes match internal/plugins/analytics 1:1 (the migration lifted
// that package onto this capability; the host owns the security
// surface — CSP origins are validated against an operator allowlist
// before anything joins the policy).

// AnalyticsEvent is one analytics event (analytics.forwardEvent).
type AnalyticsEvent struct {
	Name  string            `json:"name"`
	URL   string            `json:"url,omitempty"` // route name, never a resolved path
	Props map[string]string `json:"props,omitempty"`
}

// AnalyticsDescribeInput is the resolved provider configuration.
type AnalyticsDescribeInput struct {
	ScriptURL string `json:"scriptUrl"`
	SiteID    string `json:"siteId"`
}

// AnalyticsDescribeResult is the analytics.describe payload: the
// plugin's PROPOSAL — the host validates CSP origins against the
// operator allowlist before extending the policy.
type AnalyticsDescribeResult struct {
	Name         string         `json:"name"`
	ScriptTag    string         `json:"scriptTag"`              // complete <script> element; must disable auto-pageview tracking
	CSPScript    []string       `json:"cspScript,omitempty"`    // proposed script-src origins
	CSPConnect   []string       `json:"cspConnect,omitempty"`   // proposed connect-src origins
	ConfigSchema map[string]any `json:"configSchema,omitempty"` // the provider's config fragment
}

// analyticsForwardEventParams carries one event plus the resolved
// configuration the forward targets.
type analyticsForwardEventParams struct {
	ScriptURL string         `json:"scriptUrl"`
	SiteID    string         `json:"siteId"`
	Event     AnalyticsEvent `json:"event"`
}

// analyticsForwardEventResult is the ack (fire-and-forget semantics:
// errors drop-and-count at the host, never retried, never surfaced).
type analyticsForwardEventResult struct {
	Accepted bool `json:"accepted"`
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

// --- detector provider (add-detector-plugin-protocol; provider:triage.detector) ---
//
// A plugin detector is an adapter onto the ONE Detector interface: it
// DECLARES its detectors in the manifest (the load-time half: ids, type
// names, roles — known before any process speaks), DESCRIBES them once
// per spawn (roles repeated, confidence, formula generation, needs, the
// config schema) and answers DETECT calls with KEYS — readable strings
// the host alone hashes (the seam law: raw text in, Keys out, never an
// identity in either direction).

// The describe vocabulary (triage's DetectorType spellings on the wire).
const (
	DetectorRolePrimary = "primary" // attach-eligible
	DetectorRoleSuggest = "suggest" // routing hint only

	DetectorConfidenceHigh   = "high"
	DetectorConfidenceMedium = "medium"

	DetectorStrictnessMessage   = "message"
	DetectorStrictnessWindow    = "window"
	DetectorStrictnessCase      = "case+window"
	DetectorStrictnessAssertion = "assertion"

	// The needs vocabulary: the raw text fields a detector's formulas read.
	DetectorNeedStatus    = "status"
	DetectorNeedMessage   = "message"
	DetectorNeedTrace     = "trace"
	DetectorNeedStableKey = "stable_key"
)

// DetectorDescribeResult answers detector.describe: the plugin's
// detector set, which MUST equal its manifest declaration (design 2.2).
type DetectorDescribeResult struct {
	Detectors []DetectorDescriptor `json:"detectors"`
}

// DetectorDescriptor is one described plugin detector.
type DetectorDescriptor struct {
	ID           string                   `json:"id"`
	Name         string                   `json:"name"`         // single-line label, at most 80 bytes
	Description  string                   `json:"description"`  // single line, at most 400 bytes
	Generation   string                   `json:"generation"`   // the formula generation, [A-Za-z0-9._-]{1,32}
	Needs        []string                 `json:"needs"`        // subset of status | message | trace | stable_key
	Types        []DetectorTypeDescriptor `json:"types"`        // the plugin:<slug> types it serves
	ConfigSchema json.RawMessage          `json:"configSchema"` // null or JSON Schema draft 2020-12, at most 16 KiB
}

// DetectorTypeDescriptor is one type a described detector serves.
type DetectorTypeDescriptor struct {
	Name       string `json:"name"`       // plugin:<slug>, declared in the manifest
	Role       string `json:"role"`       // primary | suggest; EQUALS the manifest's
	Confidence string `json:"confidence"` // high | medium
	Strictness string `json:"strictness"` // message | window | case+window | assertion (a display hint)
	Warning    string `json:"warning"`    // single line, at most 400 bytes, untrusted text
}

// DetectorDetectParams is the host→plugin detector.detect request. The
// host sends ONLY the fields named in the detector's needs: a request
// entry carries `i` plus its needs, never a result, project, org or case
// id and never a stored hash or domain tag.
type DetectorDetectParams struct {
	Detector   string                  `json:"detector"`
	Generation string                  `json:"generation"` // the described generation the call keys under
	Config     json.RawMessage         `json:"config"`     // the group's resolved config; {} when the detector declares no schema
	Requests   []DetectorDetectRequest `json:"requests"`   // at most 500 entries, 8 MiB of request JSON per call
}

// DetectorDetectRequest is one batch entry on the wire: the batch-local
// index plus the declared needs (absent fields were not asked for).
type DetectorDetectRequest struct {
	I         int    `json:"i"`
	Status    string `json:"status,omitempty"`
	Message   string `json:"message,omitempty"` // truncated to 16 KiB on a rune boundary
	Trace     string `json:"trace,omitempty"`   // truncated to 16 KiB on a rune boundary
	StableKey string `json:"stableKey,omitempty"`
}

// DetectorDetectInput is one result's raw text as the host's caller
// hands it to the provider — the only shape that can reach the wire, so
// no identity exists to leak: the provider builds the wire entries from
// the declared needs alone.
type DetectorDetectInput struct {
	Status    string
	Message   string
	Trace     string
	StableKey string
}

// DetectorDetectResult is the wire answer: the echoed generation plus
// one entry per answered request. A missing entry, or `facts: []`, is a
// lawful decline.
type DetectorDetectResult struct {
	Generation string                `json:"generation"`
	Results    []DetectorDetectEntry `json:"results"`
}

// DetectorDetectEntry is one answered request.
type DetectorDetectEntry struct {
	I     int            `json:"i"`
	Facts []DetectorFact `json:"facts"` // at most 4, one per type
}

// DetectorFact is one answered fact: a type the plugin owns and a
// readable Key under the one Key law (non-empty, at most 512 bytes,
// valid UTF-8 — judged on the RAW wire bytes before decoding).
type DetectorFact struct {
	Type string `json:"type"`
	Key  string `json:"key"`
}

// --- rules provider (add-plugin-supplied-rules; provider:triage.rules) ---
//
// A rules plugin PROPOSES tier-0 rules (custom patterns) and never
// activates them: every proposal lands per project as an inactive,
// waiting row a human accepts, or the project admin's opt-in merges
// under a fence. The wire is therefore standalone-only by construction:
// an entry carries a stable key, a label, an optional description and a
// regex pair, and NOTHING else — a target, a mode, the routing flag or a
// priority is refused by PRESENCE (host.go), so a plugin can never say
// "replace over that defect" or "attach directly" on the wire.

// DetectorRulesResult answers detector.rules: the plugin's proposed
// rules for this spawn. At most RulesMaxPerAnswer entries; an empty list
// is a valid answer (the plugin proposes nothing this spawn).
type DetectorRulesResult struct {
	Rules []RuleProposal `json:"rules"`
}

// RuleProposal is one proposed rule as the plugin answers it (and as the
// validated set is stored and reported through Options.OnDetectorRules).
// Key matches the detector id shape (^[a-z0-9][a-z0-9-]{0,63}$) and is
// unique in the answer; each regex at most RulesRegexCap bytes and
// compiling under the host's engine; the pair is never both empty. A
// name and a description do not exist on this shape: the host stores
// and shows neither (a proposal is known by its key and shown by its
// plugin id and key), so their presence on the wire REFUSES the answer
// rather than being validated and dropped. Target, mode, flag and
// priority do not exist on it either: they are the human's at accept,
// never the plugin's.
type RuleProposal struct {
	Key       string `json:"key"`
	MessageRe string `json:"messageRe"`
	TraceRe   string `json:"traceRe,omitempty"`
}
