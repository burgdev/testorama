# Tasks

- [x] 1. PAT ceiling: role-sourced wildcards cover PROJECT routes
       only; admin-plane needs explicit grants (adversarial tests:
       project-admin self-mint attempts for each admin-plane scope
       all refused; legit admin mint unaffected)
- [x] 2. Notify: project authorization at subscription create +
       delivery-time visibility gate covers machine audiences and
       run-less events (adversarial: foreign-project subscription
       create refused; foreign event NOT delivered to attacker
       channel; legit same-project delivery unaffected)
- [x] 3. Prefill: testrun query bound to project + hidden=0;
       properties via project-joined load (adversarial: foreign run
       id yields the minimal shape, never foreign metadata)
- [x] 4. Tracker preview: GrantsIn(defect.ProjectID, defects:read)
       for non-AllProjects principals; 404 shape (adversarial:
       config:read-only key reads own project OK, foreign 404)
- [x] 5. Run-3 re-checks (4 families): verify against current
       source; fix-or-record-moot per finding
       - ipratelimiter: STILL PRESENT → fixed (cardinality cap +
         amortized sweep + overflow bucket; per-ACCOUNT login
         limiter so IP rotation cannot reset the brute-force budget)
       - async export standing-boundary: STILL PRESENT → fixed
         (principal re-attached to the detached job context)
       - SSE replay hidden-run frames: STILL PRESENT → fixed (Replay
         SQL gains the live tail's NOT EXISTS hidden filter)
       - triage write-plane standing-boundary: STILL PRESENT → fixed
         (defectTxVis gates Transition/links/scopes/pattern
         overrides; CreateMute gains the caseTie boundary)
- [ ] 6. Review (sonnet-5-5), fix round, commit, archive; re-audit
       via audit-runner
