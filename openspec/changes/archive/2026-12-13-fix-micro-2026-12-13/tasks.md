# Tasks: fix-micro-2026-12-13

THE LAWS: private self-contained clone off the worktree's base tip
`058c0e9d` (`design-testorama-allure-architecture`); the worktree READ
ONLY; private non-symlink install in `web/`; nothing under bare `/tmp`;
heavy Go builds under `scripts/compile-slot.sh` with
`GOFLAGS=-p=4 GOMAXPROCS=4`. No design; one `ADDED` delta in
`specs/web-ui-reports/spec.md` (disjoint from open changes; required by
`openspec validate --strict`).

## 1. The list (A13: one lane, one spec-as-list; the exact changes in the proposal)

- [x] 1.1 CHIP-1: verify `effectiveKind`, `hasRenderedView`,
      `tooBigForInline`, row actions, and fullscreen `#actions` for
      both pre-existing `echartsError` messages in
      `web/src/components/report/AttachmentChip.vue` (`Invalid JSON in
      echarts attachment: …` in `loadText`; `Invalid chart option` on
      both inline and fullscreen `<VChart>` `@error` handlers). Both
      roads (`Source code` and `Download`) are truly available in every
      site; append `. Source code and download remain available.`
      (sentence case, no em dash) at all three sites.
- [x] 1.2 VISUAL-1b: build before and after servers in the clone on
      port 8990 (background, pid recorded, streams closed, stopped by
      verified pid), capture before/after screenshots at 390 and 1440
      in light and dark (inline and fullscreen) under the lane's log
      directory, and verify clean wrap, zero clipping, contrast, and
      live `Source code` / `Download` availability.
- [x] 1.3 SKILL-2: append the sixth hand's law bullet (deltas check
      read by its own exit code and `CHECK FAILED` line, never its
      summary line) to `.agents/skills/lane-master/SKILL.md` directly
      after the fifth Dec 12 hand's law; confirm no in-repo master
      helper carries a deltas gate.

## 2. The gates

- [x] 2.1 Unit pins of `AttachmentChip.vue` files green; standing web
      law specs (`designSystemLaw.spec.ts`, `glyphLaw.spec.ts`,
      `reportTypeFloor.spec.ts`) green and untouched;
      `bash scripts/token-lint.sh` green.
- [x] 2.2 ESLint and `vue-tsc` clean.
- [x] 2.3 `bash scripts/check-vocabulary.sh` OK and
      `bash scripts/check-skill-links.sh` OK.
- [x] 2.4 `./devtool typos` at the recorded count.
- [x] 2.5 `openspec validate fix-micro-2026-12-13 --strict` valid.
- [x] 2.6 A4 line counts recorded for every file under
      `openspec/changes/fix-micro-2026-12-13/`.

## 3. The review and the landing

- [x] 3.1 THE ONE REVIEW (A13: GLM's routine tier).
- [x] 3.2 THE MASTER LANDS by strict pathspec, then re-checks the
      committed tree.
