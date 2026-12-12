# Tasks — fix-attachment-echarts-sanitize

Security product fix (HIGH). Zones: `AttachmentChip.vue` option path +
unit spec (`Z1`), `web/tests/security/` cells ordered AFTER
`fix-security-browser-suite` lands (`Z2`), security delta (`Z3`). Lane
law (AGENTS.md): NEVER run `pnpm install` while `web/node_modules` is a
symlink; `dev lint` ONCE at the end; never commit (the master lands by
strict pathspec). Code cited by symbol; test mechanics are the
implementer's (A4). Every task's evidence lands under
`$HOME/.tmp-ci/<lane>-logs/`.

## 0. Baseline & ordering check (before any edit)

- [x] 0.1 Confirm `web/tests/security/sanitize-option-grammar.spec.ts`
      passes (`pnpm exec vitest run --maxWorkers=2
      tests/security/sanitize-option-grammar.spec.ts`: 18 passed) and
      `tests/attachmentHtmlRender.spec.ts`,
      `tests/attachmentChipVerbs.spec.ts`, `tests/echartsProbe.spec.ts`
      pass.
- [x] 0.2 Verify ordering against `fix-security-browser-suite`: confirm
      this lane is rebased on landed `fix-security-browser-suite` before
      editing `Z2` (`web/tests/security/`). If security priority forces
      landing ahead of `fix-security-browser-suite`, follow design §3's
      explicit contingency (real-server Playwright proof across ALL three
      CSP postures `none`, `go`, `nginx` via `page.route` header override
      + beacon capture, with `specs/security/spec.md` aligned so it does
      not claim `security.e2e.ts` coverage until the fold lands) and
      record it in the handoff.

## 1. Z1: `web/src/components/report/AttachmentChip.vue` (design 1)

- [x] 1.1 Import `OptionUnsafeError` and `sanitizeOption` from
      `@/lib/metricCharts`, and add the iterative helper
      `assertNoImageUrls(option)` inside `AttachmentChip.vue` refusing
      any string matching unanchored `/image:\/\//i` (closing `image://`,
      `emptyimage://`, `emptyImage://`, and any prefix-stripped symbol
      variant) and any plain object with an own string `image` property
      at any depth by throwing `OptionUnsafeError` (allowing `path://`
      vector symbols).
- [x] 1.2 In `loadText`, clear `echartsError` on start, read `const
      rawText = await blob.text()` and re-check `if (mySeq !== seq) return`
      BEFORE assigning `text.value` or parsing, keep `JSON.parse` and
      `sanitizeOption`/`assertNoImageUrls` in separate `try/catch` blocks,
      and route BOTH explicit `kind === 'echarts'` and shape-probed
      `looksLikeEchartsOption(json)` options through `sanitizeOption(json)`
      then `assertNoImageUrls(safe)` ONCE at parse time before assigning
      `echartsOption`.
- [x] 1.3 On `OptionUnsafeError` (from `sanitizeOption` or
      `assertNoImageUrls`) or `RangeError`: keep `echartsOption` `null`
      (`<VChart>` never mounts) and set `echartsError` to a clear
      sentence-case, em-dash-free named refusal message. Rethrow any other
      unexpected error outside the JSON-parse catch block.
- [x] 1.4 Update `effectiveKind` so it returns `'echarts'` when
      `echartsOption` OR `echartsError` is set, and update
      `hasRenderedView` to check `effectiveKind` so BOTH declared and
      shape-probed ECharts attachments expose the `Source code` /
      `Rendered view` switch (`CodeViewer`, inert text).
- [x] 1.5 Keep `themedEchartsOption` merging ONLY the house's own theme
      defaults (`textStyle.color`, `CATEGORICAL_PALETTE`) strictly AFTER
      sanitization, with `!Array.isArray(opt.textStyle)` guarded and zero
      `tooltip` override.
- [x] 1.6 Add an explicit `echartsError` branch inside the `TorFullscreen`
      modal (`att-modal`) when `effectiveKind === 'echarts' && !sourceMode
      && echartsError`, rendering `<p class="att-text-err" role="alert"
      data-testid="echarts-error">{{ echartsError }}</p>` before the raw
      `CodeViewer` fallback.
- [x] 1.7 In `watch(href)`, reset `echartsOption = null`, `echartsError =
      ''`, `sourceMode = false`, and increment `seq` alongside `urlSeq` so
      reused chips and racing fetches never leak option or error state.

## 2. Z1: Unit pin `web/tests/attachmentEchartsSanitize.spec.ts` (design 5, U1–U7)

- [x] 2.1 Pin U1 (`EVALISH` strings: run-6 PoC, `=>`, `eval(`, `function`;
      prototype-pollution keys `__proto__`, `constructor`, `prototype` at
      top level and nested): `echarts-error` (`role="alert"`) visible in
      both inline preview and fullscreen modal, `<VChart>` never mounts,
      `Source code` toggle switches to inert `CodeViewer`.
- [x] 2.2 Pin U2 (HTML-only formatters without `EVALISH`, omitted
      `renderMode`, explicit `renderMode: 'html'`, per-series
      `series[].tooltip`, `axisPointer.tooltip`): `<VChart>` receives
      `renderMode: 'richText'` and `confine: true` on every tooltip at
      every depth.
- [x] 2.3 Pin U3 (shape-probed `application/json` via
      `looksLikeEchartsOption` for both HTML-only hardening and `EVALISH`
      / `__proto__` refusal + `Source code` toggle; plain non-chart
      `application/json` carrying `"function"` stays `text` with zero
      refusal).
- [x] 2.4 Pin U4 (single-call pre-theme sanitization + reactive theme
      merge): spy on `sanitizeOption` to prove it runs **exactly once**
      in `loadText` on raw unmerged JSON (neither `textStyle.color` nor
      `CATEGORICAL_PALETTE` defaults on its argument); flip
      `resolvedTheme` light <-> dark and assert `:option` updates with
      **zero extra `sanitizeOption` calls**, preserving `renderMode:
      'richText'` + `confine: true`, user `textStyle` precedence, and
      non-array `textStyle` guard; refused options keep
      `themedEchartsOption` `null`.
- [x] 2.5 Pin U5 (adversarial deep nesting `RangeError` and non-object
      JSON root `[1, 2]` fail closed to `echarts-error` with no `<VChart>`
      and no stuck `echarts-loading`).
- [x] 2.6 Pin U6 (`href` change resets `echartsOption`, `echartsError`,
      and `sourceMode`, and a stale `blob.text()` resolving after `href`
      changes cannot overwrite the new attachment's option or error).
- [x] 2.7 Pin U7 (all 7 R1 canvas/richText image-URL vector classes PLUS
      the 6 `emptyimage://` / `emptyImage://` bypass surfaces:
      `series[].symbol: 'image://...'` / `'emptyimage:///__beacon'` /
      `'emptyImage://http://exfil.test/__beacon'` + whitespace/case/
      protocol-relative, `legend.icon`, `dataZoom[].handleIcon`, `gauge`
      `pointer.icon`, `xAxis.axisLine.symbol` array,
      `series[].itemStyle.decal.symbol: 'emptyImage://http://exfil.test/__beacon'`,
      root `backgroundColor: { image }` + bare-relative,
      `tooltip.backgroundColor: { image }`, `axisLabel`/`label`
      `rich.*.backgroundColor: { image }`, `series[].itemStyle.color` +
      root `color[]` `{ image }`, and shape-probed `application/json`
      `{ image }`): all refused via `OptionUnsafeError` -> `echarts-error`
      (`role="alert"`), `<VChart>` absent inline + fullscreen, `Source
      code` works; vector `path://` symbols still accepted.

## 3. Z2: Security browser cells (design 3 & 5, E1–E4; post-`fix-security-browser-suite`)

- [x] 3.1 Extend `web/tests/security/serve-src.mjs`'s inline chart-sizing
      `<style>` block (only — never its ESM/sandbox/CSP logic) with
      `.att-echarts-frame, .att-modal-echarts-frame { display: block;
      width: 100%; height: 300px; }` so `<x-vue-echarts>` renders a
      non-zero hoverable `<canvas>` under `serve-src.mjs`.
- [x] 3.2 Extend `web/tests/security/probe-init.js` with hostile ECharts
      attachments on `run-probe` (`att-echarts-run6`, `att-echarts-html`
      carrying same-origin `/__beacon`, cross-origin
      `http://exfil.test/__beacon`, `onerror` `<img>`, and per-series HTML
      tooltip, `att-echarts-shape` bare `application/json`, and
      `att-echarts-imgurl` covering `image://`, `emptyimage:///__beacon`
      and `emptyImage://http://exfil.test/__beacon` on `series[].symbol`
      and `series[].itemStyle.decal.symbol`, `tooltip.backgroundColor:
      { image }`, and `rich.*.backgroundColor: { image }` with
      same-origin + cross-origin + bare/protocol-relative URLs).
- [x] 3.3 Extend `web/tests/security/security.e2e.ts` (registering
      `page.route` on `**/__beacon*` and `http://exfil.test/**` to count
      and fulfill beacons cleanly) with attachment ECharts regression
      cells across `CSP=none`, `CSP=go`, and `CSP=nginx`: pin E1
      (`EVALISH` refusal, zero `<canvas>`, zero DOM injection, zero
      beacons, zero JS, zero CSP errors), E2 (HTML-only canvas `richText`
      tooltip with live ZRender `TSpan`, `renderMode === 'richText'`,
      `confine === true`, zero injected `<img>`, zero same-origin and
      zero cross-origin beacons, zero JS, zero CSP errors), E3
      (shape-probed `application/json`), and E4 (canvas/richText
      image-URL refusal with zero `<canvas>`, zero same-origin and zero
      cross-origin beacons on open or hover, zero CSP errors).
- [x] 3.4 Update `web/tests/security/README.md` with the new ECharts
      attachment regressions and chart-sizing note.
- [x] 3.5 Run the entire Playwright security suite (`TOR_SEC_PORT=<port>
      pnpm exec playwright test -c tests/security/playwright.config.ts`):
      confirm all cells pass with 0 failures.

## 4. Mutants logged (A9: reviewer re-runs them; design 5)

- [x] 4.1 Mutant `drop-sanitize` (temporarily assign raw `json` without
      `sanitizeOption` in `AttachmentChip.loadText`): confirm U1, U2, U3,
      E1, and E2 red; restore and confirm green.
- [x] 4.2 Mutant `drop-harden` (temporarily bypass `hardenTooltip` while
      keeping `walk` check): confirm U2 and E2 red (DOM injection +
      beacons under `none`/`go`/`nginx`, JS under `none`); restore and
      confirm green.
- [x] 4.3 Mutant `drop-shape-probe-sanitize` (temporarily skip
      `sanitizeOption` on the `kind === 'text'` branch): confirm U3 and E3
      red; restore and confirm green.
- [x] 4.4 Mutant `drop-fullscreen-error` (temporarily remove modal
      `echartsError` branch): confirm U1's fullscreen leg reds; restore
      and confirm green.
- [x] 4.5 Mutant `drop-href-reset` (temporarily drop `echartsOption` /
      `echartsError` reset in `watch(href)` or the post-`blob.text()`
      `mySeq !== seq` check): confirm U6 reds; restore and confirm green.
- [x] 4.6 Mutant `theme-before-sanitize` (temporarily merge theme
      defaults before calling `sanitizeOption` inside reactive
      `themedEchartsOption`): confirm U4 reds (unmerged-input check and
      zero-re-calls-on-theme-flip check); restore and confirm green.
- [x] 4.7 Mutant `drop-image-url-guard` (temporarily bypass
      `assertNoImageUrls` in `AttachmentChip.loadText`, AND verify
      re-anchoring `/image:\/\//i` back to `/^\s*image:\/\//i`): confirm
      U7 and E4 red (live beacons fire on open and hover across
      `none`/`go`/`nginx`, `img-src` CSP errors under `go`); restore and
      confirm green.

## 5. Standing journeys, visual evidence (A18) & final gates

- [x] 5.1 Build embedded binary in the lane clone (manual steps under
      `scripts/compile-slot.sh`, no `pnpm install`) and run standing
      journeys against a backgrounded server (pid recorded, streams
      closed, exe/cwd-checked stop): `web/tests/journey/attachments.e2e.ts`
      (J1) and `web/tests/journey/report-attachments-sheet.e2e.ts` (J2)
      green.
- [x] 5.2 Capture before/after visual pairs for UI review (A18): benign
      ECharts attachment tooltip (`richText` on canvas, light + dark) and
      refused unsafe attachment (inline preview, fullscreen modal, and
      `Source code` toggle, desktop 1440 + phone 390).
- [x] 5.3 Verify `git diff --name-only` stays strictly inside Z1 + Z2 +
      Z3 (`web/src/lib/metricCharts.ts` and
      `sanitize-option-grammar.spec.ts` untouched; `serve-src.mjs` diff
      limited to the inline chart-sizing `<style>` rule).
- [x] 5.4 Run final gates:
      - `pnpm exec vitest run --maxWorkers=2 tests/attachmentEchartsSanitize.spec.ts tests/attachmentHtmlRender.spec.ts tests/attachmentChipVerbs.spec.ts tests/echartsProbe.spec.ts tests/security/sanitize-option-grammar.spec.ts`
      - `bash scripts/token-lint.sh`
      - LAW specs: `pnpm exec vitest run --maxWorkers=2 tests/glyphLaw.spec.ts tests/designSystemLaw.spec.ts tests/reportTypeFloor.spec.ts`
      - `cd web && pnpm run check` (vue-tsc)
      - `openspec validate fix-attachment-echarts-sanitize --strict`
      - `python3 ~/.tmp-ci/aes-spec-logs/build-deltas.py --root . --check`
      - `bash scripts/check-vocabulary.sh`
      - `dev lint` ONCE at the end.
