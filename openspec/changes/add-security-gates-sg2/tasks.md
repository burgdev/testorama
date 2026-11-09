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

Landed in this lane's follow-up sitting (the dispatch that owned
web/src/App.vue + the rules directory; both items below were deferred
TO this shape, so they land here, not in a foreign lane):

- [x] 8.1 (second half) `safeNext` + the App.vue `next` surface it specs
      together with 8.3
      → delivered: `safeNext` in web/src/lib/safeUrl.ts (its natural
      home per this proposal's deferral note): same-origin root-relative
      paths ONLY — single `/`, never `//`, never `\` anywhere, with the
      browser-parity normalize-then-judge order (tab/CR/LF stripped
      before the gate, so `/\t/evil` cannot hide its `//`); everything
      else returns undefined → the caller falls back to the landing
      page (§web-hardening "No open redirects"). safeHref and safeNext
      now share the two security-critical predicates (normalizeUrl,
      sameOriginPath) so the `//`/`\\` tricks cannot drift between
      them. App.vue `onUnauthorized` builds `?next=` through it (the
      surgical App.vue surface; a hostile fullPath carries NO next).
      Unit tests extend web/tests/safeUrl.spec.ts (schemes, `//`, `/\`,
      encoded variants, whitespace-folding — task 8.1's list).
      CONSUMERS OUTSIDE THIS LANE'S ZONE, flagged to their owning lanes
      (the spec's gate is the SHAPE, and these still hand-roll it):
      LoginView.vue `nextPath()` (checks `//` but not `/\`),
      `finish()` (checks ONLY startsWith('/') — `//evil` rides into
      router.replace, where pushState's cross-origin SecurityError
      breaks the flow instead of redirecting), `startSso()`'s
      `window.location.href` handoff, and the compare views'
      `new URL(next, origin)` resolves — web/src/views is not this
      lane's to touch.
- [x] 2.4 Semgrep companion rule for href/src bypasses (parent
      add-security-gates ledger)
      → delivered: `web-no-unsafe-href-src-literal` in .semgrep/web.yml
      — flags STATIC href=/src= attributes with executable-scheme
      literals (javascript:, data:, vbscript:; case-folded, whitespace
      tolerant, xlink:href included), the escape the eslint shape rule
      cannot see: tor/safe-url-binding walks DYNAMIC `:href`/`:src`
      bindings only. Fixtures (5 positive, 6 negative) extend
      .semgrep/web.vue in the house ruleid/ok pattern, picked up by the
      existing `semgrep --test --config .semgrep/web.yml .semgrep/web.vue`
      line in _sec-semgrep; web/src scans clean under the new rule
      (verified: `semgrep scan --error --config .semgrep/web.yml web/src`
      exits 0).
