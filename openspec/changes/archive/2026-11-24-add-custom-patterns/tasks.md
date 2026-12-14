# Tasks

- [x] 1. The custom_patterns table + the link_kind migration (partial unique index; match|manual|custom)
- [x] 2. Tier-0 matching (customs before the ladder; priority+created_at; the target-state rules; the preview guard + breadth confirm)
- [x] 3. Pattern-born defects (the one-tx creation; the signature columns; the empty-fingerprint proof)
- [x] 4. The 2×2 (ref × auto_merge; replace/supplement with-ref-only; dedup 409)
- [x] 5. The synchronous narrowing + the claim release (occurrences + aliases re-resolve)
- [x] 6. The manual secondary (the verbs; re-triage preservation; primary reads: tree, recounts, evidence)
- [x] 7. The override migration (the 00055-split-dialect copy + the column retirement + the reader migration + the endpoint delegation)
- [x] 8. The optional backfill job (chunked, resumable, below consumer priority; status/cancel; match_count/last_matched_at/preview observability)
- [x] 9. The UI (the Signature-tab editor on customs; the registry lane list; the second-defect verb in result detail + case view) — LANDED (this lane): the Signature-tab editor rides the tier-0 surface (PatternEditor + CustomRuleControls), the registry lane carries the Custom patterns section, and the second-defect verb sits in the result detail's Defects tab (ResultDefectLinks). THE CASE-VIEW PLACEMENT IS BLOCKED, the owner's wording carried verbatim ("the second-defect verb in result detail + case view"): the verb is RESULT-scoped (POST /results/{id}/defects) and the case view has no single result to attach against — wiring it there needs an owner ruling on which result(s) a case-level attach targets (the latest failure? every failure?), never a silent guess. The result-detail half stands; the case-view half returns BLOCKED with that question. ROUND 3 (the UX re-review's fix lane): the prefill race is dead (the editor edits THE RULE — the row's pair prefills, dirty reads against it, the editor names the CPT- id; pinned by the prefill-race spec), the dedup 409 resolves its armed strip, the dedup id renders as one nowrap token, the armed states never double (paragraph + action row hide under the strip), the row toggle obeys the focus law (NOW verb on arm, toggle on Keep), the registry verbs role-gate through the shared canTriageDefects, the "computed" vocabulary is gone, Priority carries a visible label, the result Defects tab wraps at 390 with TorEntityId everywhere and the fit ladder on the evidence title, and the P2s ride along (editor under the edited row, the amber tone only at risk, the minimum-sample + zero-case breadth copy, the cross-run label, the state-word dedupe). Evidence: _work/cp-ui-r3/ (48 shots, 1440+390 × light+dark, localStorage cleared).
- [x] 10. MCP (pattern list/create tools) + OpenAPI + permissions/audit
- [x] 11. Gates: the oracle scenarios (all 9) + the generator-corpus equivalence + the suites + the zone note in add-detector-platform's proposal
- [x] 12. Docs: the how-to page + zensical nav + the spec deltas (hard rule 5: docs ship with the change)
- [x] 13. The opus code review's FIX-FIRST round (15 findings): the
      match-link gate (attachMatchTx — the consumer poison pill), the
      supplement+off 2×2 cell, the supplement clear/narrowing laws, the
      00057 crash-resumable single-block rewrite + the state-order
      priorities, the standalone re-create reuse, the pattern-backfill
      move + the bump-on-write law, the delegated verb's replace force,
      the retarget 400, the dedup-race 409, the match-only read ruling
      across every occurrence surface, the override-data migration ITs,
      and the rulings folded into the proposal/spec deltas (the
      six-in-comments and the fix round's own). Pinned by
      custom_patterns_fix_test.go + upgrade_00057_test.go.
