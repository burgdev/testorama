## 1. Engine + settings

- [ ] 1.1 Port template engine (filters, optional markers, Rendered.missing, save-time
      validation) — Go; property tests from PoC tests/test_links.py semantics
- [ ] 1.2 Settings vars: locked (file+env) vs editable (settings surface, API CRUD w/
      origin + lock refusal); {env.*} allowlist + secret-refusal
- [ ] 1.3 Link templates: links.yaml + CRUD API; test run context ({testrun.*} like filter
      selectors, {props.*}, {var.*}, {env.*}); render into test run detail + report links

## 2. UI + tests + commit

- [ ] 2.1 Settings section (vars CRUD, lock badges); link-template editor w/ completion
- [ ] 2.2 Integration: template render matrix (contexts, filters, missing, locked, env
      refusal); links on seeded demo test runs
- [ ] 2.3 Review, fix, commit
