# Vendored Allure Awesome viewer

- **Package:** `@allurereport/web-awesome`
- **Pinned version:** `3.16.0`
- **Build flavor:** `dist/multi` (the multi-file webpack build; the `single/`
  one-file build exists in the package but is not vendored — we serve the shell
  HTML ourselves and the multi build keeps assets content-hashed and
  individually cacheable).
- **Vendored:** 2026-10-31, contents of `package/dist/multi/` verbatim
  (`npm pack @allurereport/web-awesome@3.16.0`).

The shell `index.html` is NOT vendored: the Allure 3 CLI writes it at report
generation time with `window.allureReportOptions` injected. Testorama
synthesizes the equivalent shell per launch (`internal/reports/shell.go`),
adding two deliberate deviations from the CLI's template:

1. **No Google Analytics.** The CLI template appends a `googletagmanager.com`
   gtag loader (`G-LNDJ3J7WT0`) plus `google-analytics.com` collect beacons.
   A self-hosted viewer must not phone home, so the injected shell omits every
   analytics tag.
2. **`brand.css`** is injected into the shell head (Testorama brand palette
   slots + the unified IBM Plex Sans / JetBrains Mono type stack, per
   `DESIGN.md`), served from this package's embedded assets.

## License

Apache-2.0 (Qameta Software). See `app-*.js.LICENSE.txt` inside this
directory for the bundler-attributed notices. The vendored copy is covered by
the repository-wide license inventory (see `licenses/`).

## Upgrade checklist

Re-vendoring is a deliberate, tested step — the Awesome UI's data-fetch
contract is pinned per vendored build:

1. `npm pack @allurereport/web-awesome@<new>` and replace the contents of this
   directory with `package/dist/multi/*` (verbatim). Update the version above
   and `VendoredVersion` in `internal/reports/vendor.go`.
2. Re-record the golden fetch contract: serve a real report generated with the
   matching `allure@<new>` CLI (same version!) from the fixture results
   (`internal/ingest/testdata/allure2`) and headless-drive the shell through
   overview → tree → search → test result detail (incl. retries, history,
   attachments) → graphs → timeline → categories → quality gate → global
   attachments/errors tabs, recording every fetched path. Normalize the
   launch-specific segments (`data/test-results/<id>.json`,
   `data/test-env-groups/<id>.json`, `data/attachments/<id>`) and write the
   set to `internal/reports/testdata/golden-fetch-paths.json`.
3. Update the contract test (`internal/reports/synthesize_test.go` /
   `internal/server/it_reports_test.go`) so the synthesizer satisfies every
   recorded path against the fixture launch. CI fails on any gap — that is
   the release gate the spec demands.
4. Re-check brand injection: load a synthesized shell headless and confirm
   `brand.css` resolves, the `--tor-*` palette slots land on Allure's
   semantic vars, and the injected fonts load (no external font fetches).
5. Re-check that no new third-party runtime fetches appear (analytics, fonts,
   anything): the recorded fetch set must contain only same-origin paths.
