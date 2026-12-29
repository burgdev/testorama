## MODIFIED Requirements

### Requirement: Type floors and case laws (FX-4)
The defect view surfaces SHALL obey the recorded type rulings on every
surface under `web/src/components/defects/**` and
`web/src/views/Defect*`: no UPPERCASE small caps anywhere (R12),
section heads and field-label heads in sentence case at
`--tor-text-sm` 600 with no letter-spacing (a table's column heads take
the app's one form instead, `--tor-text-xs` 500: design-system, "A column
head has one form"), and content text never
below the 12px floor (`--tor-text-min`; RECORDED USER RULING
2026-11-09: "For some text 11px might be okay, e.g. small subtitle
with id or so. All relevant text should be min 12") — inside
`.tor-type-v1`, where `--tor-text-2xs` dips to 11px, ONLY ids and
auxiliary chips (id chips, source/marks, keycaps, attribution meta,
carets, role connectors) keep 2xs; every content use (state words,
action labels, values, guidance, reading text, diff marks) reads
`--tor-text-min`. The registry (`web/src/views/DefectsView.vue` and the
defect detail in its right pane and sheet) SHALL NOT carry `.tor-type-v1`
(openspec unify-defects-runs-anatomy, Q1, PENDING THE OWNER'S WORD): it
reads the app scale, where `--tor-text-2xs` equals `--tor-text-min`, and
no rule under `web/src/components/defects/**` or in
`web/src/views/DefectsView.vue` SHALL render text under 12px at any tier. Visible copy SHALL NOT contain em-dashes (period or
colon instead). The per-use ledger of `web/tests/defectsFloorsFx.spec.ts` (the
ux-overhaul lane E precedent) reduces, for the registry, to the floor:
no content rule under `--tor-text-min`.

#### Scenario: no uppercase small caps
- **WHEN** the defect view surfaces render (registry, detail, tabs,
  dialogs, compare, pattern editor, cheat sheet)
- **THEN** no stylesheet under the zone declares
  `text-transform: uppercase` — heads read sentence case at
  `--tor-text-sm` 600 (the ? sheet's section heads, the Test cases
  tab's head, the pattern editor's Browser preview head, the server
  check head, the compare picker's Base/Current field labels, the
  composer's Sections legend, the compare view's Base label), and the
  split mark chip reads plain "split"

#### Scenario: content never under the floor
- **WHEN** a state word (failed, muted, confirm, Open/Suggested), an
  action label (Edit pattern (e), Link, the registry row verb), a
  value (run duration, occurrence case count), guidance (the deduped
  frames note, the frames-between note, the mutes hint, the split
  pins subtitle), reading text (a failure message line) or a diff
  mark (changed/attached/match) renders inside `.tor-type-v1`
- **THEN** its rule reads `var(--tor-text-min)` — 12px, never the
  11px step

#### Scenario: ids and auxiliary chips keep 2xs
- **WHEN** an id (case id, run ids, issue ref, branch ref) or an
  auxiliary chip (computed/override source chip, window tags, the
  split mark, the base role mark, keycaps, the filter slash, actor
  initials, attribution meta lines, carets) renders
- **THEN** inside a `.tor-type-v1` root it may keep
  `var(--tor-text-2xs)` (the 11px license is for auxiliary metadata
  only); under the registry's root, which carries no parity scale, the
  same token reads 12px

#### Scenario: no em-dashes in visible copy
- **WHEN** any visible copy renders (text nodes, titles, tooltips,
  empty states)
- **THEN** it uses a period or colon, never an em-dash ("No runs in
  the current filter: the case is still linked to this defect";
  "pinned for split (from the compare view): leads the preview")

#### Scenario: the registry's column heads
- **WHEN** the registry's TABLE anatomy renders its column heads
- **THEN** they read sentence case at `--tor-text-xs` 500, muted, with no
  tracking, and `defectsFloorsFx.spec.ts` carries no exception for them

#### Scenario: the registry reads the app scale at every tier

- **WHEN** the registry renders at 1440, 820, 390 or 360 with rows,
  grouped or not
- **THEN** its root carries no `tor-type-v1`, its h1 computes the List
  master's `--tor-text-xl` (openspec unify-defects-runs-look, Q1 (a),
  RULED by the owner's word of 2026-12-07), the
  id and kind chips and every fact compute at least 12px, and no
  stylesheet rule of the zone drops `.facts` below `--tor-text-min`

### Requirement: Group expansion defaults and j/k roving focus
Grouped lists SHALL expand Suggested and Open by default, and j/k SHALL
move the cursor.
The default expansion law (Suggested and Open under Group by Status;
every group under the other groupings) SHALL also apply to groups that
first appear after mount (an async feed landing or a reload), while a
group the user collapsed themselves stays collapsed through data
reloads. The arrow keys SHALL move the same focus (web-ui-shell, "A long
list is one tab stop"): they stop at group heads too and open no group on
their way, while j/k walk rows only. The j/k cursor SHALL move roving focus to the target row's
open button; when the target sits inside a collapsed group, the group
SHALL expand (never toggle) and the row SHALL take focus.

#### Scenario: the feed lands after mount
- **WHEN** the URL names Status grouping (`?group_by=status`) and the rows
  load asynchronously after mount
- **THEN** the Suggested and Open groups stand expanded without any
  user interaction, and the grouping survives a reload because the URL
  carries it

#### Scenario: j crosses into a collapsed group
- **WHEN** j moves the cursor onto a row inside a collapsed group
- **THEN** the group expands, the row takes focus, and k moving back
  into an expanded group never collapses it

#### Scenario: the arrows stop at a collapsed group
- **WHEN** the down arrow moves from a row onto the head of a collapsed
  group, and is pressed again
- **THEN** the head takes focus and the group stays collapsed; the second
  press moves to the next head or row after it
