# Tasks

- [ ] 1. PAT ceiling: role-sourced wildcards cover PROJECT routes
       only; admin-plane needs explicit grants (adversarial tests:
       project-admin self-mint attempts for each admin-plane scope
       all refused; legit admin mint unaffected)
- [ ] 2. Notify: project authorization at subscription create +
       delivery-time visibility gate covers machine audiences and
       run-less events (adversarial: foreign-project subscription
       create refused; foreign event NOT delivered to attacker
       channel; legit same-project delivery unaffected)
- [ ] 3. Prefill: testrun query bound to project + hidden=0;
       properties via project-joined load (adversarial: foreign run
       id yields the minimal shape, never foreign metadata)
- [ ] 4. Tracker preview: GrantsIn(defect.ProjectID, defects:read)
       for non-AllProjects principals; 404 shape (adversarial:
       config:read-only key reads own project OK, foreign 404)
- [ ] 5. Run-3 re-checks (4 families): verify against current
       source; fix-or-record-moot per finding
- [ ] 6. Review (sonnet-5-5), fix round, commit, archive; re-audit
       via audit-runner
