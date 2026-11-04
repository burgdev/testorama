# Tasks — add-defect-automation

## 1. The plugin

- [x] 1.1 plugins/examples/defect-automation: manifest (events
      capability, subscriptions over the five routable types), stdio
      JSON-RPC main loop (the email-channel pattern), config.deliver
      credential handling
- [x] 1.2 Settings: strict parse of the named credential (api_url,
      api_key, N, flaky flag, issue-closed flag + closed set, enabled,
      state_path, `project.<pid>.*` overrides) with loud refusals and
      degraded health
- [x] 1.3 State: atomic one-file store (streaks + evidence run ids +
      exemptions + bounded event-id ring); corrupt/lost file = fresh,
      never fatal
- [x] 1.4 API client: run results (keyset paging), open defects
      (offset paging), defect detail (links ∪ occurrences), tracker
      issues, transition — transport vs terminal classification
- [x] 1.5 Rule engine: N-consecutive with reset-on-fail, partial
      coverage non-evidence, flaky-ambiguous default, creation-time
      gate, new→known→fixed hops, human-reopen exemption lifecycle,
      issue-closed rule over defect.updated tracker notes, project
      scoping, idempotent replays

## 2. Tests

- [x] 2.1 Unit (engine): resolve at exactly N, reset on fail/broken/
      unknown, flaky default + opt-in, partial/skipped non-evidence,
      pre-creation runs, new-defect hops, human vs system vs tracker
      re-open exemption + lifetime end, cross-project scoping (call
      audit), duplicate + crash-window idempotency, issue-closed
      (evidence note, closed-set config, exemption, closed no-op),
      terminal-vs-transport acks
- [x] 2.2 Unit (config/state): defaults, per-project overrides,
      strictness table, anyRuleOn health honesty, seen ring + evidence
      cap, file round-trip + corrupt-file fresh start
- [x] 2.3 E2E (internal/server/it_defectauto_test.go): plugin built +
      wired mid-test via config reload, dedicated key credential,
      wildcard subscription; consecutive-greens resolve with evidence
      note + key-actor audit row; fail-reset + human-reopen exemption;
      cross-project adversarial (foreign greens never accumulate, own
      project still resolves); issue-closed resolve over the webhook's
      defect.updated artifact

## 3. Docs + spec

- [x] 3.1 docs/how-to/defect-automation.md + zensical nav entry
- [x] 3.2 Plugin README (rules, credential, subscription, delivery
      semantics, build)
- [x] 3.3 openspec delta: specs/defect-automation/spec.md (5
      requirements, scenarios per law) + design.md decisions

## Declared follow-ups (NOT this change)

- Add `gate.outcome` to the manifest's subscriptions once
  add-quality-gates lands the event type (their lane owns
  manifest.go's closed set this cycle).
