# SG-2 tasks (dispatched lane: the safeHref migration)

Carried requirements from the dispatch brief, each with its delivered
state — nothing silently dropped:

- [x] Migrate EVERY raw `:href` binding in the two SG-1 carved-out
      files onto the safeHref helper (isHttpUrl-only guards are NOT
      sufficient — the rule demands safeHref)
      → delivered: TestRunReportView.vue sites report.url ×2
      (rp-linkcard-open, rp-extchip), resultLinks l.url, attachments
      a.url (previously UNGUARDED); ComposedResultDetail.vue Links
      l.url. Both local isHttpUrl functions deleted.
- [x] DELETE the TRANSITIONAL block from web/eslint.config.js —
      tor/safe-url-binding errors on ALL files, zero exceptions
      → delivered: block removed; rule message rewritten (no
      TRANSITIONAL table to point at).
- [x] Extend web/tests/eslint-safe-url-binding.spec.ts: the carve-out
      is gone — a raw binding in those files now FIRES; the config is
      pinned to have no per-file downgrade
      → delivered: config source-scan (no entry below error) +
      end-to-end lintText at both carved-out paths (severity 2) +
      safeHref-wrapped control.
- [x] Rule's own test coverage still passes + full vitest suite +
      vue-tsc build
      → delivered: 24/24 rule spec, 75 files / 893+ tests green,
      `pnpm run build` clean, `pnpm exec eslint src` exit 0 (zero
      findings).

Supporting work the migration required (dispatch assumed it existed;
it did not — the eslint comment's pointer was forward-looking):

- [x] web/src/lib/safeUrl.ts: the safeHref helper (task 8.1's safeHref
      half; the SG-1 wave shipped no helper and no call sites — SG-2
      is its first consumer) with unit tests
      web/tests/safeUrl.spec.ts: schemes, `//`, `/\`, encoded
      variants, browser-parity normalization, the spec allowlist
      (http(s), mailto:, blob:, same-origin root-relative paths).

Deferred to their owning lanes (spec'd in the parent change, not
dropped):

- [ ] 8.1 (second half) `safeNext` — lands with 8.3 (App.vue `next` /
      SSO callback), the lane that owns web/src/App.vue.
- [ ] 2.4 Semgrep companion rule for href/src bypasses (parent
      add-security-gates ledger).
