## 1. Engine + settings

- [x] 1.1 Port template engine (filters, optional markers, Rendered.missing, save-time
      validation) — Go; property tests from PoC tests/test_links.py semantics
- [x] 1.2 Settings vars: locked (file+env) vs editable (settings surface, API CRUD w/
      origin + lock refusal); {env.*} allowlist + secret-refusal
- [x] 1.3 Link templates: links.yaml + CRUD API; test run context ({testrun.*} like filter
      selectors, {props.*}, {var.*}, {env.*}); render into test run detail + report links

## 2. UI + tests + commit

- [ ] 2.1 Settings section (vars CRUD, lock badges); link-template editor w/ completion  <!-- deferred: web UI wave M1 -->
- [x] 2.2 Integration: template render matrix (contexts, filters, missing, locked, env
      refusal); links on seeded demo test runs
- [x] 2.3 Review, fix, commit (review + fix rounds done: 304-vs-links, triage coexistence,  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
      truncate digits, vars tx, snapshot DR sections, restart docs; commit pending)
