# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". This spec is reviewed by opus (two
rounds at most, A5) BEFORE any implementation; the code review (sonnet,
by mutation, A9: product code) and the UI review (opus, on the pairs at
1440 and 390) run in parallel on one commit (A10); the component check
runs on sonnet; a fix-first verdict gets one fix round to the same
implementer (A7); implementers never commit: the master lands by strict
pathspec, then the committed tree is re-checked. Commands go through the
devtool (`just dev ...`), never raw `npm` or `pnpm`. The reproduction
scripts of the diagnosis (`$HOME/.tmp-ci/band-spec/`) are transient, like
`.parity/`; their readings are `evidence.md`.

## 1. The before, on the tip

- [x] 1.1 Re-read the three cells of `evidence.md` on the tip's served
      build (the demo at 8670, GETs and the widget-data read batch only,
      a fresh context per cell): `?group_by=verdict,PLATFORM` at 1440
      and 390, `?group_by=PLATFORM,external_ref` at 1440. ORACLE: the
      band word's rect intersects the middle leaf's (one overlap at
      each flat cell, six at the rotated one), read from the chart's
      display list as `evidence.md` does.
- [x] 1.2 Re-read A-2 and item 3 on the tip: the add picker's row at two
      levels (`picked`, the URL unchanged after the click); the glyph
      law's pin red on `WidgetRenderer.vue` with `'charts'` named (a
      focused vitest run of `web/tests/glyphLaw.spec.ts` by file, its
      worker cap passed by hand: the lane-worker skill's FAST checks).
      ORACLE: the three readings as `evidence.md` records them.
- [x] 1.3 Shoot the cells of design 5 BEFORE (1440 light and dark, 390
      light and dark; the two groupings; the add picker open at two
      levels; the form trigger hovered at 1440 and at rest at 390).
      ORACLE: the PNGs under `$TMPDIR`, read by eye against 6.1.

## 2. A1: the band row sits below the leaf row (ruling A1)

- [x] 2.1 `bandAxisBlock` (`web/src/lib/dashboardCharts.ts`): the
      non-horizontal band axis takes `offset` = the leaf labels' extent
      below their axis line, read from the leaf block
      `categoryAxisBlock` builds (`rotate`, `width`): the label margin
      plus the line height at 0 degrees, plus `(w + h) · sin 45°` at
      45, plus `w` at 90. The horizontal form keeps `position: 'right'`
      and no offset. ORACLE: P1 and P2 green; the offset-removed mutant
      reds (1) at both tiers; the margin-dropped mutant reds P1 (2); the
      flat-measure mutant reds P2 (1); the 90-at-45 mutant reds P2 (2);
      each restored, the restore's checksum logged.
- [x] 2.2 The head comment's two-tier paragraph states the row law (the
      band words one label margin under the leaves; the containment
      pays the row; the cap is the measure at the rotated tiers).
      ORACLE: the diff is comments only.

## 3. A2: the add picker's row clears every level (ruling A2)

- [x] 3.1 `onAdd` (`TorGroupLevels.vue`): the `'none'` source writes the
      empty grammar (`serializeLevels([])`); the head comment's line on
      the add picker says so. ORACLE: P4 green, its mutant red; P5 green
      at the board tier (the key dropped, or empty on a board that
      declares a grouping, Reset showing there alone).
- [x] 3.2 `TorGroupByPicker.vue`: one active value (`levels` serialized
      when the host passes a list, else `modelValue`); every picked
      comparison reads it: the none row's and the gallery rows' alone (the dimension rows keep `modelValue`). ORACLE: P6
      green; the `picked: !modelValue` mutant reds it; the chip
      picker's pins and the single-picker hosts' pins stay green.

## 4. G: the trigger's glyph (ruling G)

- [x] 4.1 `TorIcon.vue`: the `LUCIDE` map gains ONE entry,
      `'chart-form': ChartNoAxesCombined` (the import from
      `lucide-vue-next`, the pinned set; its comment cites this change:
      the chart's FORM, a package glyph, never an entity's and never a
      widget type's; no SVG path is written). `WidgetRenderer.vue`: the
      trigger's `TorIcon` name `charts` to `chart-form`; the three
      comments naming the glyph follow. ORACLE: P7 green (the focused
      run of `glyphLaw.spec.ts`: no offender, no allowlist entry added;
      the `charts`-back mutant reds it with `WidgetRenderer.vue` named);
      `torIconRegistry.spec.ts` green untouched (its reference pin and
      its lower bound); `lib/glyphs.ts` untouched by diff.
- [x] 4.2 `DESIGN.md` ("The switch") and `web/STYLEGUIDE.md` ("The
      chart form switch"): the glyph's name (`charts` to `chart-form`).
      The archived change's sentences (the design's, the tasks', the
      requirement's no-new-icon one) are corrected by THIS change's
      record (proposal "Why"), never edited in the archive. ORACLE:
      `grep -n 'charts. glyph'`
      over the two files reads nothing (the Dashboards row of DESIGN.md's icon table names `charts` in its own words and is untouched).

## 5. The pins

- [x] 5.1 P1 and P2 of design 4 in `web/tests/dashboardGroupedAxisRender.spec.ts`
      (the SSR SVG renderer, the file's own registration; the display
      list's text rects; the flat tier, then 45 and 90 on labels that
      fill the truncation width). ORACLE: each red first on the tip's
      behaviour (the tip has no offset: P1 (1) and P2 (1) red), green
      after; every mutant red where design 4 says.
- [x] 5.2 P3: the F4 and F5 pins of the same file green with no edit.
      ORACLE: the run's tail.
- [x] 5.3 P4 and P6 in `web/tests/torGroupLevels.spec.ts`; P5 in
      `web/tests/dashboardGrouping.spec.ts` (the two boards). ORACLE:
      red on the tip (P4: nothing emitted; P5: the URL unchanged; P6:
      the row picked at two levels), green after; the mutants red.
- [x] 5.4 P7 in `web/tests/dashboardChartFormSwitch.spec.ts` (the
      trigger renders `chart-form`; the name resolves in the registry to
      a component, and is in no `ENTITY_GLYPH` value and in no
      `WidgetPalette` `TYPE_ICON` value) beside the untouched
      `glyphLaw.spec.ts` and `torIconRegistry.spec.ts`; its mutants per
      design 4. P8: the form switch's suites green as they are. ORACLE:
      the run's tail.

## 6. The UI evidence and the lane's gates

- [x] 6.1 Shoot the AFTER on the cells of 1.3; the pairs ride with the
      report. ORACLE: the band words bold on their own row, one label
      margin (8 px) under the leaves, centred over their bands; the
      rule between bands unchanged; the plot shorter by the row and no
      bar narrower; the picker's row unpicked at two levels and the
      active gallery row picked; the trigger's glyph the combined chart
      (`chart-form`) at 14 px, legible, in the same box, hit area and
      reveal.
- [x] 6.2 The vitest slice of the zone, run by file with the worker cap
      passed by hand
      (`dashboardGroupedAxisRender.spec.ts`, `dashboardGrouping.spec.ts`,
      `torGroupLevels.spec.ts`, `dashboardChartFormSwitch.spec.ts`,
      `dashboardChartForms.spec.ts`, `glyphLaw.spec.ts`,
      `torIconRegistry.spec.ts`, `designSystemLaw.spec.ts`); `dev check`
      (the lane gate); `dev lint` ONCE, at the end. ORACLE: the logs
      under `$TMPDIR`; zero new law findings, the ratchet lists still
      empty. (The lane, 2026-12-07: the eight files by file at two
      workers, 320 green and the one pre-existing `skipIf(!SEED)`;
      `dev lint` once, green; `dev check` NOT run — the dispatch brief
      forbids the whole web suite and the heavy gates in a lane; the
      master's committed-tree check is the gate.)
- [x] 6.3 The visual baselines: none moves by reading (design 6); the
      master's quiet-window run confirms the `board` pair green with no
      update. ORACLE: the visual tier's board cells green.
- [x] 6.4 Copy laws: no em dash in UI copy; the vocabulary gate green
      (`bash scripts/check-vocabulary.sh`: the forbidden word absent
      from the diff); sentence case. ORACLE: the greps in the report.

## 7. Reviews and landing (the master)

- [x] 7.1 Code review (sonnet, by mutation) and UI review (opus, on the
      pairs at 1440 and 390, light and dark) on one commit; one fix
      round answers both; the verdict text filed under the change.
- [x] 7.2 Land by strict pathspec; the committed tree re-checked (the
      full web check: `glyphLaw.spec.ts` green, no red); the CHANGELOG
      line and the ledger entry written.
