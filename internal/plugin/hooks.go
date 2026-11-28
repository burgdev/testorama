package plugin

// hooks.go — the host-side hook contract (openspec: add-plugin-system,
// slice 1). These interfaces are what the rest of Testorama calls; the
// stdio subprocess is an implementation detail behind them.
//
// The set (from the change's design):
//
//   - Transform          — ingest-time metrics extraction / label
//                          enrichment (generalizes internal/ingest's
//                          organically-grown transform hook)
//   - ImportFormats      — ImportFormat registration (add-remote-import
//                          D1: an internal report style is a plugin)
//   - IssueTemplate      — issue prefill (title/body/labels seeds)
//   - RequestEvent       — general request hook for triage mutations
//
// Every hook is synchronous with a per-call budget (default 5 s, spec 07)
// and fail policies from the manifest/config. Plugins are advisory on the
// request path and pure on the transform path: a plugin never bypasses
// the recorded pipeline (spec 03 determinism).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/model"
)

// Default call budgets and restart policy (spec 07; overridable where
// noted in Options/config).
const (
	DefaultCallTimeout    = 5 * time.Second
	DefaultHandshakeTO    = 10 * time.Second
	DefaultShutdownGrace  = 3 * time.Second
	DefaultBackoff        = 250 * time.Millisecond
	MaxBackoff            = 2 * time.Second
	DefaultMaxConsecutive = 3                // circuit breaker threshold (spec 07)
	StableUptime          = 30 * time.Second // uptime that resets the failure streak
)

// Transform is the ingest transform hook (mirrors ingest.Transform —
// re-declared here so the plugin core does not depend on the data plane;
// slice 2 wires an adapter into the ingest chain).
type Transform interface {
	// Kind is the lane: "plugin".
	Kind() string
	// ID is the plugin id.
	ID() string
	// Version is the plugin's own version.
	Version() string
	// Policy is the fail policy for Apply errors.
	Policy() FailPolicyName
	// Apply mutates the normalized results in place. Contract: plugins
	// return the FULL batch, same length; the host restores transport-only
	// fields (Source) and enforces the length.
	Apply(ctx context.Context, results []model.Result) error
}

// ImportFormatRegistration pairs a registered format with its plugin
// (consumed by the remote-import format registry).
type ImportFormatRegistration struct {
	PluginID string
	Format   ImportFormat
}

// IssueTemplate is the issue prefill hook.
type IssueTemplate interface {
	ID() string
	// PrefillIssue suggests title/body/labels for a new issue about a
	// result. Errors are the caller's to apply policy on (advisory hook:
	// a failing prefill never blocks issue creation).
	PrefillIssue(ctx context.Context, issue IssueContext) (IssuePrefill, error)
}

// RequestEventHook is the general request hook for triage mutations.
type RequestEventHook interface {
	ID() string
	// HandleRequest asks the plugin to react to an in-flight mutation.
	// v1 contract: ADVICE ONLY — the response's mutations are applied by
	// the caller through the recorded pipeline, never by the plugin.
	HandleRequest(ctx context.Context, event RequestEvent) (RequestResponse, error)
}

// EventHook pushes one routed event to a subscribed plugin (events
// capability, add-notifications). Unlike the advisory hooks above, the
// plugin is the ACTOR (it sends the notification); the ack is therefore
// load-bearing — callers audit it.
type EventHook interface {
	ID() string
	// DeliverEvent pushes the event + routing context. The result's
	// Accepted=false is a terminal channel refusal (audit as failed);
	// transport errors may be transient (the router's cursor decides).
	DeliverEvent(ctx context.Context, params EventDeliverParams) (EventDeliverResult, error)
}

// --- adapters over one plugin's process ---------------------------------------

// transformHook adapts a running plugin to Transform.
type transformHook struct {
	p *pluginState
}

func (t transformHook) Kind() string { return "plugin" }
func (t transformHook) ID() string   { return t.p.manifest.ID }
func (t transformHook) Version() string {
	return t.p.manifest.Version
}
func (t transformHook) Policy() FailPolicyName { return t.p.failPolicy() }

// Apply round-trips the batch over the wire. On success the caller's
// slice is mutated in place with the plugin's view (transport-only
// Source fields are preserved). A nil batch is sent as an EXPLICIT
// {"results":[]} — the documented shape — never as null or an omitted
// params: a doc-following plugin must not see fail policy fire on an
// empty batch.
func (t transformHook) Apply(ctx context.Context, results []model.Result) error {
	if results == nil {
		results = []model.Result{}
	}
	raw, err := t.p.callHook(ctx, MethodTransformApply, transformParams{Results: results})
	if err != nil {
		return err
	}
	var out transformResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return &ProtocolError{PluginID: t.ID(), Detail: fmt.Sprintf("transform.apply result is not valid JSON: %v", err)}
	}
	if len(out.Results) != len(results) {
		return &ProtocolError{PluginID: t.ID(), Detail: fmt.Sprintf(
			"transform.apply returned %d results for %d sent — plugins may mutate results, never add or drop them", len(out.Results), len(results))}
	}
	for i := range results {
		src := results[i].Source
		results[i] = out.Results[i]
		results[i].Source = src
	}
	return nil
}

// issueTemplateHook adapts a running plugin to IssueTemplate.
type issueTemplateHook struct{ p *pluginState }

func (h issueTemplateHook) ID() string { return h.p.manifest.ID }

func (h issueTemplateHook) PrefillIssue(ctx context.Context, issue IssueContext) (IssuePrefill, error) {
	raw, err := h.p.callHook(ctx, MethodIssuePrefill, issue)
	if err != nil {
		return IssuePrefill{}, err
	}
	var out issuePrefillResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return IssuePrefill{}, &ProtocolError{PluginID: h.ID(), Detail: fmt.Sprintf("issueTemplate.prefill result is not valid JSON: %v", err)}
	}
	return IssuePrefill{Title: out.Title, Body: out.Body, Labels: out.Labels}, nil
}

// requestEventHook adapts a running plugin to RequestEventHook.
type requestEventHook struct{ p *pluginState }

func (h requestEventHook) ID() string { return h.p.manifest.ID }

func (h requestEventHook) HandleRequest(ctx context.Context, event RequestEvent) (RequestResponse, error) {
	raw, err := h.p.callHook(ctx, MethodRequestEvent, event)
	if err != nil {
		return RequestResponse{}, err
	}
	var out requestEventResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return RequestResponse{}, &ProtocolError{PluginID: h.ID(), Detail: fmt.Sprintf("requestEvent.handle result is not valid JSON: %v", err)}
	}
	if out.Action == "" {
		return RequestResponse{}, &ProtocolError{PluginID: h.ID(), Detail: `requestEvent.handle result is missing "action" (allow | deny | suggest)`}
	}
	return RequestResponse{Action: out.Action, Mutations: out.Mutations, Reason: out.Reason}, nil
}

// eventHook adapts a running plugin to EventHook.
type eventHook struct{ p *pluginState }

func (h eventHook) ID() string { return h.p.manifest.ID }

// DeliverEvent round-trips one routed event. A missing "accepted" key in
// the result is a protocol error: an ack-losing plugin would read as
// delivered while having dropped the notification on its floor.
func (h eventHook) DeliverEvent(ctx context.Context, params EventDeliverParams) (EventDeliverResult, error) {
	raw, err := h.p.callHook(ctx, MethodEventDeliver, params)
	if err != nil {
		return EventDeliverResult{}, err
	}
	var out eventDeliverResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return EventDeliverResult{}, &ProtocolError{PluginID: h.ID(), Detail: fmt.Sprintf("%s result is not valid JSON: %v", MethodEventDeliver, err)}
	}
	return EventDeliverResult{Accepted: out.Accepted, Detail: out.Detail}, nil
}

// --- detector provider (add-detector-plugin-protocol) -----------------------------
//
// THE DETECT ADAPTER. detector.detect rides pr.call — NEVER longCall: a
// progress notification never moves its deadline (design 4.3; H3 pins
// it). The host sends ONLY the declared needs — G12's law holds at this
// boundary by construction, because the input type carries no identity
// to leak — re-applies the text caps so no caller can exceed them, and
// refuses a call over 500 requests or 8 MiB without touching the wire
// (the caller splits the group). The answer is validated whole:
// STRUCTURAL garbage rejects the batch (a ProtocolError, no facts),
// CONTENT garbage drops the fact or the result and is logged
// rate-limited, and an answer whose every fact was invalid is an error
// that still carries the counts (G10) — the producer is broken, not
// declining.

// Detector wire caps (design 2.2 and 2.3).
const (
	DetectorMaxRequestsPerCall = 500
	DetectorMaxRequestBytes    = 8 << 20
	DetectorMaxResponseBytes   = 4 << 20
	DetectorMaxFactsPerResult  = 4
	DetectorTextCap            = 16 << 10 // message and trace, on a rune boundary
	DetectorStableKeyCap       = 512
	DetectorNameCap            = 80
	DetectorDescriptionCap     = 400
	DetectorWarningCap         = 400
	DetectorGenerationCap      = 32
	DetectorConfigSchemaCap    = 16 << 10
)

// DetectorProvider is one RUNNING plugin's detector surface (the host-
// side hook, like FormatProvider). One provider per plugin process: the
// per-process one-in-flight lock the design places at the triage bridge
// keys on ID().
type DetectorProvider interface {
	// ID is the plugin id (the process identity).
	ID() string
	// Detector answers the plugin's CURRENT describe for one detector id
	// — a live read, so a respawn's new generation is seen at once
	// (ok=false while the plugin does not serve it).
	Detector(detectorID string) (DetectorDescriptor, bool)
	// Detect sends one detector.detect call for the batch and answers
	// the VALIDATED result. Generation is the generation the call keyed
	// under (the plugin's current describe — the caller stores under
	// it). A timeout is a *TimeoutError and feeds the host's hang
	// streak; a disabled plugin answers ErrCircuitOpen; a plugin that is
	// not running — or whose process was replaced before the write —
	// answers ErrDetectorUnavailable wrapping ErrNotSent (nothing was
	// sent: the caller records no outcome); a process that dies AFTER the
	// call was written answers ErrPluginDead; a detector with no valid
	// describe answers ErrDetectorUnavailable; STRUCTURAL garbage and an
	// all-invalid answer are a *ProtocolError carrying the reason. The outcome's
	// Answered and Dropped let the caller finish the content law it
	// alone can judge (G8, G10 after its own drops).
	Detect(ctx context.Context, detectorID string, config json.RawMessage, reqs []DetectorDetectInput) (DetectorDetectOutcome, error)
}

// DetectorDetectOutcome is a validated detect answer: the surviving
// facts per answered request, and the counts the caller needs.
type DetectorDetectOutcome struct {
	Generation string
	Results    []DetectorDetectAnswer
	// Answered counts every fact the plugin answered (valid or not).
	Answered int
	// Dropped counts the facts dropped as CONTENT garbage (G6, G7, G9).
	Dropped int
}

// DetectorDetectAnswer is one answered request whose valid facts remain
// (at most 4, one per type), in the plugin's order.
type DetectorDetectAnswer struct {
	I     int
	Facts []DetectorFact
}

// detectorProvider adapts one running pluginState to DetectorProvider.
type detectorProvider struct{ p *pluginState }

func (d detectorProvider) ID() string { return d.p.manifest.ID }

// Detector is the live read of the current process's describe.
func (d detectorProvider) Detector(detectorID string) (DetectorDescriptor, bool) {
	d.p.mu.Lock()
	defer d.p.mu.Unlock()
	for i := range d.p.detectors {
		if d.p.detectors[i].Desc.ID == detectorID {
			return d.p.detectors[i].Desc, true
		}
	}
	return DetectorDescriptor{}, false
}

// Detect sends one call through pr.call and validates the answer.
func (d detectorProvider) Detect(ctx context.Context, detectorID string, config json.RawMessage, reqs []DetectorDetectInput) (DetectorDetectOutcome, error) {
	p := d.p
	// The process AND the describe it answered are read under one lock:
	// a respawn between the two could otherwise send one process's
	// generation to another's (the echo check would reject it, but the
	// call would be spent).
	p.mu.Lock()
	pr := p.proc
	st, stopping, cause := p.state, p.stopping, p.stopCause
	var desc DetectorDescriptor
	for i := range p.detectors {
		if p.detectors[i].Desc.ID == detectorID {
			desc = p.detectors[i].Desc
			break
		}
	}
	p.mu.Unlock()
	if pr == nil {
		if st == StateDisabled {
			return DetectorDetectOutcome{}, fmt.Errorf("plugin %s: %w: %s", p.manifest.ID, ErrCircuitOpen, p.errDetail())
		}
		// No live process: loaded, restarting, starting before the attach
		// (the gap a respawn holds between a death and its next process),
		// or stopped with a handle still held. Nothing can be written, so
		// nothing may be counted against the plugin.
		return DetectorDetectOutcome{}, p.detectorNotSent("the plugin is " + string(st))
	}
	if stopping {
		// A deliberate stop has begun (design 2.1): no call is written to
		// the process being ended, whatever the state still says.
		return DetectorDetectOutcome{}, p.detectorNotSent("the plugin is stopping (the host is ending it: " + causeText(cause) + ")")
	}
	// ONLY a Running process is called (the review of record, W-4). The
	// process is attached before the handshake and the describe is stored
	// before the credential step, so a handle obtained earlier and held
	// by the bridge could otherwise reach a process that is still
	// Starting and has not received its credential.
	if st != StateRunning {
		return DetectorDetectOutcome{}, p.detectorNotSent("the plugin is " + string(st))
	}
	if desc.ID == "" {
		return DetectorDetectOutcome{}, fmt.Errorf("plugin %s: %w: detector %q", p.manifest.ID, ErrDetectorUnavailable, detectorID)
	}
	params, err := buildDetectParams(detectorID, desc, config, reqs)
	if err != nil {
		return DetectorDetectOutcome{}, err
	}
	raw, err := p.callProc(ctx, pr, MethodDetectorDetect, params)
	if err != nil {
		if errors.Is(err, ErrNotSent) {
			// The process was replaced — it died — between the gate above and
			// the write, or the write could not land: the call never reached
			// the plugin, so it reads like every refusal before the wire.
			return DetectorDetectOutcome{}, fmt.Errorf("%w: %w", ErrDetectorUnavailable, err)
		}
		return DetectorDetectOutcome{}, err
	}
	out, err := parseDetectAnswer(p.manifest.ID, detectorID, raw, len(params.Requests), desc.Generation, p.typeOwnership(detectorID, desc))
	if err != nil {
		var pe *ProtocolError
		if errors.As(err, &pe) {
			p.logGarbage(pe.Detail)
		}
	} else if out.Dropped > 0 {
		p.logGarbage(fmt.Sprintf("detector.detect (%s): dropped %d of %d answered facts as content garbage", detectorID, out.Dropped, out.Answered))
	}
	return out, err
}

// detectorNotSent refuses a detector call before any byte reaches a
// process — the plugin is not Running, there is no live process while it
// respawns, or a deliberate stop has begun: ErrDetectorUnavailable, the
// triage bridge's no-outcome arm (nothing is recorded, no breaker counts
// it), wrapping the package's ErrNotSent so either name classifies it.
// Never ErrPluginDead, which the bridge records as a crash: that is
// reserved for an unplanned death after the write.
func (p *pluginState) detectorNotSent(reason string) error {
	return fmt.Errorf("plugin %s: %w: %w: %s", p.manifest.ID, ErrDetectorUnavailable, ErrNotSent, reason)
}

// causeText renders a stop cause for a refusal.
func causeText(cause error) string {
	if cause == nil {
		return "no cause recorded"
	}
	return cause.Error()
}

// typeOwnership answers the predicate a fact's type must satisfy (G7):
// a type the detector itself described, that this plugin owns among the
// loaded manifests and whose derived key this detector owns. A conflict
// loser can never write the owner's identity, and a builtin or js: name
// is nobody's plugin type.
func (p *pluginState) typeOwnership(detectorID string, desc DetectorDescriptor) func(string) bool {
	p.host.mu.Lock()
	owners := p.host.detOwners
	producer := p.manifest.ID + "/" + detectorID
	keyOwner := p.host.detKeys[DetectorConfigKey(p.manifest.ID, detectorID)] == producer
	p.host.mu.Unlock()
	return func(typ string) bool {
		if !keyOwner || owners[typ] != p.manifest.ID {
			return false
		}
		for _, t := range desc.Types {
			if t.Name == typ {
				return true
			}
		}
		return false
	}
}

// buildDetectParams is the wire boundary's own law (design 2.3): the
// request carries the detector, the described generation, the config
// ({} when absent) and, per request, `i` plus ONLY the declared needs.
// The text caps are re-applied on a rune boundary (16 KiB for message
// and trace, 512 B for the stable key), and a call over 500 requests or
// 8 MiB of JSON is refused without a wire call — the caller splits.
func buildDetectParams(detectorID string, desc DetectorDescriptor, config json.RawMessage, reqs []DetectorDetectInput) (DetectorDetectParams, error) {
	if len(reqs) > DetectorMaxRequestsPerCall {
		return DetectorDetectParams{}, fmt.Errorf("plugin detector %q: %d requests exceed the %d-request call cap (split the group into several calls)",
			detectorID, len(reqs), DetectorMaxRequestsPerCall)
	}
	if len(config) == 0 || string(config) == "null" {
		config = json.RawMessage(`{}`)
	}
	need := map[string]bool{}
	for _, n := range desc.Needs {
		need[n] = true
	}
	params := DetectorDetectParams{Detector: detectorID, Generation: desc.Generation, Config: config,
		Requests: make([]DetectorDetectRequest, 0, len(reqs))}
	for i, r := range reqs {
		q := DetectorDetectRequest{I: i}
		if need[DetectorNeedStatus] {
			q.Status = r.Status
		}
		if need[DetectorNeedMessage] {
			q.Message = TruncateUTF8(r.Message, DetectorTextCap)
		}
		if need[DetectorNeedTrace] {
			q.Trace = TruncateUTF8(r.Trace, DetectorTextCap)
		}
		if need[DetectorNeedStableKey] {
			q.StableKey = TruncateUTF8(r.StableKey, DetectorStableKeyCap)
		}
		params.Requests = append(params.Requests, q)
	}
	encoded, err := json.Marshal(params)
	if err != nil {
		return DetectorDetectParams{}, fmt.Errorf("plugin detector %q: encoding detector.detect: %w", detectorID, err)
	}
	if len(encoded) > DetectorMaxRequestBytes {
		return DetectorDetectParams{}, fmt.Errorf("plugin detector %q: the request is %d bytes, over the %d MiB call cap (split the group into several calls)",
			detectorID, len(encoded), DetectorMaxRequestBytes>>20)
	}
	return params, nil
}

// TruncateUTF8 cuts s to at most max BYTES on a UTF-8 rune boundary —
// design 2.3's cap law (the JS lane's input caps: one input law for
// both async producers). Idempotent on an already-truncated value.
func TruncateUTF8(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

// wireDetectFact is one answered fact's decode shape: `key` is decoded
// RAW so invalid UTF-8 can be judged on the bytes before decoding, and
// so a missing or wrongly-typed key can be told from a lawful one.
type wireDetectFact struct {
	Type string          `json:"type"`
	Key  json.RawMessage `json:"key"`
}

// parseDetectAnswer validates one detector.detect result against design
// 2.3 and 5.3. n is the batch size, generation the one the request
// carried, owns the predicate a fact's type must satisfy.
//
// The answer is read STRICTLY (the review of record's note ii):
// encoding/json keeps the LAST of duplicate keys and matches field names
// case-insensitively ("Results" would answer for "results"), two
// accidents an answer must not be read by. So every object's keys must
// be unique, and each field is read by its exact name. Unknown fields
// stay tolerated, as the wire always has.
//
//	STRUCTURAL (the batch is rejected, a *ProtocolError, no facts): a
//	    response over the 4 MiB cap (G5); a frame that is not the
//	    documented shape: a missing or non-array results, a missing or
//	    non-array facts (G2), a key written twice, a field named by a
//	    case variant; an i missing, null, non-integer, negative, out of
//	    range or answered twice (G3); an echoed generation that differs
//	    (G4).
//	CONTENT (the fact or the result is dropped, logged rate-limited): a
//	    key that fails the Key law on the RAW bytes (G6); a type the
//	    plugin does not own (G7); more than 4 facts or one type twice,
//	    the result contributes nothing (G9).
//	ESCALATION (an error that still carries the counts): at least one
//	    fact answered and none valid (G10).
func parseDetectAnswer(pluginID, detector string, raw json.RawMessage, n int, generation string, owns func(string) bool) (DetectorDetectOutcome, error) {
	reject := func(format string, a ...any) error {
		return &ProtocolError{PluginID: pluginID, Detail: fmt.Sprintf(
			"detector.detect (%s): structural garbage: %s; the batch is rejected", detector, fmt.Sprintf(format, a...))}
	}
	if len(raw) > DetectorMaxResponseBytes {
		return DetectorDetectOutcome{}, reject("the response is %d bytes, over the %d MiB detect cap", len(raw), DetectorMaxResponseBytes>>20)
	}
	if key, dup := duplicateJSONKey(raw); dup {
		return DetectorDetectOutcome{}, reject("a JSON object carries the key %s twice", echo(key))
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return DetectorDetectOutcome{}, reject("not the documented shape: %v", err)
	}
	genRaw, ok := top["generation"]
	if !ok {
		return DetectorDetectOutcome{}, reject("the echoed generation is missing, not the request's %s", echo(generation))
	}
	var echoed string
	if err := json.Unmarshal(genRaw, &echoed); err != nil {
		return DetectorDetectOutcome{}, reject("the echoed generation is not a string, not the request's %s", echo(generation))
	}
	if echoed != generation {
		return DetectorDetectOutcome{}, reject("the echoed generation %s is not the request's %s (the process serving the call is not the formula the host believes)", echo(echoed), echo(generation))
	}
	resultsRaw, ok := top["results"]
	if !ok || len(resultsRaw) == 0 || resultsRaw[0] != '[' {
		return DetectorDetectOutcome{}, reject(`"results" is missing or not an array`)
	}
	var entries []json.RawMessage
	if err := json.Unmarshal(resultsRaw, &entries); err != nil {
		return DetectorDetectOutcome{}, reject(`"results" does not decode: %v`, err)
	}
	out := DetectorDetectOutcome{Generation: generation}
	seen := map[int]bool{}
	for k, e := range entries {
		if len(e) == 0 || e[0] != '{' {
			return DetectorDetectOutcome{}, reject("results[%d] is not a JSON object", k)
		}
		var entry map[string]json.RawMessage
		if err := json.Unmarshal(e, &entry); err != nil {
			return DetectorDetectOutcome{}, reject("results[%d] does not decode: %v", k, err)
		}
		iRaw, ok := entry["i"]
		if !ok {
			return DetectorDetectOutcome{}, reject(`results[%d]: "i" is missing`, k)
		}
		i, ok := decodeDetectIndex(iRaw)
		if !ok {
			return DetectorDetectOutcome{}, reject(`results[%d]: "i" is not an integer (%s)`, k, echo(string(iRaw)))
		}
		if i < 0 || i >= n {
			return DetectorDetectOutcome{}, reject(`results[%d]: "i" = %d is outside the batch (0..%d)`, k, i, n-1)
		}
		if seen[i] {
			return DetectorDetectOutcome{}, reject(`results[%d]: "i" = %d is answered twice`, k, i)
		}
		seen[i] = true
		factsRaw, ok := entry["facts"]
		if !ok || len(factsRaw) == 0 || factsRaw[0] != '[' {
			return DetectorDetectOutcome{}, reject(`results[%d]: "facts" is missing or not an array`, k)
		}
		var factRaws []json.RawMessage
		if err := json.Unmarshal(factsRaw, &factRaws); err != nil {
			return DetectorDetectOutcome{}, reject(`results[%d]: "facts" does not decode: %v`, k, err)
		}
		facts := make([]wireDetectFact, 0, len(factRaws))
		for j, fr := range factRaws {
			if len(fr) == 0 || fr[0] != '{' {
				return DetectorDetectOutcome{}, reject("results[%d].facts[%d] is not a JSON object", k, j)
			}
			var fm map[string]json.RawMessage
			if err := json.Unmarshal(fr, &fm); err != nil {
				return DetectorDetectOutcome{}, reject("results[%d].facts[%d] does not decode: %v", k, j, err)
			}
			var f wireDetectFact
			if tr, ok := fm["type"]; ok {
				_ = json.Unmarshal(tr, &f.Type) // not a string: not an owned type, dropped below
			}
			f.Key = fm["key"]
			facts = append(facts, f)
		}
		out.Answered += len(facts)
		// G9: more than four facts, or one type twice, costs the RESULT
		// its whole contribution, its lawful fact included.
		if len(facts) > DetectorMaxFactsPerResult || repeatedType(facts) {
			out.Dropped += len(facts)
			continue
		}
		var keep []DetectorFact
		for _, f := range facts {
			key, ok := decodeDetectKey(f.Key)
			if !ok || !owns(f.Type) {
				out.Dropped++
				continue
			}
			keep = append(keep, DetectorFact{Type: f.Type, Key: key})
		}
		if len(keep) > 0 {
			out.Results = append(out.Results, DetectorDetectAnswer{I: i, Facts: keep})
		}
	}
	if out.Answered > 0 && len(out.Results) == 0 {
		return out, &ProtocolError{PluginID: pluginID, Detail: fmt.Sprintf(
			"detector.detect (%s): every answered fact was invalid (%d answered, none valid); the producer is broken, not declining", detector, out.Answered)}
	}
	return out, nil
}

// duplicateJSONKey reports a key that one JSON object of raw carries
// twice (encoding/json would silently keep the last value). A malformed
// document answers false: the typed decode reports it.
func duplicateJSONKey(raw json.RawMessage) (string, bool) {
	type frame struct {
		object bool
		count  int // tokens consumed at this level; in an object the even ones are keys
		seen   map[string]bool
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	var stack []*frame
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", false
		}
		switch t := tok.(type) {
		case json.Delim:
			switch t {
			case '{':
				stack = append(stack, &frame{object: true, seen: map[string]bool{}})
				continue
			case '[':
				stack = append(stack, &frame{})
				continue
			}
			stack = stack[:len(stack)-1] // '}' or ']': a value of the parent
		case string:
			if len(stack) > 0 {
				top := stack[len(stack)-1]
				if top.object && top.count%2 == 0 {
					if top.seen[t] {
						return t, true
					}
					top.seen[t] = true
				}
			}
		}
		if len(stack) > 0 {
			stack[len(stack)-1].count++
		}
	}
}

// decodeDetectIndex reads one result index: a JSON integer (null, a
// fraction, a string or a missing value are not one).
func decodeDetectIndex(raw json.RawMessage) (int, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, false
	}
	var i int
	if err := json.Unmarshal(raw, &i); err != nil {
		return 0, false
	}
	return i, true
}

// decodeDetectKey applies the one Key law on the RAW wire bytes (design
// 2.3): invalid UTF-8 is judged before decoding, because encoding/json
// would coerce the bad byte to U+FFFD and the violation could never be
// seen; an escape that DECODES to U+FFFD (\ufffd, or a lone surrogate)
// is valid UTF-8 and is accepted. The law itself is ValidProducerKey's
// (triage's host_hash.go, mirrored here because this package is a leaf
// and triage imports it): non-empty, at most 512 bytes, valid UTF-8. A
// NUL inside a Key is text like any other — a Key is hashed, never
// stored.
func decodeDetectKey(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 || raw[0] != '"' || !utf8.Valid(raw) {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false
	}
	if s == "" || len(s) > DetectorStableKeyCap {
		return "", false
	}
	return s, true
}

// repeatedType reports whether one result carries a type more than once
// (at most one fact per type per result).
func repeatedType(facts []wireDetectFact) bool {
	seen := map[string]bool{}
	for _, f := range facts {
		if seen[f.Type] {
			return true
		}
		seen[f.Type] = true
	}
	return false
}
