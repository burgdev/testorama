# Add security gates SG-2: the safeHref migration (TRANSITIONAL debt closure)

## Why

SG-1 shipped the local eslint rule `tor/safe-url-binding` (task 8.2's
"rule that flags bypasses") with a TRANSITIONAL block in
`web/eslint.config.js` downgrading the rule to `warn` for exactly two
files that still bound ingested URLs directly:

- `web/src/views/TestRunReportView.vue` — `report.url` (link-mode card
  + embedded chip), `l.url` (result links), `a.url` (attachment rows,
  unguarded)
- `web/src/components/report/ComposedResultDetail.vue` — `l.url`
  (Links section), guarded only by a local `isHttpUrl` check

The block's own comment: "SG-2 migrates every call site onto safeHref
and DELETES this block; the rule then errors here like everywhere
else." This change is that migration — the web-hardening spec's "Safe
URLs in links" requirement (every href/src built from data goes
through ONE shared helper) becomes enforceable with zero exceptions.

## What Changes

- **`web/src/lib/safeUrl.ts` (new)** — the shared helper (the safeHref
  half of task 8.1). Allowlist per the web-hardening spec:
  `http(s)://`, `mailto:`, `blob:` (origin-scoped by the browser), and
  same-origin root-relative paths (single `/`, never `//` or `/\`,
  no `\` anywhere — browsers fold backslashes to slashes). Normalizes
  the way the browser does (strips tab/CR/LF anywhere, trims ends)
  BEFORE judging, so `jav\tascript:` cannot hide its scheme. Everything
  else (`javascript:`, `data:`, `vbscript:`, `//`, `/\`,
  `java%73cript:` encoded variants, opaque strings) returns undefined →
  the call site renders text. Unit tests:
  `web/tests/safeUrl.spec.ts` (schemes, `//`, `/\`, encoded variants —
  task 8.1's required coverage).
- **Migration of every raw `:href` in the two carved-out files onto
  `safeHref`** (5 sites): report.url ×2 (link-mode card, embedded
  chip), resultLinks `l.url`, attachments `a.url` (now guarded — the
  only previously-UNGUARDED sink; the attachment viewer URLs the
  server fabricates (`/testruns/{run}/report/awesome/data/...`) pass
  the same-origin path class), ComposedResultDetail Links `l.url`.
  Both local `isHttpUrl` functions deleted — `safeHref` is the single
  decision point; hostile URLs still render as the inert span/text
  (behavior pinned by the existing testRunReport/composedResultDetail
  specs).
- **TRANSITIONAL block DELETED from `web/eslint.config.js`** —
  `tor/safe-url-binding` now errors on ALL files with zero
  exceptions. The rule's remediation message no longer points at the
  (removed) TRANSITIONAL table; it documents safeHref's allowlist.
- **`web/tests/eslint-safe-url-binding.spec.ts` extended** — pins the
  closure: (a) source-scan over the exported flat config — no entry
  downgrades the rule below error; (b) end-to-end through the real
  flat config (ESLint.lintText at the two previously carved-out file
  paths): a raw `:href="l.url"` FIRES with severity 2 (error), and
  the safeHref wrap stays clean.

## Impact

- Files: the two views, `web/eslint.config.js`, the two spec files,
  the new `web/src/lib/safeUrl.ts`. No server code, no API changes.
- Spec deltas: none beyond add-security-gates' own web-hardening
  "Safe URLs in links" requirement — this change IMPLEMENTS it (SG-2
  was its planned delivery vehicle); no behavior spec changes (the
  inert-text UX for non-http links is unchanged and test-pinned).
- Explicit user/dispatch requirements carried in: migrate EVERY raw
  :href binding in the two files; DELETE the block; rule errors
  everywhere with zero per-file downgrades, pinned by the spec; full
  vitest suite + build + `eslint src` with zero findings.

## Deferred (out of this lane's zone, NOT dropped)

- Task 8.1's second half — `safeNext` — lands with task 8.3 (App.vue
  login `next` / SSO callback redirect), which owns
  `web/src/App.vue`. `safeUrl.ts` is its natural home when that lane
  runs.
- Semgrep companion rule (task 2.4) and the rest of the SG ledger stay
  in the parent `add-security-gates` change.
