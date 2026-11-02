## 1. Adapters & notifier

(Dependency: add-triage-defects owns the core defect/triage workflows this builds on.)

- [ ] 1.1 Tracker-adapter contract in SDK; registration; token storage (secret-typed)
- [ ] 1.2 plugins/tracker-gitlab + tracker-github: CRUD/search, webhook receiver, state map,
      poll-open schedules; recorded-fixture contract tests
- [ ] 1.3 plugins/notifier: testrun.finished / regression events → Slack/Teams templates

## 2. Tests & commit

- [ ] 3.1 Integration: failure→defect→tracker round-trip against a fake tracker service
      (create w/ marker, close, state sync, unmute, verified); scope-suggestion flow
- [ ] 3.2 Dual review, fix, commit
