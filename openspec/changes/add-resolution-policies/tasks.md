# Resolution policies: tasks

## 1. Policy model + storage

- [x] 1.1 Migration 00031: `defects.verify_override` + `defects.verify_exempt`;
      `triage_suggestions` rebuild (kind gains `verify`, `case_id`/`result_id`
      nullable, `anchor_at`, unique open-verify index) with clean rollback
- [x] 1.2 `internal/triage/policy.go`: partial policy parse (strict unknown-key
      refusal, bounds), field-wise resolution override > project > global >
      default with per-field provenance; global/project/defect accessors
- [x] 1.3 Query plane: `resolution_policy` KV shape validation (mirrors the
      triage bounds; the project write rides the existing settings route)
- [x] 1.4 triage.yaml mapping: `Settings.VerifyWindowExplicit` +
      `SeedGlobalResolutionFromConfig` (configured window → global quietWindow,
      once; admin row wins)

## 2. Semantics (the sweep)

- [x] 2.1 `SweepVerified` policy dispatch: manual skips; quietWindow keeps the
      legacy paths (window from the policy, falling back to the configured
      VerifyWindow); occurrence counts trailing consecutive evidence
- [x] 2.2 Linked streak: latest-attempt-per-case verdicts, partial exercise
      neutral, red stops, flaky neutral (plugin parity)
- [x] 2.3 Scope streak: scope-matching runs with no attached occurrence of the
      defect; no scopes = no evidence on this path
- [x] 2.4 withinDays bound: stays fixed-unverified + ONE `kind='verify'` queue
      row anchored at fixed_at (confirm = manual verify, dismiss = keep
      waiting; never re-mints on the same anchor); exempt + manual surface too
- [x] 2.5 Human-reopen law: `verify_exempt` pinned on human fixed|verified →
      known; cleared on verified/invalid; the system reopen never pins; the
      verify note carries the policy snapshot (mode, N, source)

## 3. Surfaces

- [x] 3.1 Routes: `GET {p}/defects/resolution-policy` (effective +
      provenance), `PUT|DELETE {p}/defects/{id}/resolution-policy`,
      `GET|PUT /api/v1/admin/triage/resolution-policy`; auth table entries;
      defect detail carries `resolutionPolicy`
- [x] 3.2 OpenAPI registration + regenerated `api/openapi-v1.json`
- [x] 3.3 Settings plane: Defects topic (global + project editors, space
      honest empty state), provenance chain via InheritableSetting
- [x] 3.4 Defect view: effective-policy badge, per-defect override editor,
      exemption note; queue renders verify rows (Verify action, decision copy)

## 4. Docs

- [x] 4.1 `docs/how-to/resolution-policies.md` + zensical nav + index entry
- [x] 4.2 Defect-automation deprecation note (core owns N-greens; plugin
      keeps issue-closed sync) + triage.yaml mapping note in
      triage-signatures.md
- [x] 4.3 Spec 12 delta (the fixed → verified normative text)
- [x] 4.4 Change docs: design.md, specs delta, tasks.md (this file)

## 5. Verification

- [x] 5.1 `internal/triage/policy_test.go`: model, resolution chain,
      corrupt-row fallback, triage.yaml mapping, occurrence streaks (green /
      red-reset / flaky / partial), scope streak, bound surfacing + confirm,
      manual, exemption, quietWindow compatibility
- [x] 5.2 `internal/server/it_resolution_policies_test.go`: effective default,
      global editor + per-field provenance, per-defect override round-trip,
      bound surfacing e2e through the sweep + queue confirm, human reopen in
      the detail view, settings-plane export ride
- [x] 5.3 Existing triage ITs pinned to explicit policies (occurrence N=1 for
      lifecycle flows; quietWindow for the window rules)
- [x] 5.4 Web: `resolutionPolicyForm.spec.ts` (inherit/manual selector,
      partial KV write, inherit reset, global root editor) + build + type-check
      + eslint + token lint
