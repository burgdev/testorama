# Proposal: fix-micro-2026-12-13

<change type="fix-micro" scope="web, skills">The daily micro of 2026-12-13</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): daily micro-change (`fix-micro-<date>`,
one spec-as-list, one lane, one GLM review, one landing). Two items
queued on 2026-12-12 in `openspec/FOLLOWUPS.md`:

- Item 1 (`## Beat (16:33, Dec 12): THE ATTACHMENT's HIGH FIX CLOSED AND ARCHIVED …`):
  sibling copy parity for the two pre-existing ECharts error alerts in
  `AttachmentChip.vue` (after fold F1 of
  `_work/briefs/ui-review-fix-attachment-echarts-sanitize.prereview-glm53.md`).
- Item 2 (`## Beat (16:47, Dec 12): THE GATES BATCH's RE-CHECK APPROVED …`):
  sixth hand's law in `.agents/skills/lane-master/SKILL.md` (read a
  deltas check by its exit code and `CHECK FAILED` line, never its
  summary).

Base tip `058c0e9d`, worked in a private clone with a private `web/`
install. No design; one `ADDED` delta in `specs/web-ui-reports/spec.md`
(disjoint from open changes; zero lost words on archive; required by
`openspec validate --strict`).

## What Changes

THE LIST.

### 1. THE ATTACHMENT CHIP's TWO SIBLING MESSAGES (`web/src/components/report/AttachmentChip.vue`)

**File**: `web/src/components/report/AttachmentChip.vue`. **Class**:
message copy parity (same class as fold F1 landed at `493bd1a0`).
**Ledger beat**: `## Beat (16:33, Dec 12): THE ATTACHMENT's HIGH FIX
CLOSED AND ARCHIVED (its UI review approved with one fold: the reader's
road; the fold landed 493bd1a0; archived 851558de: twenty-five since
Dec 10); the demo rebuilt from the closed tree; the gates batch's fifth
round landed (the fast path proves the head it supersedes); its
re-check opened` (also carried in `## Beat (19:15, Dec 12, the board)`
and `## Beat (00:08, Dec 13, the board)`).

**THE FINDING**: Fold F1 of the attachment-sanitization UI review
appended `Source code and download remain available.` to the three
newly added refusal messages in `loadText` (`OptionUnsafeError` and
the two `RangeError` nesting-depth branches). Two pre-existing
`echartsError` messages of the same class in the same file lacked the
reader's road:

1. `loadText` (`JSON.parse` catch, `kind === 'echarts'` non-`RangeError`
   branch): `` `Invalid JSON in echarts attachment: ${(parseErr as Error).message}` ``.
2. Both `<VChart>` `@error` handlers (inline preview and `TorFullscreen`
   modal): `'Invalid chart option'`.

**STATE VERIFICATION PER MESSAGE** (reading `effectiveKind`,
`hasRenderedView`, `tooBigForInline`, `kind`, and both action bars):

- **Message 1 (`Invalid JSON in echarts attachment: …`) — ROAD
  AVAILABLE (YES)**:
  - Reached only from `loadText` (called from `toggle`,
    `applyExpanded`, or `ensurePreviewLoaded` only when
    `!tooBigForInline`) with `kind === 'echarts'` (neither `'missed'`
    nor `'download'`) and after `text.value = rawText` has populated
    the raw bytes.
  - `effectiveKind` returns `'echarts'` (both `kind === 'echarts'` and
    `echartsError` is non-empty); `RENDERED_KINDS.has('echarts')` is
    `true`, so `hasRenderedView` is `true`.
  - In the row actions (`kind !== 'missed'`) and fullscreen `#actions`,
    the `Source code` toggle (`hasRenderedView && !tooBigForInline`)
    and the `Download` button (`kind !== 'download'` in row;
    unconditional in fullscreen `#actions`) are both rendered and
    functional. Toggling `Source code` switches `sourceMode` to `true`
    and renders `CodeViewer` with the raw attachment text (for a
    non-empty file; a zero-byte file has no code body to display,
    while both action controls and download still remain available).
- **Message 2 (`Invalid chart option`, inline and fullscreen `<VChart>`
  `@error`) — ROAD AVAILABLE (YES)**:
  - `<VChart>` mounts only when `themedEchartsOption` (and therefore
    `echartsOption`) is non-null, which occurs only after `loadText`
    succeeded with `!tooBigForInline`, populated non-empty valid JSON
    into `text`, and classified `kind` as `'echarts'` (declared) or
    `'text'` (shape-probed via `looksLikeEchartsOption`).
  - When `@error` assigns `echartsError`, both `echartsOption` and
    `echartsError` are truthy, so `effectiveKind` is `'echarts'` and
    `hasRenderedView` is `true` for both declared and shape-probed
    attachments; `kind` is neither `'missed'` nor `'download'`.
  - Both the `Source code` toggle (`hasRenderedView && !tooBigForInline`)
    and the `Download` button are rendered and functional in the row
    and in the fullscreen modal header; toggling `Source code` renders
    the raw JSON in `CodeViewer`.

**THE CHANGE**: Append `. Source code and download remain available.`
(the house's exact precedent string, sentence case, no em dash) at all
three sites:

- `loadText` (`JSON.parse` non-`RangeError` catch):
  `` `Invalid JSON in echarts attachment: ${(parseErr as Error).message}. Source code and download remain available.` ``
- Inline `<VChart>` `@error`:
  `'Invalid chart option. Source code and download remain available.'`
- Fullscreen `<VChart>` `@error`:
  `'Invalid chart option. Source code and download remain available.'`

**THE PROOF**:

- Unit pins on `AttachmentChip.vue` and all standing web law suites
  remain green untouched (`attachmentEchartsSanitize.spec.ts`,
  `attachmentChipVerbs.spec.ts`, `attachmentHtmlRender.spec.ts`,
  `attachmentBack.spec.ts`, `mobileReportCompact.spec.ts`,
  `runGlobalsFold.spec.ts`, `runGlobalsParity.spec.ts`,
  `reportAttachmentsSheet.spec.ts`, `categoricalPalette.spec.ts`,
  `designSystemLaw.spec.ts`, `glyphLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); `bash scripts/token-lint.sh`, ESLint,
  and `vue-tsc` clean.
- Live before/after visual proof in the clone against the real server
  on port 8990 with a seeded malformed `.echarts.json` attachment at
  both 390 and 1440 in light and dark (inline and fullscreen, 16 PNGs
  under the lane's log directory): clean wrap (1440 inline 2 lines,
  1440 fullscreen 1 line; 390 inline and fullscreen 3 lines), zero
  clipping (`scrollWidth === clientWidth`, `overflowsViewport: false`),
  AAA contrast (8.32:1–9.73:1), and both `Source code` (rendering raw
  bytes in `CodeViewer`) and `Download` verified live.
- Empirical state probe across both sibling messages (declared and
  shape-probed, inline and fullscreen) confirms exact copy, zero em
  dashes, `Source code` switch rendering raw text, and `Download`
  control present.

### 2. A HAND's LAW INTO THE LANE-MASTER SKILL (`.agents/skills/lane-master/SKILL.md`)

**File**: `.agents/skills/lane-master/SKILL.md`. **Class**: doc /
skill law. **Ledger beat**: `## Beat (16:47, Dec 12): THE GATES BATCH's
RE-CHECK APPROVED WITH ONE LOAD-BEARING FOLD (the delta drift rule
caught in the act: its archive would have erased the ECharts
requirement); THE MASTER's OWN GATE MISS owned (the deltas check read
by its summary line, not its exit code: the fifth round landed past a
red); the fold landed and the archive proven safe` (also carried in
`## Beat (19:15, Dec 12, the board)` and `## Beat (00:08, Dec 13, the
board)`).

**THE FINDING**: In the 16:47 beat of 2026-12-12, the gates batch's
fifth round landed past a red deltas check because the landing gate
grepped the summary line (where lost words read zero) rather than
reading the check's own exit code and `CHECK FAILED` line; the
re-check caught that archiving the stale delta would have erased the
landed ECharts requirement from the main security spec.

**THE CHANGE**: Append the sixth hand's law bullet directly after
`**A STALE COMPILE-SLOT FILE IS CLEARED BEFORE A WAIT BEGINS**
(2026-12-12)` in `## The speed-up`, in the skill's own voice (one law,
its why in one clause, parenthetical evidence):

- `**A DELTAS CHECK IS READ BY ITS OWN EXIT CODE AND ITS \`CHECK FAILED\` LINE, NEVER BY ITS SUMMARY LINE** (2026-12-12): a zero lost-word count can hide a drifted delta whose archive erases another change's landed requirement (the gates batch's fifth round landed past such a red on a grepped summary; the re-check caught it).`

**IN-REPO HELPER CHECK**: Scanned `scripts/`, `justfile`, `cmd/`,
`.agents/`, and `openspec/` for any in-repo master helper carrying a
deltas gate; none exists (`$HOME/.tmp-ci/master/landing-check.sh`
lives outside the repository and belongs to the master alone, left
untouched).

**THE PROOF**: Pure addition in `.agents/skills/lane-master/SKILL.md`
(+5 lines); `bash scripts/check-skill-links.sh` OK; `./devtool typos`
at the recorded count.

## The gates

Unit pins for `AttachmentChip.vue`, standing web law specs untouched,
`scripts/token-lint.sh`, ESLint, `vue-tsc`,
`scripts/check-vocabulary.sh`, `./devtool typos`,
`openspec validate fix-micro-2026-12-13 --strict`,
`scripts/check-skill-links.sh`, A4 line counts, and the before/after
visual proof at 390 and 1440 in light and dark.
