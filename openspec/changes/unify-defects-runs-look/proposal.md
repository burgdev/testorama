# Unify the Defects and Test runs look, with the rows' boundary first

> FALLBACK DRAFT, 2026-12-07: written by the GLM profile while the
> Claude window is closed (it opens at 10:00). Every ruling below is
> opus's to re-confirm at the spec review (A6); the marked rulings are
> the master's, carried PENDING THE OWNER'S WORD. THE FIX ROUND (FALLBACK,
> GLM; R1's F1 to F8, N1 to N12): F1, F2 and F4 carry the master's
> rulings; the strips' fades join as the fifth ruling.

## Why

The owner's words (2026-12-06), verbatim: "Do a full ui review
afterwards. I still see many issues." The owner, the same day: "Also
make sure defect view and test run look similiar." And: "Defect view is
not good on mobile."

The review (opus, `_work/briefs/full-ui-review-2026-12-07.md`: 47
surfaces at 1440, 820 and 390, light and dark, 282 cells with an axe run
and probes for small text, overflow, truncation, headings and hit areas;
flows on the demo and on a private server) names one P0 and ten more
findings on the two surfaces the owner named. This change is the first
wave's C1.

- **THE P0, DEF-1: the registry's rows have no boundary.** Each row is
  line 1 (the id chip and the facts) and line 2 (the title), with no
  separator and no gap. A title sits as close to the NEXT row's `SUG-`
  id as to its own, so a reader pairs ids with the wrong titles: a
  triage risk, and the owner's "not good on mobile". At 390 the title
  wraps to a second line and touches the next row. The List master's
  narrow row (`runs/RunListRow.vue`) wears `separated`, the hairline
  `TorListRow` already carries.
- **Two Group by controls (DEF-2), three in truth.** Test runs and the
  dashboards group through `TorGroupLevels` (levels, recent picks);
  Defects is a hand popover; Cases a hand Flat / By package menu.
- **The head (DEF-3, DEF-4).** Defects' h1 reads 16px against Test
  runs' 24; at 1440 five rows stand before the first defect (the search,
  the quick row, Sort alone on its own row, six status chips wrapped
  onto two rows in the 360px pane); at 390 Sort is off-screen.
- **The detail (DEF-5, DEF-7, DEF-9, RPT-2).** Five sheet controls
  of this change's stand under the 44px touch floor (the traceback
  viewer's five more are C3's); ten unlabelled red dots follow the
  status pill; the id chip squeezes the title at 390; a wrapped fact
  line leads with a separator.
- **The section (DEF-6, DEF-8).** Custom patterns offers no create verb
  when a project has none, and its header sits directly over the
  suggestion rows, which read as its children.
- **The report's Defects tab (RPT-4).** A second "Defects" heading
  sits under the Defects tab, and the whole chrome nests in the 360px
  pane.

## What changes

1. **THE P0, the row's boundary (design 2).** Every registry row and
   every group row wears the List's hairline (`TorListRow`'s
   `separated`; an open group's first row none, as the reference's) and
   the chapter's air between rows (a `--tor-space-1` block inset, the
   host's one rule on both rows), at every tier, in the lane and so in
   the report's Defects tab, which mounts the same rows. The row keeps
   the owner's line order (OWNER RULING 2), which is the List master's
   own narrow recipe.
2. **One head (design 3, Q1 (a)).** `TorPaneHeader` gains a `size` prop;
   Defects' h1 reads the List's (`--tor-text-xl`/600/tight) at every
   tier and the compact head stays one row at 390. The count line reads
   the total and the reference's facts ("in N groups", "loading N of
   M"); the lane breakdown leaves it for the chips, which are it.
3. **One bar (design 4, Q8).** Three rows before the list, each ONE line
   at every tier and pointer: search; quick (Sort first, then Group by,
   Category, Override); the status strip. Below 1024 and on coarse
   pointers the select-all leaves the quick row for the Select mode's
   bar, on every host: the report's Defects tab passes the Select mode
   too. The two strips are the touch strip at every tier, a strip
   fading only while it can scroll (the owner's fade law; the
   fine-pointer fade is the fifth ruling, below); on a fine pointer a
   vertical wheel scrolls an overflowing strip sideways until its end.
4. **One Group by control (design 5, Q2).** `TorGroupLevels` on Defects
   (Status, Category, Test case as up to three nested levels in the
   URL's levels grammar) and on Cases (Package, one level). The two
   hand popovers retire. The primitive takes the host's own dimensions
   and its ceiling; no run dimension, run preset or Recent entry
   appears or is written on either surface.
5. **The detail (design 6).** `.tor-hit` on the sheet's inner controls
   (the rename pencil, the fact links, each of the overview's three
   `RUN-` links); at the compact tier the id chip leads the facts line
   and the title takes its row; the history dots follow a visible
   lead-in fact off the same feed, in the house's grammar ("Last N
   runs, H with this defect").
6. **`TorMetaLine` (design 7, RPT-2).** The break law reverses: a
   separator never leads a wrapped line (it may end one). Rich items
   join a fact line through one scoped slot. The defect header's facts
   join through it; its hand "|" separators retire; whole facts wrap
   with at least 4px between the lines (a measured gap: FX-1 under
   MODIFIED).
7. **The Custom patterns section (design 8).** The disclosure (its
   section rule already standing) gains the section's margin below, and
   its empty note carries its create verb.
8. **The report's Defects tab (design 9, RPT-4).** The lane renders no
   page title there (the tab is the title; the count line and the
   actions stay); its rows carry the boundary by construction; the tab
   passes the Select mode (the same verb and bar as the page's).

## THE OWNER'S: four rulings PENDING THE OWNER'S WORD, and one question

Each is carried as **PENDING THE OWNER'S WORD**: the master's
recommendation is written into the design, the implementation proceeds
on it, and the owner may overturn any. An overturn is one fix round on
the files the design names under that question.

- **Q1, the heading scale and the archetype: option (a).** Defects keeps
  the split Workspace; its h1 goes to the List's size (24px) and its
  filter chrome to the List's density (three one-line rows). The
  report's and Cases' h1s do not move (the report's is parity-pinned at
  15; Cases reads 15 until its own change). (design 3.)
- **Q2, one Group by control everywhere: YES.** Defects and Cases get
  the multi-level `TorGroupLevels`, on their own dimensions. (design 5.)
- **Q8, Defects at 390: opus's third option.** Sort first in the quick
  row, the select-all into the Select mode's bar, on every host (the
  report's Defects tab passes the Select mode: the fix round's F1, the
  master's ruling). (design 4.)
- **THE ROW'S LINE ORDER (the question this spec adds).** The review's
  fix direction for DEF-1 reads "title first, then the id". That turns
  OWNER RULING 2 (`RegistryRow.vue`: "a TWO-LINE tree row in the
  owner's own order"), which the design-system law says SHALL stay. THE
  MASTER'S RECOMMENDATION FOR OPUS TO CONFIRM: the order stays; the
  boundary is the cure. The List master's own narrow row
  (`RunListRow.vue`: `[['status', 'id', 'meta'], ['title', 'counts']]`)
  is id first and title second, so the order is the reference's;
  whichever part ends a row abuts the next row's first line, and only
  the boundary cures that; on a phone the title owns its line. (design
  2.) OVERTURN: one slot-order change, one scenario's wording, the
  baselines with their diff images.
- **The strips' fades at every tier (the fix round's F2, the master's
  ruling).** The owner's fade ruling (fix-report-overview, verbatim;
  PAR-D's M4): "Transition is only needed when I can scroll it (only
  on mobile or with touch)." It STANDS AS THE DEFAULT: a strip fades
  only while it can scroll, at the touch tiers as today. This change
  makes the strips one-line at the fine-pointer tiers too, scrollable
  by the wheel (design 4), and a strip that overflows there takes the
  fade: that is the ruling's own condition past its parenthetical, and
  it is carried here as the FIFTH ruling, PENDING THE OWNER'S WORD.
  (design 1, 4.) OVERTURN: the fades return under `(pointer: coarse),
  (max-width: 640px)` and the three one-line rows hold at every tier
  alone.

## Deferred, BLOCKED with the wording

1. **RPT-4's right pane.** "The right pane keeps the previously
   selected test." What the report's right plane shows when its Defects
   tab opens is the report's own state: the report's zone (C3 holds its
   tree). ROUTED with the finding's wording; BLOCKED on that lane.
2. **RPT-2's report glue.** "build 1large-51…": the hand `build {{
   buildOrder }}` element beside the `TorMetaLine`
   (`TestRunReportView.vue`, `.rp-meta`) is the report's file. ROUTED:
   it becomes the fact line's first rich item through design 7's slot;
   BLOCKED on the report's lane. Not an A8 fold (markup moves).
3. **DEF-5's traceback viewer buttons** (copy, download, fullscreen,
   syntax, Wrap: 24px). "The viewer's half is C3": the parity
   component's wrapper is C3's. BLOCKED on C3.
4. **Cases' h1 and type scale.** The master's words (PAR-D, deferred
   1): "Cases in its own change". `CasesView.vue` keeps `.tor-type-v1`
   and its 15px h1.
5. **Defects as a List (Q1's option (b)).** Not this change: a detail
   on its own page is a new change. BLOCKED on a slot.
6. **The status row's More overflow**, the review's fix direction for
   DEF-4: not taken (design 4 records why); the owner's M4 ruling stands.
7. **Custom patterns' place on a phone** (PAR-D, deferred 5): still
   the owner's call; design 8 changes its boundary, not its place.
8. **The narrow tier and a physical device.** 641 to 1023 is shot by
   the lane; everything is Chromium's emulation, no software keyboard.
9. **Settings' h2 sizes** (DEF-3's tail): no file of this change's.

## Impact

- Web, zone UDL-P (the two primitives, through the design-system owner
  S2): `web/src/components/ui/TorPaneHeader.vue`, `TorMetaLine.vue`,
  their styleguide sections and chapters, `web/tests/ui/torPaneHeader.spec.ts`,
  `web/tests/ui/torPageHeader.spec.ts` (its lane F pin) and a
  `web/tests/ui/torMetaLine.spec.ts`.
- Web, zone UDL-D (Defects): `web/src/views/DefectsView.vue`;
  `web/src/components/defects/{RegistryLane,RegistryRow}.vue`,
  `registryRows.ts`, `DefectHeader.vue`, `CustomPatternsSection.vue`;
  `web/src/composables/{useDefectsRoute,useRegistryBulk,useWheelSideways}.ts`
  (the last new: the strips' wheel); the specs
  `web/tests/defects*.spec.ts`, `mobileDefectsLayout.spec.ts`; the
  journeys `ds-defects-*.e2e.ts`. `web/src/views/TestRunReportView.vue`
  (C3's; C3 lands first) is read, edited only as the lane's new props
  move it (`titled`, the Select mode's flag and events).
- Web, zone UDL-F (the grouping primitive: this change's until it
  lands, then the LENDER of `components/filter/**` to C2, which opens
  after it): `web/src/components/filter/{TorGroupLevels,TorGroupByPicker}.vue`,
  `web/tests/torGroupLevels.spec.ts`.
- Web, zone UDL-C (the cases list's Group by site): the `groupsel`
  block, `setGrouping` and the imports of `web/src/views/CasesView.vue`
  (named with `components/cases/**` and `components/case/**`, its whole
  reach); `web/tests/caseShellParity.spec.ts`, `caretRotationBox.spec.ts`,
  `auditFixCluster3.spec.ts` (their hand-control cases retire).
- Web, zone UDL-N (the docs): `DESIGN.md` ("Page anatomy": the Defects
  member's rulings), `web/STYLEGUIDE.md` (the TorPaneHeader, TorMetaLine
  and TorListRow rows; "The grouping levels"; "The fact line"),
  `web/styleguide/{TorPaneHeader,TorMetaLine,TorListRow}.md`, the
  design-system zone map, the visual baselines by pathspec.
- Specs: `web-ui-defects` (the bulk), `design-system` (the two
  primitives and the grouping law). No delta in `testruns`, `api-*` or
  the server: the registry's grouping is the client's
  (`registryRows.ts`), and no wire field changes.
- No migration, no server change. The `defects` and `cases` keyView
  baselines refresh with their diff images; the `report` and `runs`
  keyViews re-compare unchanged.
