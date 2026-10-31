## Context

Specs: 12 (ownership split, marker primitive, language-agnostic fingerprint normalization
with exclusion regexes, verified semantics incl. scope-only defects), 07 (adapter =
plugin specialization), 01 (defect events).

## Goals / Non-Goals

**Goals:** triage queue + defect lifecycle end-to-end against a fake tracker in tests;
GitLab + GitHub adapters working for real instances (manual verify scripts); prefill
links with markers; notifier basics.
**Non-Goals:** Jira/YouTrack adapters, bi-directional commenting (policy-gated later),
dedup automation across trackers.

## Decisions

- Fingerprint normalization per spec 12 (message-first + N normalized trace lines,
  exclusion regexes, own fixture suite); conservative defaults.
- Adapters ship as separate small Go binaries in plugins/ (bundled, still separate
  artifacts per architecture §8.9).

## Risks / Trade-offs

- Tracker API drift: adapters pinned + contract-tested against recorded fixtures.
