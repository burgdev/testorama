## Context

Specs: 12 (fingerprint normalization is language-agnostic with exclusion regexes — the
parameters live in design/config, not SHALL), 01 (defect events), 08 (triage scopes).
Tracker adapters are a separate change; this one is tracker-free.

## Goals / Non-Goals

**Goals:** morning-queue experience without any plugin; matching conservative by default;
mutes visible and expiring; prefill links that carry the marker.
**Non-Goals:** tracker API sync (add-tracker-integrations), auto-create policies beyond
suggest, scope auto-attach (suggest only here).

## Decisions

Fingerprint = status + message-first-line + top-N normalized trace lines (N and exclusion
regexes configurable; over-split beats over-merge). State machine per spec 12 incl.
verified paths. UI-agnostic APIs (the ui-shell change consumes them).
