# Wave-1 re-verification — the freshness pass (re-shot at the current tree)

The provenance fix: the wave-1 composites were shot at HEAD 9255f74c
(pre-cluster-1+2). This pass re-shot the full matrix at the CURRENT
tree and re-verified all 13 findings against fresh evidence.

## The fresh run

- **Sweep**: `smoke-63d81e89` — 902 cells, 0 errored, routes check
  PASS (35/35), full matrix (all 8 phases, 390/820/1440 × both
  themes). Trigger check: **FAIL (22 unaccounted)** — a SWEEP
  STRICTNESS delta, not an app regression: the script at HEAD scans
  26 trigger keys the 9255f74c-era script never predicted (14 NSelect
  + 9 TorPopover template-literals) and the old auto-skip paths
  became fails (old: 64 auto-skips vs fresh: 37 curated skips).
  None of the 22 are among the wave-1 findings' surfaces.
- **Composites**: `composites-smoke-63d81e89` — 161/161, coverage
  100.0%. INDEX.md + composites-manifest.json written (wave-2 entry
  point).
- **The served build**: the demo's 8670 server had DIED and its
  binary predates the cluster-2 web dist (it embedded the pre-R0
  `--color-text-muted: #5f6b6a`; the master's "demo serves the
  cluster-2 build" was stale). The fresh server runs at
  **127.0.0.1:8672** off a clean `git archive HEAD` Go build embedding
  the post-cluster-2 dist (verified by markers: `#596463` ×4 present,
  the uncommitted followup-batch WIP markers — `rp-menu-drill-caret`,
  `menu-sort` — absent ×0), db = a copy of the demo db (examples-huge
  seeded), fs storage shared read-only. The uncommitted WIP in this
  worktree (8 web files, the followup batch) is deliberately NOT in
  the audit target.
- **Method**: fresh manifest measurements + DOM probes reproducing
  the sweep's open-state mechanics (JS-click chains, the '?' ladder)
  + vision reads of the fresh cells (the re-shoot session's model
  cannot view images; every visual verdict below is a vision-model
  read of the fresh PNGs, quotes verbatim).
- **HEAD moved mid-run** (shared worktree): the followup batch
  (case-view verb + misc) landed as 6221e9e5/fb33061a AFTER the
  sweep ran; the audit build is 63d81e89 (post-cluster-1+2,
  pre-followup — exactly the master's freshness target). The landed
  delta touches web/src in 3 files; the only chart-relevant piece is
  the compact-tier (≤640) axis law, which cannot affect the 820/1440
  verdicts below (9/10). ResultDefectLinks/CaseDetailView are not
  wave-1 surfaces.

## The re-verification table

| # | finding (wave 1) | verdict | fresh evidence |
|---|---|---|---|
| 1 | **P0** filter-dialog + filter-help + keyboard-help collapse at 820/1440 | **CONFIRMED-STILL-BROKEN** | probe: body 24px at 820/1440 (panels 640×112 / 640×71 / 480×71; header+footer only); fine at 390 (844px fullscreen). vision (filter-dialog 820): "a thin ~24px sliver… partial letterforms… the query editor entirely absent". filter-help-dialog + keyboard-help identical (71px panels). |
| 2 | **P0** hide-confirm-dialog collapse | **CONFIRMED-STILL-BROKEN** | probe: panel 560×118, body 24px. vision: consequence text clipped mid-glyph — "…maintainers can" cut at the footer divider; sentence incomplete on a destructive confirm. |
| 3 | **P0** bottombar/dashboard more-sheets EMPTY at 390 | **CONFIRMED-STILL-BROKEN** (one nuance) | probe + sweep: panel 390×65 (was 390×56); `.tor-sheet-body` height **0**; vision: "only grab handle + 'More' + ✕" both themes. Nuance: the menu content NOW EXISTS in the DOM (52/42 items, "Auto-refresh…", "Milestones Storage Settings…") — the body just renders 0px tall, so the user-visible state is unchanged-empty. |
| 4 | **P1** scrim dims in light, not dark | **CONFIRMED-STILL-BROKEN** | vision pair (dashboard-more-sheet 390): light "lightly dimmed ~20-35%", dark "fully transparent — every element reads as if the sheet weren't there". |
| 5 | **P1** dashboard-switcher 390 trigger-sized (148px, ratio 0.379) | **FIXED-BY-THE-CLUSTERS** | fresh sweep: 390 panel **240×52, ratio 0.615** — the ruled per-band width grammar landed (cluster-1 21f196f4 "the switcher's ceiling via max-width"); matches the 820/1440 240px menu. |
| 6 | **P1** cases-grouping popover misanchored + ghost box | **CONFIRMED-STILL-BROKEN** (offset grew) | vision (820): menu ~140px LEFT of trigger, ~38px gap below; the ghost box still present (~20×24, empty, between trigger and menu — "anchored to the empty ghost element rather than the button"). Caveat recorded: a DOM probe measuring `.tor-pop` returned dx=0 — that rect IS the ghost; the visible menu is a different node. Same at 1440. |
| 7 | **P1** history-key-picker opens left at 1440, overlaps sidebar | **CONFIRMED-STILL-BROKEN** | probe (compare-history route): 820 aligned (dx=0); 1440 panel x=108 vs trigger x=236 → **dx=-128** (was ~-80), 340px panel hangs over the expanded rail. Both themes. |
| 8 | **P1** filter-help 390: examples hard-clip, middle wraps ×4 | **CONFIRMED-STILL-BROKEN** | vision: examples column hard-clipped at the dialog edge on 5/8 rows, mid-token, no ellipsis ("env=out=(qa, stag"); the `=in=`/`=out=` rows clip at the identical x — a fixed overflow boundary, not per-cell truncation; middle column wraps to 4 lines. |
| 9 | **P1** board Verdicts-over-time collapses at tile size | **CONFIRMED-STILL-BROKEN** | vision (base-board 820): plot ~6px tall (was ~4px), rotated labels ~110px = 57-60% of the 193px tile, legend collides with the collapsed chart strip; fine on the widget route (full-size). Cluster-2's "chart axes" fixed axis roles/tokens, not this squeeze. |
| 10 | **P1** board-edit: x-labels clipped at 820; drag title "P." at 1440 | **CONFIRMED-STILL-BROKEN** | vision 820: rotated labels lose leading chars at the tile's left edge ("…sty regression #3"); vision 1440: tile-2 header title truncates to **"P."** ("Pass rate") while the three icons render full-size beside it. |
| 11 | **P1** cases fn: subtitles at 11px (12px floor, L13) | **CONFIRMED-STILL-BROKEN** | probe: fn: rows 11px at 820+1440 both themes, w clamped 245px (mixed truncation corroborated by minFont 11 '▾' in the fresh manifest). Cluster-2 DID re-ink them (light #596463, dark #A2AFAE — the token nudge) but the size floor is still violated. |
| 12 | **P1** pass-rate 0.0% contrast (axe, light) | **FIXED-BY-THE-CLUSTERS** | old run: 51 axe color-contrast violations across base cells; fresh: **0** (`.tgp-value` clean both themes; the R0 family + token nudges did their job). Remaining axe violations in the whole fresh run: 6, all dark-theme dropdown metas (`.mst-opt-meta`, `.rs-when`) — NEW, wave-2 material. |
| 13 | **P2** the five small ones | **MIXED** | orphaned Save at 820: **CONFIRMED** (board-edit toolbar: Save alone on row 2 of the card). widget header doubled: **CONFIRMED** ("Verdicts over time" in tile header AND in-body; the Pass-rate tile's header has NO title, icons only — the inverse inconsistency). rotated-and-clipped labels at 820: **CONFIRMED** (see 9/10). settings panel unruly width: **CHANGED** — at 820 the settings page now measures clean proportions (tabs wrap, fixed-width inputs, ~17px margins; only trailing whitespace past the Save row). triple-ellipsis title: **CHANGED/partial** — the widget route at 820 shows no breadcrumb/ellipsis at all (identity carried by the doubled title — see above); the board route at 390 still double-truncates the board name ("Audit showc…" breadcrumb + card title) while the header chip keeps the full name. |

**Score: 2 of 13 fixed by the clusters (5, 12); 10 confirmed still
broken (1-4, 6-11 + the 13-mixed pieces); 1 mixed (13).** The P0
class (the dialog-collapse family + the empty sheets) survived both
clusters untouched — it is the cluster-3 headline, exactly as the
wave-1 doc predicted.

## New facts for the pipeline (not in wave 1)

- The dialog-collapse mechanism is now MEASURED: `.tor-dlg-body`
  computes to a fixed ~24px at ≥820 while 390 goes fullscreen —
  a height/flex bug in TorDialog's desktop branch, not a content
  problem (16/76/61/1 visible kids exist inside the 24px body).
- The empty-sheet mechanism: content IS in the DOM, `.tor-sheet-body`
  height 0 — the sheet's content box never gets height at 390.
- The cases-grouping popover anchors to a stray 26×26 ghost node
  (`.tor-pop`) instead of the trigger — one anchor-reference bug
  explains both the offset and the ghost.
- axe: 51 → 0 on base surfaces; 6 new dark-dropdown-meta violations
  (milestone-trigger, run-switcher `.rs-when`).
- The sweep's own trigger-accounting is stricter at HEAD (26 more
  keys predicted; auto-skips now fail) — the 22 unaccounted need
  either capture-chains or curated skips (wave-2 housekeeping, list
  in the run's FINDINGS.md and manifest).

## Wave 2 — ready

Entry point: `.review/screens/composites-smoke-63d81e89/INDEX.md`
(161 composites, 100% coverage; measurements per cell in
`composites-manifest.json`, full records in
`../smoke-63d81e89/manifest.json`). Suggested batches:
- **base-2**: the base composites wave 1 did not cover (report*,
  testruns, settings-*, compare-*, preferences-*, storage, projects,
  login, milestones, defects*, space*, registry…).
- **styleguide**: all 27 `styleguide-sg-*` composites.
- **open-2**: the open composites beyond wave-1's set (milestone-,
  run-switcher's `.rs-when` contrast, registry-*, notif-*, vp-form-*,
  settings-* selects, sg-dialog/sheet-*…).
- **misc**: role/state/scale/focus/hover composites + the 22
  unaccounted triggers triage.

The fresh server stays up at 127.0.0.1:8672 (clean HEAD build,
pid `~/.tmp-ci/reshoot/serve.pid`) for follow-up probes; the db is a
copy — the shared .demo db was never mutated.
