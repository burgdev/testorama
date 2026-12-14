## 1. Matching & queue

- [x] 1.1 Fingerprint normalization + fixture suite (config: N, exclusion regexes)
- [x] 1.2 Match-on-ingest (attach vs suggest), triage queue APIs (categories, bulk assign)
- [x] 1.3 Defect state machine incl. verified paths; N:M + scope links; audit rows

## 2. Mutes & prefill

- [x] 2.1 Mutes (reason/expiry, defect-driven policy, auto-lift) + case view effects
- [x] 2.2 Prefill-link templates with test/defect scopes + marker injection

## 3. Tests & commit

- [x] 3.1 Integration: failure→defect→mute→fix→unmute→verified end-to-end; suggestion flow
      (no silent auto-actions); prefill links carry markers; queue bulk ops
- [x] 3.2 Dual review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
