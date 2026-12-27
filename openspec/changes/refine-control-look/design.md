# Design: refine-control-look

## The state today

Read on `main` `4dda5125` (`75526949` is its ancestor), one build, the seeded
journey world, 1440 and 390, both themes: 49 surfaces walked, 48 with a native
control (sign in has only a link). An ink's ratio counts every translucent fill
under it and every opacity above it.

### Fonts

The app's stacks are `--tor-font-ui` ('IBM Plex Sans', ui-sans-serif, system-ui,
sans-serif) and `--tor-font-mono` ('JetBrains Mono', ui-monospace, SFMono-Regular,
Menlo, monospace). `body` sets the first. A browser does not pass the page's font
to `button`, `input`, `select` and `textarea`: a control whose own rule has no
`font: inherit` gets the browser's 13.33px Arial. Ink has the same gap: such a
button prints pure black or white.

| Where | Kinds of control in Arial |
|---|---|
| Every page with the shell | the theme button (`.theme-toggle`) |
| Settings, Labels | `.iconbtn` (order, rename, reset), the two `.ghost.small` |
| Settings, General | `.tbtn` (order and remove a grouping tab) |
| Preferences | the segmented switches (theme, density, list views) |
| Test runs, Projects | `.refresh`, `.vt-btn` |
| Test cases, Defects | `.tmore-btn`, `.rl-refresh`, `.rl-iconbtn`, `.rp-iconbtn`, `.dtitle-rename` |
| Milestones | `.iconbtn`, `.menu-trigger` |
| Report, run compare | `.rp-iconbtn`, `.rp-search-tags`, `.mst-trigger`, `.ph-pager-btn`, `.cv-zen`, `.cv-swap` |
| Page headers | `.tor-page-header-more`, `.tmore-btn` |

### Live against off

| Control | Theme | Live ink, fill | Off ink, fill |
|---|---|---|---|
| Ghost button on the canvas ("Reset") | light | 5.94, `#d6dcdd` | 1.94, `#e0e5e6` |
| | dark | 7.11, `#2d3332` | 2.60, `#1c2222` |
| Select on the canvas | light | 5.94, `#d6dcdd` | 5.88, `#fafafc` |
| | dark | 7.11, `#2d3332` | 7.12, `#1c2222` |
| Compare chip | light | 6.86, `#e9ebeb` | 2.02, `#f3f5f5` |
| | dark | 5.82, `#384040` | 2.44, `#283131` |
| "Create space" | light, dark | | 3.13, 4.69 (no fill) |
| Icon button ("Move up", Labels) | light, dark | | 1.50, 1.82 |
| Tab without content | light, dark | | 2.31, 3.24 |

The light select's chevron reads 1.28:1. A live select in the dark theme has no
border: Naive's dark theme makes it transparent.

## Rulings

**R1. Native controls inherit.** `base.css`: `button, input, select, textarea`
take `font: inherit` and `color: inherit`, at element specificity, so every
class's own size and ink still win.

**R2. A live neutral control is the raised surface with its border.** The fill is
`--color-bg-raised` (`#fcfdfd` light, `#1b2424` dark), the border
`--color-border-default`.

- *How.* About 60 component sheets paint `var(--color-control-bg)` or
  `var(--tor-chip-bg)`. One rule gives both names the raised value ON the live
  control, so each sheet's own declaration resolves to it. No sheet is edited and
  no specificity is fought. The rule stands in `brand.css`, because the token
  lint lets `--tor-*` be set only there and in `tokens.css`.
- *Reach.* `button`, `input`, `select`, `textarea`, `.tor-btn`, Naive's
  `.n-base-selection` and `.n-input`, four boxes that paint a field's ground:
  `.torf-text`, `.rs-search`, `label.mode`, `.rxf-hl` (`RegexField`'s backdrop
  under its transparent textarea), and `a.ghost` (sign in's "Continue as
  anonymous", a house button that is a link). Not when disabled, by the
  attribute, by `aria-disabled="true"` or by Naive's own disabled class. A field,
  chip or card whose own sheet paints a page surface keeps it.
- *Inside a live control* a count or badge keeps a grey capsule: direct children
  get `--color-control-bg-hover` for both names. Without this the counts in the
  compare chips and in the Defects head lose their capsule.
- *Under the pointer* `--tor-chip-bg` inherits again on a live `button`. Ten hover
  rules on bare buttons (`.stage-head`, `.pat-toggle`, `.meta-head` and others)
  paint that name as their wash; with the raised value the wash is `#fcfdfd` on
  `#f6f8f8` and the hover is gone. No hover rule paints `--color-control-bg`.
- *Order.* The children's rule, then the control's own, then the pointer's: a
  field inside a framed box keeps the raised value.
- *The ink stays as each control sets it*, secondary or primary. On the raised
  fill secondary reads 8.08 light and 8.70 dark. UX19 asks for primary; that
  means editing every sheet for a step nobody needs in order to read. See Q1.
- *No new token.* The review proposed `--tor-control-quiet-bg` with the owner's
  approval, "if an existing surface token can carry it, use that". One can.

**R3. Off has two forms, and a chosen control keeps its fill.** Shared rules on
`:disabled`.

- *Where.* Both rules, and the chosen one below, stand in `brand.css` beside R2's.
  L21's collector (`l21GlobalFillRules`) reads the fills of `base.css` and splits
  a selector at every comma, so a `:not()` list there makes `.fact` and `.mini`
  fills and reds the law on four sites in three files that did not change.
- *Solid*, the default: the grey control fill, a transparent border, secondary
  ink, no opacity. A disabled primary button takes this form too: teal at half
  strength is still teal.
- *Dimmed*, for a control without a box of its own and for a count chip:
  secondary ink at opacity 0.75. A grey box would make these louder off than on,
  and a zero count must dim whole, its coloured badge included (web-ui-defects,
  "a whole-set 0 dims with its disabled chip"). The list: `[role='tab']`,
  `[role='menuitem']`, `[role='option']`, `.lks-typebtn`, `.lt-typebtn`,
  `.mremove`, `.s-open`, `.iconbtn`, `.rp-iconbtn`, `.lt-iconbtn`, `.lks-iconbtn`,
  `.tbtn`, `.info-pager-btn`, `.tor-pane-header-verb`, `.tor-copy`, `.mini`,
  `.seg`, `.msw-btn`, `.menu-item`, `.rp-menu-item`, `.tabs-more-item`, `.fact`,
  `.chipbtn`, `.cfb-chip`, `.rp-sbtn`, `.action.quiet`, `.vp-quiet`.
- *Chosen and off.* A disabled control that is pressed or checked
  (`aria-pressed="true"`, `aria-checked="true"`, or the sheets' `.on`) keeps its
  own fill and border, with secondary ink and no opacity, listed above or not. The
  solid form would paint the chosen tier of a detector like its neighbours, and
  the dimmed form reads 2.78 light on the chosen mode of a setting the reader may
  not edit (`InheritableSetting`). A count chip is the exception: it dims whole.
- *A dimmed control's parts* (`.fk`, `.fv`, `.tab-icon`, `.rp-pane-tab-icon`) take
  its ink and no opacity of their own. The Defects overview's facts dim their
  parts today; both together read about 2.1 light and 2.8 dark.
- *A control missing from the list* gets a grey box: louder than needed, never
  mistaken for live. That is why the dimmed form is the list and not the default.
- *The two floors are the house's own.* WCAG exempts inactive components from both
  1.4.3 (Contrast, Minimum) and 1.4.11 (Non-text Contrast), and so does L21. The
  figures are borrowed: 4.5:1 is 1.4.3's for text, 3:1 is 1.4.11's for components.
  A live select's chevron owes 1.4.11's 3:1 itself. The live border does not reach
  3:1 (1.26 light) and claims no clause: it is today's border token.
- *Why secondary and not muted ink.* Muted on the grey fill reads 4.42 on the
  light canvas and 4.24 on the dark overlay, under AA.
- *Specificity.* The rules must beat the scoped `:disabled` rules, the strongest
  at (0,5,0) (`RegistryLane`'s head verb under the pointer) and (0,4,1) (the date
  fields of `DismissSuggestionAsk` and `MuteDefectCases`, which a tie would lose
  to, since component styles load later). `:disabled` written four times gives
  (0,5,1). `.tor-row-on` is the precedent for a repeated selector.
- *Left alone.* Checkboxes and radios; the inner fields of Naive's select and input
  (`.n-base-selection-input`, `.n-input__input-el`), whose box paints for them;
  `.tor-input` and `.det-input`, whose off
  form is ruled as read-only text (7.72 light, 9.59 dark, no border); every
  `aria-disabled` element, among them the picker's linked row, whose 0.7 is
  ruled in web-ui-defects.

**R4. Naive's select follows.** In `App.vue`'s overrides, for the select's inner
selection: the border is `--color-border-default` in both themes, the disabled
fill `--color-control-bg`, the chevron, the disabled text and the disabled
placeholder `--color-text-secondary`. `base.css` clears the border of a disabled
one, which Naive cannot do by theme. The chevron reads 8.08 and 8.70.

**R5. The two Labels buttons** ("Reload the registry", "Confirm" in
`LabelKindRegistry`) take `tor-btn ghost small`, and the sheet's own
`.ghost.small` rule goes. The button-vocabulary gate let them pass because that
rule exists, though it sets only a size. The icon-only one also gets an
accessible name equal to its title.

**R6. Grey keeps four other meanings**, and none of them is a live control:

- pressed or selected (the accent fills, unchanged);
- the trough of a segmented control, which holds its segments;
- a static chip: "None" beside "Group by" is a `span` that states "off". The
  review lists it as evidence. It is not a control and stays grey;
- the pointer: hover keeps its wash, which is the present ruling ("A ghost verb's
  hover keeps the family's margin on any ground").

## The numbers after

From the prototype: the rules above injected into the same build and the same 49
surfaces walked again. The lane measures the real build.

| Pair | Light | Dark |
|---|---|---|
| Live: secondary ink on raised | 8.08 | 8.70 |
| Off, solid: secondary on grey over canvas | 5.94 | 7.07 |
| over primary | 6.56 | 6.48 |
| over raised | 6.88 | 5.83 |
| over overlay | 6.91 | 5.26 |
| Off, dimmed at 0.75, measured on the real build, digits included | 3.18 ("Closed 0") | 4.03 (`.msw-btn`) |
| Off and chosen: the lowest reading | 4.95 (`.seg`) | 4.76 (`.cv-mode-btn`) |
| Live fill against off fill, canvas | 1.36 | 1.23 |
| the same on raised | 1.17 | 1.49 |
| Border on canvas, live only | 1.26 | 2.05 |
| Count inside a live control: secondary on its capsule | 6.33 | 5.01 |

Readings in Arial: 624 before, 0 after. Disabled readings under 3:1: 113 of 132
before, 0 after.

The dimmed figures here, in R3 and at M14 were read at opacity 0.7, before the
review rounds raised it to 0.75. The lowest the re-checks read at 0.75 is 3.17
light, the zero digit of "Closed 0".

Fill and border together carry the difference, so it does not hang on one faint
step: 1.17 for the light fill on a raised pane is small, and there the border is
what a reader sees.

## What each cell pins

U is `web/tests/controlLook.spec.ts` (new, over the sources), J is
`web/tests/journey/control-look.e2e.ts` (new, computed styles in the browser).
J runs at 1440 and 390 in both themes unless it says otherwise.

| Cell | Pins | Mutant that reds it |
|---|---|---|
| J1 | on every Settings section, Preferences section and styleguide section at 1440, no visible native control computes to a family outside the two stacks, or to an `outset` border; the icon editor's "Save icon", a mark picked, is the house primary button without an `outset` border, and the file picker's own button beside it takes the app's font and a solid border | M1: R1's rule dropped; M2: a Labels button back to `ghost small`; M18: its `primary` dropped; M24: the picker's `::file-selector-button` rule dropped |
| J2 | live "Show hidden", "CSV", the project select and a text field: fill equal to `--color-bg-raised`, border equal to `--color-border-default` | M3: R2's binding dropped; M4: the select's border override dropped (dark reds) |
| J3 | "Create space" with an empty name, "Reset" in Defaults, a disabled select: the grey fill, no visible border, no opacity, ink at 4.5:1 or more; "Create space" with a name rests on `--color-bg-raised` with its border | M5: the solid rule dropped; M6: the select's disabled fill dropped (light reds, `#fafafc`); M19: the sheet's `.btn:not(.ghost)` fill dropped |
| J4 | "Move up" on the first label kind, a tab without content, a zero compare chip: ink at 3:1 or more, dimmer than the live neighbour, no added box; the digit of "Closed 0", of "Skipped 0" (Test cases, case compare) and of the zero compare chip at 3:1 or more | M7: the dimmed rule dropped (1.50); M8: `.cfb-chip` off the list; M20: the dimmed opacity back at 0.7 (2.89 light) |
| J5 | a count in a live compare chip has a fill that differs from its chip's | M9: the children's binding dropped |
| J6 | a bare button whose hover wash is `--tor-chip-bg` (the signature tab's `.pat-toggle`): under the pointer its fill is the grey control fill | M13: the pointer's rule dropped (`#fcfdfd` light) |
| J7 | a segmented setting with every segment disabled: the chosen one keeps its accent fill, its ink at 4.5:1 or more | M14: the chosen rule dropped (2.78 light) |
| J8 | a defect's pattern field (`RegexField`) and sign in's "Continue as anonymous": J2's fill and border | M15: `.rxf-hl` or `a.ghost` out of the reach |
| J9 | a disabled fact on the Defects overview: its word and its number at 3:1 or more | M16: the parts' rule dropped |
| J10 | at 1200, the chosen side of run compare's Base/Current keeps an accent fill, the other side is raised, its word at 4.5:1 or more | M17: `.dr-tab.on` back on `--color-bg-primary` |
| J11 | the compare filter's `/` hint is painted (read from pixels, not the DOM) at run compare, defect compare, `compare/cases` and `compare/runs` | M21: `z-index` dropped from `.cfb-slash` |
| J12 | a virtual project's "Edit" with another row open, and its "Cancel" while saving: dimmed to 0.75, no added fill or border | M22: `.vp-quiet` off the dimmed list |
| J13 | the description editor's "Cancel" while saving: dimmed to 0.75, no added fill or border | M23: `.action.quiet` off the dimmed list |
| U1 | the disabled rules' specificity is above every scoped `:disabled` rule in the corpus, computed from the sources | M10: `:disabled` written three times |
| U2 | every native button with a `disabled` binding in a template and no box at rest (no border, and no fill or a page surface's own) is on the dimmed list, or is one of the two named below | M11: a class taken off the list |
| U3 | the token pairs of "The numbers after", computed by the contrast gate's own reader, on the four surfaces in both themes | M12: muted ink in the solid rule |

U2's two exceptions: the "Load more" buttons of `CaseChangelogPanel` and
`CaseCommentsPanel` are a bare `.ghost`, a class other sheets draw with a box.
They show a grey box while they load. Accepted.

## Cells that move

- `statusContrast.spec.ts`, the Attach verb's site (`V1`): a stack of two washes
  becomes one opaque ground, the raised surface: 16.38 light, 13.50 dark.
- `entityIdPrefixOnFill.e2e.ts`: legs (a) and (g) read that pair at rest, and (g)
  pins "Show archived" at rest: `#d6dcdd` and `#2d3332` become `#fcfdfd` and
  `#1b2424`. Its hovered pins stay.
- `auditFixCluster2.spec.ts` and `buttonLaw.spec.ts` read tokens and rule text
  that do not change. They must stay green unedited.
- L21 and L22 stay green unedited, with no waiver, because the off rules stand in
  `brand.css` (R3, "Where").

## Zone

| File | What | Shared with |
|---|---|---|
| `web/src/styles/base.css` | R1, the disabled select's border | `improve-web-performance` task 2.6 (the live dot); `fix-touch-floors` after |
| `web/src/styles/brand.css` | R2, R3 | none |
| `web/src/App.vue` | R4, the theme overrides only | none now |
| `web/src/components/settings/LabelKindRegistry.vue` | R5 | none |
| `DESIGN.md` | a "Control looks" section after "Color semantics" | `simplify-phone-lists` ("Page anatomy") |
| `web/tests/controlLook.spec.ts`, `web/tests/journey/control-look.e2e.ts` | new | none |
| `web/tests/statusContrast.spec.ts`, `web/tests/journey/entityIdPrefixOnFill.e2e.ts` | the pins above | none |
| `web/STYLEGUIDE.md` | one line: which look means what | none |
| visual baselines | re-shot | `simplify-phone-lists` (`TorPageHeader`, four) |
| `web/src/components/defects/compare/CompareFilterBar.vue` | the `/` hint over its field (review round 1) | none |
| `web/src/components/report/compare/DualReport.vue` | the chosen tab's accent | none |
| `web/src/components/settings/SpacesSection.vue`, `VirtualProjectsSection.vue` | the live fill, `.vp-quiet` | none |
| `web/src/components/settings/SpaceIconEditor.vue` | "Save icon" is the house button | none |

Order: `fix-attachment-viewer-ux` has landed. This change starts after
`simplify-phone-lists` lands, for the four shared baselines and `DESIGN.md`. With
`improve-web-performance` it shares `base.css` in rules far apart: whichever
lands second rebases. `fix-touch-floors` comes after this one.

## Size

Not the small class. It meets the second half of A20 (no migration, route, field,
permission or format change, no new screen or control). It fails the count: ten
files above, five in this folder, and the baselines on top: up to 18 key views,
and in the styleguide the four shots each of Motion, TorDetailHeader, TorLoadMore,
TorPageHeader, TorPopover, TorSection and TorListRow (its "Hide" verb). So the
spec review comes first and
another lane implements.

No split. The rules hold one law together: with R2 alone a disabled field with its
own opacity stays unreadable, with R3 alone live and off are the same grey, and
each part would re-shoot the same baselines.

## Evidence

The full form (A18). The before shots are at `4dda5125` in
`~/.tmp-ci/controllook-spec-logs/shots/before2/`, their sums in
`before-shots.sha256`: Test runs, Settings (General, Labels, Spaces), run compare,
a defect and Preferences (Appearance), at 1440 and 390 in both themes, 28 shots.
The recipe is `tools/walk.mjs` beside them. The readings are `before2.json` and
`after.json`, the prototype is `tools/proto.css`. The lane shoots both sides again
with its own J cells, before the assertions, at the base it starts from.

How the baselines are read: up to 46 files. The lane's handoff lists each one that
moved with its view, its theme and tier, and its cause by ruling (R1 to R5); a
moved shot without a cause, or a cause outside R1 to R5, is a defect. The reviewer
opens every pair that differs (A18), light and dark side by side, and reads the
ratios from J2 to J9, not from the pixels.

## Returned, not this change

- Links drawn as grey chips (`.dchip`, `.bchip`, the defect's match row): a link
  is not a control in R2's reach, and the match row's ratios are ruled on grey.
  For `refine-shell-and-tables`.
- The advisor's page surface (page content on `--color-bg-primary`): every page
  moves. It needs its own word.
- The sheets' own `:disabled` rules are now without effect on opacity. Removing
  them touches about 60 files: a refactor of its own.

## Open questions

- **Q1.** Primary ink on live controls, as UX19 words it? Recommended: no, for the
  reason in R2. If yes, `.tor-btn.ghost` can take it here in one line, and the
  other sheets would differ from it until each is edited.
- **Q2.** `.n-input` is in R2's reach for the one `NAutoComplete`. The walk did not
  meet it: the lane measures it.
