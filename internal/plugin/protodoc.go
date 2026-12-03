package plugin

// protodoc.go — the single source of truth for the GENERATED protocol
// docs (openspec: add-plugin-platform, user ruling: "plugin interfaces
// must be documented properly — auto-generated wherever possible").
//
// ProtocolDocument() describes the wire contract from the same Go
// source that implements it; internal/plugin/gendocs renders it into
//   - schemas/plugin-protocol.v1.json   (machine-readable method table)
//   - docs-site/docs/reference/plugins.md (the human reference)
// and a drift test fails the lane gate when either artifact goes stale
// (docs_drift_test.go). Hand-edits to those files are forbidden — edit
// this file and run go generate.

import "time"

// DocMethod is one wire method (request) or notification.
type DocMethod struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"` // request | notification
	Direction   string `json:"direction"`
	Params      string `json:"params,omitempty"` // shape summary (wire JSON)
	Result      string `json:"result,omitempty"` // shape summary (wire JSON)
	Description string `json:"description"`
	Since       string `json:"since,omitempty"`      // plugin API the method appeared in
	Status      string `json:"status,omitempty"`     // "" | deprecated
	Capability  string `json:"capability,omitempty"` // grammar capability gating it
	Timeout     string `json:"timeout,omitempty"`    // budget rule
}

// DocTimeout documents a named budget.
type DocTimeout struct {
	Name        string `json:"name"`
	Default     string `json:"default"`
	Description string `json:"description"`
}

// DocDocument is the whole rendered contract.
type DocDocument struct {
	API          string           `json:"api"`
	APIRange     string           `json:"apiRange"`
	Transport    string           `json:"transport"`
	MaxWireLine  string           `json:"maxWireLine"`
	Capabilities []CapabilitySpec `json:"capabilities"`
	Resources    []Resource       `json:"resources"`
	Timeouts     []DocTimeout     `json:"timeouts"`
	Methods      []DocMethod      `json:"methods"`
	Scratch      string           `json:"scratch"`
}

// ProtocolDocument builds the contract description (the generator and
// the drift test both call THIS — one source, two consumers).
func ProtocolDocument() DocDocument {
	return DocDocument{
		API:          PluginAPI,
		APIRange:     PluginAPIRange,
		Transport:    "JSON-RPC 2.0 over the plugin process's stdin/stdout, one JSON message per line (newline-delimited, same framing family as MCP stdio). stderr is host-captured diagnostics, never protocol. Host→plugin carries requests and notifications; plugin→host carries responses and only the log and progress notifications (plugin→host REQUESTS do not exist in v1; the scoped API client is the named slice-2 extension).",
		MaxWireLine:  "64 MiB",
		Capabilities: Capabilities(),
		Resources:    Resources(),
		Timeouts: []DocTimeout{
			{Name: "handshake", Default: DefaultHandshakeTO.String(), Description: "initialize exchange, per attempt"},
			{Name: "call (default)", Default: DefaultCallTimeout.String(), Description: "health.check, transform.apply, issueTemplate.prefill, requestEvent.handle, event.deliver, format.describe, analytics.*, detector.describe, detector.detect, detector.rules (a progress notification never extends a detect call)"},
			{Name: "format.detect", Default: DefaultDetectTimeout.String(), Description: "bounded detection: per-file read capped at " + itoa64(DefaultDetectReadBytes>>10) + " KiB, whole call capped in time"},
			{Name: "format.convert", Default: DefaultConvertTimeout.String(), Description: "large budget: a slow healthy convert must not trip the hang breaker. Every progress notification resets the deadline; cancel aborts."},
		},
		Methods: []DocMethod{
			{Name: MethodInitialize, Kind: "request", Direction: "host→plugin", Since: "1.0.0",
				Params:      `{"host": {"name", "version"}, "api": "1.3.0", "apiRange": ">=1.0.0 <2.0.0", "capabilities": ["provider:results.format", …]}`,
				Result:      `{"plugin": {"id", "name", "version"}, "api": "1.3.0", "capabilities": ["provider:results.format", …]}`,
				Description: "Handshake. Version rule (1.1.0): the plugin returns the version it WILL speak, within BOTH ranges (host range ∩ manifest range); the host picks the highest common version and speaks exactly it. 1.0.0 plugins answer 1.0.0 (exact echo of the 1.0.0 rule). apiRange is new in 1.1.0; 1.0.0 hosts never send it and 1.0.0 plugins ignore it. Capabilities are the registry's canonical grammar names (the pre-grammar 1.0.0 bare names were dropped in alpha). The process must implement at least what the manifest declares; extra handshake capabilities are tolerated with a warning (wire-tolerant) while the manifest itself stays strict."},
			{Name: NotifInitialized, Kind: "notification", Direction: "host→plugin", Since: "1.0.0", Params: "{}",
				Description: "Handshake acceptance; normal hook traffic may begin."},
			{Name: NotifConfigDeliver, Kind: "notification", Direction: "host→plugin", Since: "1.0.0",
				Params:      `{"name": "<credential-name>", "values": {…}}`,
				Description: "Pushes the plugin's named credential right after initialized: never through the environment, never through the manifest."},
			{Name: MethodHealthCheck, Kind: "request", Direction: "host→plugin", Since: "1.0.0", Params: "{}", Result: `{"status": "ok"|"degraded", "detail?": "…"}`,
				Description: "Liveness/health probe; timeouts count toward the circuit breaker.", Timeout: "call (default)"},
			{Name: MethodTransformApply, Kind: "request", Direction: "host→plugin", Since: "1.0.0", Capability: CapResultsTransform, Timeout: "call (default)",
				Params:      `{"results": [/* full normalized batch */]}`,
				Result:      `{"results": [/* FULL mutated batch, same length */]}`,
				Description: "In-line ingest transform. Plugins may add labels/properties, never rewrite identities, never add or drop results. Declared in the manifest transforms[] with a fail policy."},
			{Name: MethodFormatDescribe, Kind: "request", Direction: "host→plugin", Since: "1.1.0", Capability: CapResultsFormat, Timeout: "call (default)",
				Params: `{}`, Result: `{"formats": [{"id", "name", "priority?", "hints?": ["…"]}]}`,
				Description: "Registration-time descriptor list. Priority orders plugin detection (higher first; ties by plugin id). One call per plugin at start. The registration surface of plugin API 1.1.0 and later: a format plugin negotiating below 1.1.0 is refused at spawn (the deprecated 1.0.x id/name registration call was removed at " + MethodDeprecationsRemovedIn + ", its host adapter with it)."},
			{Name: MethodFormatDetect, Kind: "request", Direction: "host→plugin", Since: "1.1.0", Capability: CapResultsFormat, Timeout: "format.detect",
				Params: `{"format": "junit", "path": "/local/path", "maxReadBytes": 65536}`, Result: `{"detected": true, "confidence": 0.9, "detail?": "…"}`,
				Description: "Classify one local path (file or directory). BOUNDED: read at most maxReadBytes per probed file; answer within the detect budget. Highest confidence wins when several plugins claim a source; a confidence TIE is an error. A down plugin is never silently skipped (distinct unavailable error)."},
			{Name: MethodFormatConvert, Kind: "request", Direction: "host→plugin", Since: "1.1.0", Capability: CapResultsFormat, Timeout: "format.convert",
				Params:      `{"format": "junit", "path": "/local/path", "scratchDir": "/host/created/scratch"}`,
				Result:      `{"results": 12, "files": 14, "warnings?": ["…"], "checksums?": {"file-name": "sha256-hex"}}`,
				Description: "Claim-check convert: the wire result is a SMALL summary; the batch travels over the filesystem as a native allure-results layout written into the host-created scratch dir. The host validates layout (flat, regular files), rejects symlinks, enforces size + file-count caps, schema-validates every *-result.json and verifies reported checksums, then ingests through the existing Emitter/batch pipeline. Send progress notifications (with the request id) to keep the deadline alive; honor cancel."},
			{Name: MethodIssuePrefill, Kind: "request", Direction: "host→plugin", Since: "1.0.0", Capability: CapDefectsTemplate, Timeout: "call (default)",
				Params: `{"project", "testrun_ref?", "result?"}`, Result: `{"title", "body", "labels?": ["…"]}`,
				Description: "Advisory issue-template prefill for a result (title/body/labels seeds)."},
			{Name: MethodRequestEvent, Kind: "request", Direction: "host→plugin", Since: "1.0.0", Capability: CapRequestsGate, Timeout: "call (default)",
				Params:      `{"type", "actor", "project", "subject": {"kind", "id"}, "op?", "payload?", "occurred_at"}`,
				Result:      `{"action": "allow"|"deny"|"suggest", "mutations?": [{"op", "path?", "value?"}], "reason?"}`,
				Description: "In-flight mutation gate. ADVICE ONLY in v1: suggested mutations are applied by the caller through the recorded pipeline."},
			{Name: MethodEventDeliver, Kind: "request", Direction: "host→plugin", Since: "1.0.0", Capability: CapEventsObserve, Timeout: "call (default)",
				Params:      `{"event": {"id", "type", "project", "testrun", "actor", "occurred_at", "payload"}, "notification": {"subscription_id", "audience", "recipient", "digest", "batch_count", "reason?"}}`,
				Result:      `{"accepted": true, "detail?": "…"}`,
				Description: "One routed event pushed to a subscribed plugin. The ack is load-bearing: accepted=false with a detail is a terminal channel refusal the router audits as failed."},
			{Name: MethodAnalyticsDescribe, Kind: "request", Direction: "host→plugin", Since: "1.1.0", Capability: CapAnalyticsCollector, Timeout: "call (default)",
				Params:      `{"scriptUrl", "siteId"}`,
				Result:      `{"name", "scriptTag", "cspScript?": ["https://…"], "cspConnect?": ["https://…"], "configSchema?": {…}}`,
				Description: "PROPOSES script tag + CSP origins for one resolved configuration. The host validates origins against the OPERATOR ALLOWLIST before extending CSP, so a plugin can never widen the CSP by itself. The script tag must disable auto-pageview tracking (route names, never resolved paths)."},
			{Name: MethodAnalyticsForwardEvent, Kind: "request", Direction: "host→plugin", Since: "1.1.0", Capability: CapAnalyticsCollector, Timeout: "call (default)",
				Params: `{"scriptUrl", "siteId", "event": {"name", "url?", "props?"}}`, Result: `{"accepted": true}`,
				Description: "One server-side analytics event (fire-and-forget: the host drops-and-counts transport errors, never retries)."},
			{Name: MethodDetectorDescribe, Kind: "request", Direction: "host→plugin", Since: "1.2.0", Capability: CapTriageDetector, Timeout: "call (default)",
				Params:      `{}`,
				Result:      `{"detectors": [{"id": "failing-file", "name": "Failing file", "description": "…", "generation": "3", "needs": ["status", "trace"], "types": [{"name": "plugin:failing-file", "role": "primary", "confidence": "high", "strictness": "window", "warning": ""}], "configSchema": null}]}`,
				Description: "Registration-time detector list, called once per process spawn after initialized. The detector set and every detector's type set MUST equal the manifest's detectors: declaration (extra AND missing entries are refused) and each role must repeat the manifest's. name is at most 80 bytes, description and warning at most 400; all three refuse control characters, line and paragraph separators, zero-width characters and bidirectional overrides and isolates (they render as untrusted single-line text). generation is the formula generation (`[A-Za-z0-9._-]{1,32}`); needs is a subset of status | message | trace | stable_key; configSchema is null or a JSON Schema in the 2020-12 dialect only. Its $schema, when present, must be https://json-schema.org/draft/2020-12/schema (a trailing # is tolerated, and an absent $schema means the same dialect); any other dialect, including the bare json-schema.org/schema alias, is refused and named. The schema must compile hermetically, sit under 16 KiB and expand to at most 10,000 subschema applications over its reference graph (a reference cycle counted once): a $ref naming a file or a URL is refused, only references inside the schema resolve, and the host reads no file and makes no request on the plugin's behalf. The keywords $dynamicRef and $recursiveRef are refused outright wherever they appear as keywords: a config schema has no use for dynamic recursion, and a reference resolved at validation time cannot be bounded at describe. A plugin cannot claim refines edges. A refused describe is a protocol error: the plugin restarts, and the host breaker disables it on the third consecutive refusal."},
			{Name: MethodDetectorDetect, Kind: "request", Direction: "host→plugin", Since: "1.2.0", Capability: CapTriageDetector, Timeout: "call (default)",
				Params:      `{"detector": "failing-file", "generation": "3", "config": {}, "requests": [{"i": 0, "status": "failed", "message": "…", "trace": "…"}]}`,
				Result:      `{"generation": "3", "results": [{"i": 0, "facts": [{"type": "plugin:failing-file", "key": "failed\nshop.spec.ts\n"}]}]}`,
				Description: "Batched, Keys-only detection. The request carries ONLY the fields named in the detector's needs per request (i plus status | message | trace | stableKey, and never a result, project, org or case id or a stored hash): at most 500 requests and 8 MiB of JSON per call, message and trace truncated to 16 KiB on a rune boundary and stableKey to 512 B. The echoed generation MUST equal the request's. Each fact names a type the plugin owns and a readable Key (non-empty, at most 512 bytes, valid UTF-8 judged on the raw bytes before decoding; an escaped U+FFFD is accepted); at most 4 facts per result and one per type. A missing entry, or facts: [], is a lawful decline. Structural garbage (a wrong shape, a bad i, a generation mismatch, a response over 4 MiB) rejects the batch; content garbage drops the fact or the result; an answer whose every fact is invalid is an error. A progress notification never extends this call's deadline; three consecutive hangs disable the plugin."},
			{Name: MethodDetectorRules, Kind: "request", Direction: "host→plugin", Since: "1.3.0", Capability: CapTriageRules, Timeout: "call (default)",
				Params:      `{}`,
				Result:      `{"rules": [{"key": "timeout-checkout", "name": "Checkout timeout", "description": "A checkout step that timed out.", "messageRe": "timed out after", "traceRe": "at checkout"}]}`,
				Description: "The plugin's proposed tier-0 rules, called once per process spawn after initialized (after detector.describe when the plugin declares both). The params are {}: no project, org, case, result or defect id crosses in either direction. At most 100 entries, at most 4 MiB. key matches `^[a-z0-9][a-z0-9-]{0,63}$` and is unique in the answer; name is required, at most 80 bytes; description at most 400 bytes; both refuse control characters, line and paragraph separators, zero-width characters and bidirectional overrides and isolates (the detector text law). Each regex is at most 2 KiB and must compile under the host's engine (Go RE2: no backtracking); the pair is never both empty. REFUSED BY PRESENCE: an entry carrying targetDefectId, target, defectId, mode, autoMerge or priority refuses the whole answer — a proposal is standalone by construction, and a target, a mode, the routing flag and a priority are the human's at accept, never the plugin's; any other unknown field is tolerated. Structural garbage refuses the whole answer (over the cap, not an object, rules absent, null or not a list, over 100 entries, a duplicate or malformed key, a missing or empty name, a refused field): one plugin.rules_rejected audit row per refused spawn naming the field, and the plugin runs on without its rules for that spawn (no restart, no breaker count: its other capabilities keep running). Content garbage drops the ENTRY and counts it in one rate-limited log line per plugin per second (a non-compiling or over-long regex, an empty pair, an unclean or over-long name or description); an answer whose every entry was dropped is refused. An empty list is a valid answer: the plugin proposes nothing this spawn. A plugin that declares the capability but negotiates below 1.3.0 is never asked. Every proposal is INERT: it lands per project as a waiting row a human accepts, or the project admin's opt-in merges under a fence (standalone, the confirm gate, below every human-authored rule)."},
			{Name: NotifProgress, Kind: "notification", Direction: "plugin→host", Since: "1.1.0",
				Params:      `{"id": <request id>, "message?": "…", "percent?": 0-100}`,
				Description: "Resets the format.convert deadline for the named request id (proof of liveness; a slow healthy convert must never trip the hang breaker). Unknown ids are ignored."},
			{Name: NotifCancel, Kind: "notification", Direction: "host→plugin", Since: "1.1.0",
				Params:      `{"id": <request id>}`,
				Description: "Aborts the in-flight request id: the host's caller gave up (context ended or the convert window elapsed without progress). Stop work; drop the pending response."},
			{Name: NotifLog, Kind: "notification", Direction: "plugin→host", Since: "1.0.0",
				Params:      `{"level": "debug"|"info"|"warn"|"error", "message": "…"}`,
				Description: "Structured plugin log line (host re-logs with the plugin id)."},
			{Name: NotifShutdown, Kind: "notification", Direction: "host→plugin", Since: "1.0.0", Params: "{}",
				Description: "Host unload: exit 0 promptly (grace period, then process-group kill)."},
		},
		Scratch: "Scratch dirs are per-call, host-created, host-cleaned, mode 0700. The plugin writes a FLAT native allure-results layout: *-result.json (allure2 result schema: name and status required), attachment files (referenced by the results' attachments[].source), executor.json, environment.properties, categories.json. The host rejects: symlinks and any non-regular file, subdirectories, separator-carrying names, per-file/total/file-count overflows, *-result.json that is not valid JSON or lacks name or status, and checksum mismatches. The summary's files and results counts must match what the scratch dir actually holds, and every later read rechecks file regularity and size: output swapped after validation never reaches ingest.",
	}
}

func itoa64(n int64) string {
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
		b[i] = byte('0' + byte(n%10))
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// renderTimeoutLabels is used by tests to keep the budget table honest.
var _ = time.Second
