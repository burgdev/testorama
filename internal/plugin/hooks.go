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
	"context"
	"encoding/json"
	"fmt"
	"time"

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
