# Step the entity id's muted prefix to the secondary tier on every fill that reaches it

## Why

THE MASTER'S BRIEF (verbatim, the dispatch of 2026-12-10):

"THE FINDING (P2; returned by the L21 sites change's code review:
`_work/briefs/code-review-fix-l21-muted-words-on-class-fills.prereview-glm54.md`,
its R1): TorEntityId's two-tone PREFIX reads muted on the Defects
picker's cursor row (`.rdl-cand.active`: the control's hover over the
overlay): 3.67:1 in dark, UNDER AA. A CHILD COMPONENT's own rule,
invisible to the muted-on-fill law's per-file scan (the scanner
change's design 9 blind set); the audit's R0-a already stepped
`.rdl-meta` on that very row.

Measure on the tip (both themes at 1440 and 390: the prefix's and the
id's colour on the Defects picker's cursor row, the hover row, a
selected row; the composite; where TorEntityId's own rule lives and who
else mounts it under a fill: the registry, the defects tab, the
report); read the law (design-system's L21 and its child-component
blind set) and rule: the fix in TorEntityId's own style (a step-up on
every ancestor fill it sits under, the G5 shape so the widened scan
reads it) or a grammar line. Write
`openspec/changes/fix-entity-id-prefix-on-fill/`: proposal, design (200
lines or fewer), tasks, spec deltas cut from the CURRENT main specs if
a ruling moves; the pins (the gate's sites list; an axe cell) and their
mutants; the zones (TorEntityId.vue's style block; the contrast gate's
sites list; no file shared with the changes in flight)."

THE LAW. L21, the muted-on-fill law (the design-system spec, "The
ratchet's known lists are empty…"; `web/tests/designLaw/scan.ts`'s
`L21`): `--color-text-muted` is licensed only on the four-step surface
ramp; on a fill (control-bg*, accent-bg-subtle, nav-item-bg-active*,
status -bg-subtle) text reads `--color-text-secondary`. A step-up is
the settled remedy for a word that must stay muted at rest: the plain
rule keeps the muted token and a more specific rule steps the word on
the filled state, in the G5 shape (the fill rule's whole last compound,
then the word's class).

THE BLIND SET. The scanner is per file: "A child component's own muted
text under a parent's fill is invisible (the arm is per file). A true
finding inside the blind set opens its grammar line the same way — a
spec change, never a list, never a waiver" (fix-l21-scanner-class-fills
design 9). This is that true finding.

THE MEASURE (design 0; the page at 1440 and 390 in both themes, the
pixel, axe, and the gate's own math, all agreeing to the hundredth;
records under `~/.tmp-ci/eid-spec-logs/`). The finding is larger than
its report: the prefix is muted on FIVE fills in THREE hosts and in the
primitive itself, and TWO of them fail AA —

- the Defects picker's cursor row: **3.67:1 dark** (light 4.74);
- the MATCH ROW of the same file, a fill AT REST: **4.42:1 light** at
  rest and **4.09:1** under the pointer (dark 5.72, 4.93) — text
  LIVING on a fill, the law's stronger class;
- the interactive chip's own hover fill, inside the primitive:
  **4.09:1 light** on the canvas surface, and 3.58 / 3.11 on the
  History base row (the tip's translucent fill over the selected
  band's hover wash): stepped alone, that row reads **3.86:1 dark**
  hovered and **3.46:1** pressed (round 2's finding; the chip keeps
  its own ground, design 1 R5);
- the Defects tab's rows and the detection policy's rows: 4.52 and
  4.98, over AA by a hair, muted on a fill against the law's letter.

The existing journey that scans this very panel REPORTS
`color-contrast` without gating it (`listbox-hosts-kind.e2e.ts`):
the dark red was printable and never gated.

## What Changes

- **The shape (design 1, R1): the root carries the prefix's ink; a
  fill steps the id through its root.** In `ui/TorEntityId.vue`'s
  style `.tor-eid` reads `--color-text-muted` (it read secondary: a
  dead value since the two-tone, every inner span painting itself) and
  `.tor-eid-pfx` declares no colour (it inherits the root's). At rest
  no pixel moves. A child's root carries its host's scope, so each
  host's fill rule is stepped IN THE HOST'S FILE by a G5-shaped
  step-up naming the id's root: `.rdl-cand.active .tor-eid`,
  `.rdl-primary .tor-eid` (`ResultDefectLinks.vue`);
  `.rdt-row:hover .tor-eid`, `.rdt-row:focus-visible .tor-eid`,
  `.rdt-row.sel .tor-eid` (`ResultDefectsTab.vue`); `.dp-row:hover
  .tor-eid` (`DetectionPolicyActiveTypes.vue`). The primitive's own
  fills pair their ink in the same rule (`.tor-eid-chip.tor-eid-btn`
  under `:hover` and `:active` name the secondary token) and keep the
  chip's own ground, so the pair is the same on every surface (design
  1, R5: stepped alone, the History base row's chip reads 3.86:1 dark
  hovered, 3.46:1 pressed).
- **Why not as the brief proposed (design 1):** a step-up in the
  PRIMITIVE naming its hosts is the first `ui/` → host dependency
  (DESIGN.md §2.1 "one direction of dependency", T2 "domain-free"; L5's
  principle); a step-up in the HOST reaching the inner span needs
  `:deep()`, a shape G5 refuses (the review's own R1). The ruled shape
  IS the G5 shape — in the fill's own file, where the scan reads it once
  G7 lands (today the finding sits in the blind set: the muted rule's file
  and the fills' files differ).
- **Two dead root colours dropped (design 1, R2):** `.rdl-cand-id`
  (secondary) and `.rdt-idc` (muted) set the id root's `color`; dead
  today (the spans paint themselves), live under the ruled shape, and
  decided by injection order at equal specificity. The primitive's tier
  is the primitive's alone; a corpus pin holds it (design 3, P5).
- **The disabled row (design 1, R3):** the `aria-disabled` option keeps
  the disabled grammar's exemption (the sites change's design 3, the
  linked mark): neither of the prefix's tiers reaches 4.5:1 at the
  row's 0.7 opacity.
- **The pins (design 3):** the contrast gate gains a sibling sites list
  (nine sites, eighteen measured pairs, new `control` and `pressed`
  fill kinds), the shape pin per step-up, the
  primitive's source law and the root-colour corpus walk; the
  primitive's spec gains the same source law; a NEW journey
  (`entityIdPrefixOnFill.e2e.ts`) gates axe over the picker's panel
  for `.tor-eid` nodes and measures the computed pair on the page.
- **The spec deltas (design 5):** `design-system` ADDED (the law for a
  child's word under a host's fill, by this first finding);
  `web-ui-shell` MODIFIED ("One entity id rendering": the on-fill
  sentence); `web-ui-defects`, `web-ui-reports`, `web-ui-settings`
  ADDED (one requirement per surface).
- **No token, no grammar line, no list, no waiver, no markup, no
  copy.** `brand.css`, `tokens.css`, `base.css`, `web/tests/designLaw/**`
  and `known/*.json` are untouched. Not breaking: at rest the pixels
  are identical on every surface (measured, design 0).

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: ADDED requirement "An entity id's prefix steps on
  every fill that reaches it".
- `web-ui-shell`: MODIFIED requirement "One entity id rendering" (the
  on-fill sentence and its scenario).
- `web-ui-defects`: ADDED requirement "The defect picker's id prefix
  steps on the cursor's row, and the match row's on its fill".
- `web-ui-reports`: ADDED requirement "The Defects tab's id prefix steps
  on the row's fills".
- `web-ui-settings`: ADDED requirement "The detection policy row's id
  prefix steps under the pointer".

## Impact

- **Code (by symbol; five style blocks and one doc comment, design 4):**
  `ui/TorEntityId.vue` (`.tor-eid`, `.tor-eid-pfx`,
  `.tor-eid-chip.tor-eid-btn:hover`, `.tor-eid-chip.tor-eid-btn:active`;
  the script doc comment that states the two-tone),
  `defects/ResultDefectLinks.vue` (`.rdl-cand-id`, two step-up lines),
  `report/ResultDefectsTab.vue` (`.rdt-idc`, three step-up lines),
  `settings/DetectionPolicyActiveTypes.vue` (one step-up line). Style
  blocks alone: no template, script or copy edit.
- **Tests (design 3):** `web/tests/statusContrast.spec.ts` (the sites
  list, a fill kind, the cells), `web/tests/ui/TorEntityId.spec.ts`
  (the primitive's source law), `web/tests/journey/
  entityIdPrefixOnFill.e2e.ts` (new: the axe cells). No law file, no
  fixture file.
- **THE ZONES (design 4):** the primitive (zone map S3), the two
  report-side hosts (S4, S6), the settings host (SETTINGS), the
  contrast gate (S1), the primitive's spec, the new journey file, the
  primitive's styleguide chapter. One change in flight shares one file:
  fix-compare-base-row-tint-contrast also zones
  `web/tests/statusContrast.spec.ts` (Z5); nothing else is shared, and
  the additions compose by construction (a sibling sites list, one
  additive FillKind member, one additive compositor; the standing lists'
  counts untouched, task 3.8). The master lands compare first; this
  change rebases on the landed tip.
- **THE ORDER:** this change lands after
  fix-compare-base-row-tint-contrast (the shared Z5), on its landed tip.
  The cross-file grammar line
  it makes readable is QUEUED as its own change with its wording
  (Deferred), never absorbed (A13, A14).

## Deferred

- **G7, the cross-file arm (the scanner's; QUEUED with its wording,
  design 6).** "A child component's muted word under a parent's fill:
  the arm reads a mounted component's root as carrying that
  component's own muted root rule; exempt when the parent's file
  declares a step-up of exactly two class-only compounds, the fill
  rule's last compound then the child's root class, at rest and on the
  hover and the keyboard-focus parts. Never a list, never a waiver."
- **The Attach verb's label on the cursor row (RETURNED, design 6):**
  3.23:1 in the dark theme (axe: `#b8c2c1` on `#5d6666`): `.tor-btn.ghost`
  paints `--color-control-bg` at rest (`base.css`) and stacks it on the
  row's hover fill; the label already reads secondary. The button
  family's (the design system's), not this zone's.
- **The picker's unparked cursor (RETURNED, design 6):** a fresh
  answer parks the cursor on the first row only when THAT row is
  pickable (`ResultDefectLinks.vue`, the `watch(options, …)` that
  parks the cursor, beside `pickable`); its comment says "the first
  pickable row". Behaviour, not contrast.
- **`nested-interactive` on the picker's panel (axe):** pre-existing
  (the Attach button inside `role="option"`), reported by the standing
  journey; the owner of that row's.
