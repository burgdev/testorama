# Design: fix-registry-row-name-mismatch

Basis: the master's brief (the proposal's Why), the main specs named
below, and a dry run on the tip `14bd724e` in a clone
(`$HOME/.tmp-ci/rrn-spec`, branch `rrn-spec`; `web/node_modules` a
symlink to the worktree's). A private build by the recipe's own steps
(`_web-build-steps` and the journey serve by hand, the install left
out), the scratch port 8954, a clean seed, stopped by the recorded
pid; Chromium 156.0.8078.4, Playwright 1.64.1, axe-core 4.14.1,
vitest 4.1.12. The fix and its pins were PROTOTYPED in the working
tree, measured under fifteen mutants and RESTORED: the checksums of
`RegistryRow.vue` (`0498ca25…`), `RegistryLane.vue` (`fbc3dfac…`) and
`defectsPolish.spec.ts` (`7367cae8…`) read before and after, equal;
the tree moved to `dd248d44` meanwhile (the quick rail's and the L21
sites' landings, ledger beats): every file this change names or
measured reads the same blob at both revisions;
the prototype lives under `$HOME/.tmp-ci/rrn-spec-logs/proto-fix/`,
never committed (A4: the implementer writes the product by this spec).
The raw tables are `evidence.md`; the logs live under
`$HOME/.tmp-ci/rrn-spec-logs/`.

## 1. The finding, by symbol

`RegistryRow.vue`, the list anatomy: the root `<TorListRow role="treeitem"
:aria-label="rowAria">`; `rowAria` joins the id chip, the state word,
the count and the title with commas; the `#id` slot renders `.idc` and
`.kind`, the `#meta` slot `.facts` (`max-height: 1.3em; overflow:
hidden`: one line of whole facts, the rest clipped; `.f-cat` and
`.f-cases` drop by container query at 520 and 420), the `#title` slot
`.dname`, the `.ovr` chip and `<button class="dopen" :aria-label=
"rowAria">`; the status slot holds the bulk `<label><input class=
"checkbox" :aria-label="Select …">` and the glyph's clipped `.glabel`.
`TorListRow.vue`: `labelledby` (the recipe's parts, `actions` out) is
bound on the root as `aria-labelledby`; `web/styleguide/TorListRow.md`
says "The host may pass its own `aria-label`". NAME COMPUTATION (the
accessibility tree's law, and axe's): `aria-labelledby` outranks
`aria-label`; so the treeitem's name is the PARTS' content: the status
part (the checkbox's label, the glyph's word), the id part, the meta
part, the counts part, the title part (the title, then the open
verb's label: the dead `rowAria` read once more).
`RegistryLane.vue`: the group row is a `TorListRow role="treeitem"`
with no explicit name: its name is its content (the toggle's label,
the count). `defectsPolish.spec.ts`, M10: the cell asserts
`row.attributes('aria-label')`, the dead attribute: green on the tip.
`a11y-known.json`: `key-defects-dark` waives `li[data-row-id` (owner
S4); `a11y.vis.ts`'s `key-defects-dark` scans the registry at 1440
dark, and its last cell fails a stale entry.

## 2. The measurement

THE NAME on the tip (Chromium, over CDP; `evidence.md` 1): a
suggestion row 25 words ("Select AssertionError: attempt one fails
Suggested SUG-CW4TR42 fingerprint suggestion Suggested ·1× ·seen 14m
ago AssertionError: attempt one fails SUG-CW4TR42, Suggested, 1×,
AssertionError: attempt one fails"); a defect 35; a dismissed
suggestion 45; a mute 10 or 15; a group head "Suggested 5 defects".

THE RULE (`label-content-name-mismatch`, serious; `evidence.md` 2).
Its reader, read from axe 4.14.1's source and confirmed in the page:
(a) it MATCHES an element with a widget role named from content that
carries an aria-label or an aria-labelledby (a row named by content
alone is not read); (b) its visible text concatenates the descendant
TEXT nodes whose parent is visible (no separator; a `::before` dot is
not text), and an element is not visible when clipped by an
`overflow` ancestor's box or scrolled out of the window; (c) both
strings are tokenized (NFKD; every punctuation or symbol run to a
space; `Intl.Segmenter` words) and the rule fires unless the visible
tokens are a CONTIGUOUS run of the name's.

| Cell (both themes read the same) | On the tip |
|---|---|
| 1440×900, flat | 9 violations: every row in the lane's box (8 suggestions, the defect); the 2 rows below the fold not read |
| 1440, every row in view (a 2600px viewport; the 560px lane) | 11 of 11 |
| 1440×900, grouped by status | 9: 8 rows and the Suggested head; 1 "pass" is an artefact: that row's chips alone are inside the box, its facts and title clipped |
| 390×844: flat / grouped / select mode | 9 / 8 / 6 (the box's count); 11 of 11 in view |
| the enriched registry, every row in view (13 rows: 2 mutes, 4 defects in four states, 5 live and 2 dismissed suggestions) | 13 of 13 at both tiers; under grouping all 7 heads fire |
| the journey cell's world on the tip binary (the clean seed + 1 dismissed suggestion + 1 manual mute) | 12 flat, 16 grouped, in all four theme × tier cells |

THREE GLUES in every row: the id chip against the kind chip, the
chips against the facts, the facts against the title (the line break
is no text node); in a head: the label against the count. TWO
CLIPS: at 390 the seen lead of every suggestion row (the kind chip
takes the room); at 1440 a mute's long reason. The clipped fact is in
the name and not in the rule's visible text, between the visible
facts and the title: no order of a name that carries it can hold.

## 3. The ruling, and its basis

- **R1, THE SOURCE.** The treeitem is named by the row's own text
  parts through `aria-labelledby`, in DOM order: the id chip, the kind
  chip, the facts, the title, the override or fallback chip, each that
  renders; no `aria-label`. The status part stays out: the bulk
  checkbox is a control (the primitive's own law: `actions` stays out
  of the name, "a verb is not a fact"), and the glyph's state word is
  the facts' first word (web-ui-defects, "Type floors and case laws":
  state, count and last-seen always render). The host's binding
  replaces the primitive's on the root (Vue's fallthrough merge;
  measured by a scratch mount: a host's `aria-labelledby` wins, a
  host's `aria-label` alone leaves the parts list on the root). The
  counts part (the sparkline) stays out of the name: it contributes no
  visible text, and the spark's own image name (`sparkAria`) stands for
  the spark alone, as the open verb's name stands for the verb.
- **R2, THE TOKENS.** A whitespace text node follows each name part,
  so the visible text tokenizes as the name reads. BASIS:
  `web-ui-shell` "The nav badge's defect lanes clear AA on every nav
  surface": "the row renders one plain space between the label and the
  badge cluster … so the visible text tokenizes separately".
  No separator is needed between the facts: the rule compares axe's own
  `accessibleText` (the targets joined with a space, one target's text
  nodes concatenated without one) with its reader, so a seam inside one
  part glues on both sides alike and only the seams between parts are
  asymmetric.
- **R3, THE CLIPPED FACTS.** A fact the one-line box clips is
  `aria-hidden` (out of the name, as it is out of sight); back inside,
  it loses the mark; MEASURED (a ResizeObserver on the box and its
  children; a facts change re-measures). BASIS: `useNameFit`'s
  docblock ("the point where names stop fitting depends on the
  CONTENT … and on the HOST width, not the viewport. A container query
  cannot see its own content's width"); M7's law stands (a fact leaves
  whole; the full set rides the tooltip).
- **R4, THE HEAD.** The group row keeps its name from content (the
  count is in it: "The registry tree ARIA structure") and gains the
  one whitespace after its toggle.
- **R5, THE VERB.** `rowAria` stays the open verb's name: the verb
  has no visible text, so the law does not read it, and j/k speaks it.
- **THE RATCHET.** `a11y-known.json`'s registry entry is deleted by
  this change (design-system §8.1: "the owning zone lane deletes its
  entry when it fixes the finding"; the shrink-only cell reds a stale
  one).

REJECTED, with the measurement (design 9 of the proposal): content
naming (the labels are the content); the parts list minus the status
part (the verb's label stays in the title part; the junctions glue);
a recomputed `aria-label` (no width-robust order once facts drop or
clip between the visible facts and the title: at 1440 the category is
in the visible text before the title, at 390 it is not).

## 4. The pins, and the mutants that red them

UNIT (jsdom computes no name: the pins read the structure the name is
computed from; the tokenizer is axe's in the file's words).

| Pin | File | What it holds |
|---|---|---|
| U1 THE SOURCE ×4 kinds (suggestion, defect, a defect with the override chip, a named mute) | `registryRowName.spec.ts` | the treeitem's `aria-labelledby` names exactly the rendered parts in DOM order; no `aria-label` |
| U2 THE TOKENS ×4 | the same | for each adjacent pair of name parts, the words at the seam do not merge once the DOM's own separators are counted (whitespace inside an empty part of the primitive counts for nothing: axe reads that box as hidden) |
| U3 NO CONTROL IN THE NAME | the same | no name part contains a button, an input or a named element; the checkbox keeps "Select <title>", the verb its compact name; the first part is the id chip |
| U4 THE OPEN VERB | the same | the verb's name and tooltip unchanged |
| U5 THE CLIPPED FACTS ×2 | the same | geometry written per element: the wrapped facts `aria-hidden`, the first line not; a resize re-measures both ways; a facts change re-measures with the observer silent |
| U6 NO OBSERVER | the same | with no ResizeObserver nothing is hidden and nothing throws (green on the tip: the clean side) |
| U7 THE M10 CELL, re-pinned | `defectsPolish.spec.ts` | the refs' texts in order for the suggestion and its defect twin; the verb's comma form (was the treeitem's attribute) |
| U8 THE GROUP HEAD | the same, a new cell | the head's label and count do not glue (`?group_by=status`, the route mock's query made per-cell) |

| Mutant | Reds |
|---|---|
| M1 the labelledby binding dropped (the parts list returns) | U1 ×4, U3, U7 |
| M2 the aria-label restored under it (a dead attribute) | U1 ×4, U7 alone: the computed tier stays green (cM2) |
| M3a / M3b / M3c the separator after the kind chip / the facts / the id chip removed | U2 (suggestion) / U2 ×4 / U2 (suggestion) |
| M4 the checkbox's label made a name part | U3, U1 ×3, U7 |
| M5 the measure never hides | U5 ×2 |
| M6 the measure hides every fact | U5 ×2, U6 |
| M7 the head's whitespace removed | U8 |
| M8 the refs reordered (the title before the facts) | U1 ×4, U2 ×4, U7 |
| M9 the separator after the title removed | U2 (the override row) |

COMPUTED (`registry-row-name.e2e.ts`, a real build): P-A the rule
reads zero over the registry's tree and passes at least one node per
treeitem (never silence); P-B every treeitem's Chromium name equals
the row's visible parts token for token, built from the page (never
hand-typed), starts with no "Select" and does not contain the verb's
name; P-C the verb's compact name. Eight cells: both themes × 1440 /
390 with touch × flat / grouped (the collapsed heads opened).

| Mutant (a rebuild, a clean seed, the journey run) | Reds |
|---|---|
| cM1 the labelledby binding dropped | 8 cells at P-B; P-A GREEN (with the separators in place the visible text is contained: the rule reads containment, never pollution) |
| cM5 the measure never hides | 8 cells at P-A (at 1440 through the cell's mute and its dismissed suggestion; at 390 through every suggestion row) |
| cM7 the head's whitespace removed | the 4 grouped cells at P-A; the flat cells green |
| cM2 the aria-label restored | 8 cells GREEN: the unit pin alone sees it |

## 5. Hazards, each closed

- **H1 the fallthrough.** Vue merges a fallthrough `aria-labelledby`
  over the root's own binding (the scratch mount, `evidence.md` 3);
  U1 reads the root's attribute, so a Vue change reds the unit tier.
- **H2 the whitespace and the layout.** Whitespace-only text inside a
  flex container renders nothing (flexbox: no anonymous item), at the
  compact clamp too (the title part stays a flex container). The UI
  verification is the pair evidence: before and after pixel-equal, both
  themes at 1440 and 390, flat and grouped; a differing pixel returns
  the change.
- **H3 the measure's timing.** Both watchers flush post (the DOM is
  current); the observer watches the box and its children (a font
  landing moves the children); no observer, nothing hidden (U6).
- **H4 the measure over-reaching** (a visible fact hidden): the rule
  reds (a visible word out of the name) and M6 reds U5.
- **H5 the partial reader.** The cell grows the viewport until the
  lane's scroll gap is 0 (polled: "A journey waits on a stable fact")
  and counts the rule's passes.
- **H6 the shared server.** The cell's world (one dismissed
  suggestion, one manual mute) is created in `beforeAll` and removed
  in `afterAll` (measured after the runs: 0 mutes, 0 dismissed). The
  mute create answers a LIST (`{"data":[{…}]}`).
- **H7 the ids.** `useId()` per row instance, as the primitive's own
  `partId`; a row re-rendered keeps its instance.
- **H8 the times.** Relative times in the M10 cell are matched by
  shape, never typed.

## 6. The zones

| Zone | File | The hunk |
|---|---|---|
| Z1 | `web/src/components/defects/RegistryRow.vue` | `rowLabelledby`, `partId`, `measureClipped` and its watchers; the template's ids, separators and `aria-hidden`; the docblock |
| Z2 | `web/src/components/defects/RegistryLane.vue` | the group row's title slot: one text node (the style block byte-identical) |
| Z3 | `web/tests/registryRowName.spec.ts` | new |
| Z4 | `web/tests/defectsPolish.spec.ts` | the M10 cell; one group cell; the route mock's query |
| Z5 | `web/tests/journey/registry-row-name.e2e.ts` | new |
| Z6 | `web/tests/designLaw/a11y-known.json` | the `key-defects-dark` entry deleted |
| Z7 | `web/styleguide/TorListRow.md` | one sentence |

UNTOUCHED: `ui/TorListRow.vue`, `web/tests/visual/a11y.vis.ts`,
`web/STYLEGUIDE.md`, `web/styleguide/audit.md`, `RegistryLane.vue`'s
style block, `openspec/specs/design-system/spec.md` (the L21 scanner's
delta lands there; no law of it moves here). THE CHANGES IN FLIGHT at
`dd248d44` name no file above: the L21 sites (landed, in their check)
held eight style blocks (`MilestoneSourcesCard`, `DashboardTabs`,
`ResultDefectLinks`, `MilestoneCombobox`, `ResultDefectsTab`,
`ParamVariantTable`, `CompareModeView`, `TestRunReportView`) and their
spec files: `RegistryRow.vue` is not among them (checked against both
designs); the L21 scanner (in implementation) holds `designLaw/scan.ts`,
`designSystemLaw.fixtures.spec.ts`, `statusContrast.spec.ts`,
`STYLEGUIDE.md`, `audit.md`; the quick rail LANDED (`d4cb512a`) and its
cell READS `RegistryLane.vue`'s style block: this change moves no byte
of it. SHARED BY ORDER, never at once: the main `web-ui-defects` spec
at the archives (the L21 sites' delta ADDS another requirement there).

## 7. The delta and the docs (ruled for the review)

`specs/web-ui-defects/spec.md`: ADDED "The registry row's name is its
visible text" (six scenarios); MODIFIED "Registry polish (the Opus
sweep's M10 + m1-m11 wave)", cut from the main spec at `14bd724e`:
M10's last sentence and its scenario's two names, every other word as
it stands. `design-system`: NO delta (the primitive is not touched;
its contract is corrected in its chapter, Z7). Docs: Z7's sentence
("The host that names the row itself passes its own `aria-labelledby`;
it replaces the parts list. An `aria-label` cannot: the parts list
outranks it. A host whose parts hold a control names the row itself,
and keeps the visible text tokenizing as the name reads.").

## 8. Review tiers

The spec's review at opus (round 1; re-checks on sonnet, A6); the code
review at sonnet (product code in two components; by mutation, A9: M1,
M4, cM1 by hand); the UI verification at the flash tier (the pairs of
H2, both themes, 1440 and 390, flat and grouped: the change paints
nothing) and the opus UI review only if a pair differs (rule 8). One
fix round to the same implementer (A7).

## 9. Found on the way, returned (not absorbed)

- **F-1 the primitive's contract.** A host's `aria-label` is dead
  under the parts list; the chapter is corrected here (Z7). Making the
  primitive honour a host's name (withhold the parts list when the
  host passes one) is a `ui/` change with its own pin: QUEUED with
  that wording. No host passes an `aria-label` to a `TorListRow` root
  today (read).
- **F-2 the pollution class outside this rule.** A `TorListRow` row
  named by content whose first part holds a control: Milestones at 390
  reads "Readiness census for Release 1.3 Release 1.3 …" (its census
  checkbox first). Not this rule's (measured: zero violations on Test
  runs, Cases and Milestones at both tiers): QUEUED, a sweep of every
  host whose row holds a control, with F-1's primitive as its home.
- **F-3 the table anatomy** (1024 and up with the Table view): no
  treeitem; its title button has no name of its own (its text). Not
  read by this rule; recorded.
- **F-4 the override chip** is pinned at the unit tier alone: the
  journey seed ships no defect with a match source. Recorded.
- **F-5 the empty-message titles** ("Failed result with no message ·
  CASE-…"): under the name's law as any title; nothing to rule.

## 10. What the brief was silent on, ruled here (for the review)

- THE CLIPPED FACTS (R3): the brief named "the name's source"; the
  390 measurement showed the source alone leaves every suggestion row
  red there. Ruled into the change, measured.
- THE GROUP HEADS (R4): the record says "the group rows carry their
  count": true of the content, false of the rule (the label and the
  count glue). Ruled in: one text node.
- THE JOURNEY'S HOME: a new file (the registry's look journey is
  another surface's; a new file is a clean zone).
- THE CELL's WORLD: one dismissed suggestion and one manual mute
  through the API, removed at the end (the kinds the seed lacks).
- THE PROTOTYPE is evidence, never the implementation: the implementer
  writes the product by this spec (A4); the patch is named in
  `evidence.md` for the reading, not for the landing.
