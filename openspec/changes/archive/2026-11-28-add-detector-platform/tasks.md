# Tasks (the umbrella; the slices carry their own specs)

- [x] B. RESOLVED (2026-11-24, the second opus review folded into
      proposal.md's THE JS RUNTIME: CURRENT DESIGN): the kill
      switch is DEFINED (one operator boot key, engine-failure
      rationale — the wrong-regex fear is bounded by org-tier
      authorship); goja is HARDENED (the re-exec'd testorama-srv
      sandbox-worker child under rlimits — a real SIGKILL; the
      fallback needs no spike acceptance, only the wazero-vs-goja
      choice does); the org tier is LOCKED into the data model
      (detectors keyed org_id — the cross-tenant catch is schema,
      not convention). Nothing blocks S5 on owner input.
- [x] S0. Finish add-fingerprint-types: the park rule + acceptance
      (a)-(e) + the Keys-only wire — IN FLIGHT (steered)
      DELIVERED and archived: `2026-11-21-add-fingerprint-types` (with `fix-fingerprint-toolchain-tails`).
- [x] S1. add-detector-interface — gate: the equivalence oracle on
      the named corpus
      DELIVERED and archived: `2026-11-21-add-detector-interface`.
- [x] S2. add-detection-policy — gate: the every-plane round-trip
      + the seed bound
      DELIVERED and archived: `2026-11-22-add-detection-policy`; its editor, the policy picker, `2026-11-27-add-policy-picker`.
- [x] S3. add-assertion-strict-detector (∥ S4a) — gate: the subset
      oracle + the existing-types byte-identical check
      DELIVERED and archived: `2026-11-25-add-assertion-strict`.
- [x] S4a. add-async-detector-substrate (the shared async
      substrate: the park window, the missing-facts sweep, the
      fp_gen + detector_id migration, the breaker, the detector
      cap, host-side key hashing) — gate: the substrate oracles
      (transient vs deterministic park, the sweep, the re-key,
      breaker→fallback, the cap, Keys-only host hashing)
      DELIVERED and archived: `2026-11-25-add-async-detector-substrate`.
- [x] S5. add-js-detectors — gate: the canonical section's full
      checklist + the per-engine adversarial list; opus spec
      review + opus code review (security-critical); the spike
      gate first
      DELIVERED and archived: `2026-11-26-add-js-detector-runtime`; the oracle tests a landing had missed, `2026-11-26-fix-sandbox-soak-pins`.
- [x] S4b. add-detector-plugin-protocol (the plugin wire + the
      customs kind) (ARCHIVED 2026-11-28 as
      `2026-11-28-add-detector-plugin-protocol`, `2932dfab`; R9b,
      plugin-supplied pattern rules, deferred BLOCKED on the owner by
      its wording, in that archive) — gate: adversarial hung/flapping/garbage +
      the customs kind composing; LAST by priority (the customs
      zone is free since add-custom-patterns archived 2026-11-24)

THE ORDER (recorded): S3 ∥ S4a → S5 → S4b.
