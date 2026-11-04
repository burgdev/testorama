# Tasks — add-ci-feedback

## 1. The plugin

- [x] 1.1 plugins/examples/ci-feedback: manifest (events capability,
      subscriptions over the full routable set — wildcard-safe),
      stdio JSON-RPC main loop (the defect-automation pattern),
      config.deliver credential handling
- [x] 1.2 Settings: strict parse of the named credential (api_url,
      api_key, github/gitlab tokens + api urls + surface names,
      unstable policy, max_transport_attempts, enabled, state_path,
      `project.<pid>.*` overrides: enabled / github_repo /
      gitlab_project / unstable) with loud refusals and degraded
      health; at least one CI token required
- [x] 1.3 State: atomic one-file store (per-run per-target settles +
      transport attempt counts + bounded event-id ring + bounded FIFO
      run records); corrupt/lost file = fresh, never fatal (the probe
      re-derives posted runs)
- [x] 1.4 API client: run detail read (testruns:read only — the
      structural report-only guarantee) with transport/terminal
      classification
- [x] 1.5 Posters: GitHub Checks API (existence probe by external_id,
      create w/ annotations ≤ 50, API version pinned) + GitLab commit
      status (probe by name, create) — tokens in headers only, 401/
      403/404/422 terminal, 5xx/429/net/rate-limited-403 transport
- [x] 1.6 Engine: the mapping law (verdict → outcome → per-system
      wire vocabularies, unstable policy, pending reserved row),
      gate → annotations (policy-file anchor, failure/warning levels,
      cap disclosures), summary (counters + gate + deep link),
      commit association (conventional props + override pin, full-sha
      validation), per-target orchestration with settles, transport
      holds, and the honest give-up

## 2. Tests

- [x] 2.1 Unit (engine): the mapping matrix (pending/success/failure/
      neutral × github/gitlab), multi-rule violations, truncation
      disclosures (detail cap + 50-annotation cap), check-run/status
      wire shapes, commit-sha conventions table, processEvent guards
      + dedupe + wildcard-type no-ops, per-target flow (probe no-op,
      no-repo/no-sha settles, invalid shapes, terminal refusal,
      transport hold → give-up → no-op replays, mixed targets,
      per-project kill switch + unstable policy)
- [x] 2.2 Unit (config): strictness table (every key + every
      malformed shape), defaults, per-project resolution precedence,
      anyTargetOn health honesty
- [x] 2.3 Unit (poster/state/main): wire shapes over a stub CI
      (paths, header-only tokens, bodies), error classification
      matrix (401/403/404/422 terminal; 429/500/502/503/net/rate-
      limited-403 transport), state round-trip + corrupt-fresh + FIFO
      cap, default state-path root-filesystem guard
- [x] 2.4 E2E (internal/server/it_cifeedback_test.go): plugin built +
      wired mid-test via config reload, testruns:read-only key
      credential, wildcard subscription; a finished run with a
      violated report-only gate posts the PINNED annotation payload
      (external_id, success conclusion, warning annotation anchored
      at the policy file, summary w/ counters + deep link) + the
      GitLab status, idempotent across router re-passes, run verdict
      never mutated; adversarial: a 500-ing sink holds the cursor
      (audited transport failures) then gives up honestly (refused
      audit, zero posts, stable counts, no mutation); a 401-ing sink
      refuses at once (no retry storm)

## 3. Docs + spec

- [x] 3.1 docs/how-to/ci-feedback.md + zensical nav entry
- [x] 3.2 Plugin README (mapping table, credential, commit
      conventions, delivery semantics, build)
- [x] 3.3 openspec delta: specs/ci-feedback/spec.md (6 requirements,
      scenarios per law) + design.md decisions (D1–D7)

## Declared follow-ups (NOT this change)

- First-class `git_sha`/`git_branch`/`git_repo` run columns
  (core-plane migration; the plugin then reads fields instead of
  properties — a config-free upgrade, no semantic change).
- Manual "post now" admin-plane action (core surface; the give-up
  audit row is the operator signal until then).
- `testrun.started`-class event for queued/pending pre-finish posts
  (the pending mapping row is reserved and unit-pinned).
- defect-automation's declared follow-up — adding `gate.outcome` to
  ITS manifest — remains that lane's; this change's own manifest
  already subscribes it.
