# web-ui-defects Specification (delta)

## MODIFIED Requirements

### Requirement: Registry polish (the Opus sweep's M10 + m1-m11 wave)

The registry and overview surfaces SHALL teach row kind, stay honest
under polish, and keep selection neutral:

- **Kind suffix chip (M10).** Every SUGGESTION row in the list
  anatomy SHALL render its kind ("fingerprint suggestion", "merge
  candidate", "scope suggestion", "verify suggestion") as an
  auxiliary suffix chip at `--tor-text-min` (the registry reads the
  app scale), ALWAYS rendered with its word at every tier
  (never a collision-only heuristic: a title-prefix twin can sit on
  the next page or arrive with the next reload, and suggestions are
  exactly the rows whose kind must be known before confirming).
  Defect and mute rows SHALL NOT carry the chip (their kind mark is
  the state glyph and its word). The list row's treeitem accessible
  name IS its visible text, its parts separated, never one run-together
  string (the requirement "The registry row's name is its visible
  text": the id chip, the kind chip, the facts, the title and the
  override or fallback chip, in that order).
- **The overview plot (m1).** The aggregate occurrences-per-run plot
  SHALL cap each rendered bar at ~24px (the strip's width composes
  min(100%, n x (cap + gap)px)), keep the theme-damped failed token
  for fills, and carry exactly ONE short caption sentence naming the
  counted set and the runs-that-fired evidence rule.
- **The latest rows (m2).** A latest-defect row's sparkline SHALL sit
  inside the row, right-aligned next to its meta line (one cluster
  with the occurrence/case/seen facts), never detached at the pane's
  far edge.
- **The facts line (m3).** The overview's counts SHALL render as ONE
  inline facts line (each fact still its own click target selecting
  the chip it counts), never a grid of identical stat cards.
- **The Muted badge (m4).** The Muted chip's badge SHALL be neutral
  (control surface tokens); muted is a suppression, never a status
  hue, and a whole-set 0 dims with its disabled chip.
- **The chip row (m5).** Under the squeezed filter cluster the Total
  chip SHALL drop its word (badge only) so the chip row never wraps a
  lone "Muted 0" onto a second line; the button's accessible name
  SHALL keep the word. At the compact tier the chip row is a touch
  strip (the owner's ruling) whose every chip keeps its word and its
  number, whose hit area the strip never clips, and whose overflowing
  edge wears the scroll fade; no chip collapses to a bare number.
- **The Sort trigger (m6).** The sort trigger SHALL always show its
  "Sort: <key>" text (with the direction arrow) at every pane width,
  at the control height (`--tor-control-h`) wearing the coarse-pointer
  hit pseudo, in the Test runs list's sort grammar (its menu lists the
  keys and the direction pair);
  it SHALL NOT collapse to an icon-only trigger (wide viewports have
  narrow split panes exactly where the label is needed).
- **The ? sheet grid (m7).** The keyboard sheet's sections SHALL
  share ONE fixed-first-track grid template so every section's
  description column aligns.
- **Closes-when select (m9).** The Closes-when override select SHALL
  bind the empty string to its own "Use project default" option (a
  defect on the project default never shows a placeholder) and SHALL
  carry a real "Pick a rule" placeholder, never the component
  library's default.
- **The sheet below 1024 (m10, amended by openspec add-ui-page-anatomy,
  R-U1).** Below 1024 (the compact and narrow tiers) a FRESH selection
  from the registry SHALL open the detail as the `TorSheet` over the
  list, as the compact tier already does; the one-column stack SHALL
  NOT render, and no scroll-into-view of a stacked detail pane SHALL
  fire. The Overview SHALL NOT stack under the list in the same scroll
  either: it is a verb in the pane head that opens it as a sheet below
  1024 and clears the selection from 1024 up. Row-to-row switches inside the open sheet SHALL NOT re-open
  it. At 1024 and up the split stands and no scroll fires.
- **Selection neutrality (m11).** A selected row's label SHALL stay
  the neutral primary text under hover and focus in both anatomies
  (the link hue is a spring green on dark, and a green label on a
  selected failed row reads "passed"); the band + inset ring + 600
  weight remain the selection's only marks.

#### Scenario: the suggestion twin is distinguishable at a glance

- **WHEN** a suggestion and a defect share a title prefix in flat
  mode
- **THEN** the suggestion row shows its kind chip ("fingerprint
  suggestion") beside the title while the defect row shows its state
  glyph alone, and both rows' treeitem names read separated, each its
  visible text in order ("SUG-… fingerprint suggestion Suggested · 9× ·
  … <title>" vs "DFC-… New · 2× · … <title>": the id chips in the
  display law's short form)

#### Scenario: selecting a row below 1024

- **WHEN** the viewport is below 1024 (390 or 820) and a registry row
  is selected (no prior selection)
- **THEN** the detail opens as the `TorSheet` over the list; a later
  row-to-row switch keeps the sheet open without re-animating it;
  closing it returns to the list at its scroll position; at 1024 and
  up the split renders and no scroll fires

#### Scenario: the chip strip on a phone

- **WHEN** the registry renders at 390 or 360 with a coarse pointer

- **THEN** every status chip shows its word and its number, each chip's
  hit area measures at least 44px in both directions and is not clipped
  by the strip, and the strip's overflowing edge carries the scroll fade

## ADDED Requirements

### Requirement: The registry row's name is its visible text

A registry row's treeitem SHALL be named by the row's own visible
text, in DOM order, through `aria-labelledby` over the row's text
parts (the list anatomy, `RegistryRow.vue` on `TorListRow`): the id
chip, the kind chip (suggestions), the facts, the title and the
override or fallback chip, each part that renders. The counts part
(the sparkline) stays out of the name: it contributes no visible text,
and the spark's own image name (`sparkAria`) stands for the spark alone,
as the open verb's name stands for the verb. The treeitem SHALL carry no `aria-label` (under a labelledby it is dead). The status part
SHALL stay out of the name: the bulk checkbox's name and the state
glyph's word are not the row's name (a control's name is not a fact;
the state word is the facts' first word). The row's visible text SHALL
tokenize as the name reads: a whitespace text node SHALL separate each
name part from the next (the rule's reader concatenates text nodes:
without it "fingerprint suggestion" and "Suggested" glue into one
word). A fact the one-line facts box clips SHALL be `aria-hidden` (out
of the name) and a fact back inside the box SHALL lose the mark,
measured on the box's resize and on a facts change (never by the
viewport alone: which facts fit depends on the content and the lane's
width). The open verb (the stretched button over the row) SHALL keep
its compact comma form (the id chip, the state word, the count where
the kind has one, the title): it has no visible text. A group row's
head (the toggle's label and the count) SHALL tokenize apart likewise.
Axe's `label-content-name-mismatch` SHALL read zero over the registry's
tree with every row inside the lane's box (the rule reads no row
scrolled out of it and reads a clipped row partly), flat and grouped,
in both themes at 1440 and at 390, and the known-finding ratchet
(`a11y-known.json`) SHALL carry no entry for the registry.

#### Scenario: The treeitem's name is the visible parts in order

- **WHEN** the registry renders a suggestion row at 1440 (the default
  lane)
- **THEN** the treeitem's name, as the accessibility tree computes it,
  reads "SUG-… fingerprint suggestion Suggested · 1× · seen … <title>":
  the visible parts in DOM order, token for token; it never starts
  with the bulk checkbox's "Select" and never carries the open verb's
  compact name inside it

#### Scenario: A clipped fact leaves the name

- **WHEN** the same row renders at 390, where the facts box clips the
  seen lead
- **THEN** that fact is `aria-hidden`, the name reads "SUG-…
  fingerprint suggestion Suggested · 1× <title>" and the rule reads
  zero; a lane widened until the fact fits returns it to the name, and
  a fact that was never in the box is never marked

#### Scenario: The open verb keeps its compact name

- **WHEN** j or k lands the focus on a row
- **THEN** the focused button's name reads "SUG-…, Suggested, 1×,
  <title>" (a mute's without a count) and its tooltip carries the
  summary

#### Scenario: A group head reads apart

- **WHEN** the registry groups by status
- **THEN** each head's name reads "<Label> <N> defects" with the label
  and the count two words, and the rule reads zero on every head

#### Scenario: The rule reads every row, and the name pin sees what it cannot

- **WHEN** the cell brings every row inside the lane's box and scans,
  in both themes at 1440 and 390, flat and grouped by status
- **THEN** `label-content-name-mismatch` reports zero violations and a
  pass for every treeitem; dropping the row's labelledby (the
  primitive's parts list returns, the checkbox's label leading the
  name) reds the name pin while the rule stays green (the rule reads
  containment, never pollution), and removing a separator, the clipped
  measure or the group head's whitespace reds the rule

#### Scenario: The ratchet entry retires

- **WHEN** the visual a11y gate runs after this change
- **THEN** `a11y-known.json` carries no registry entry and its
  shrink-only cell is green (the entry that waived this finding is
  deleted by the change that fixed it)
