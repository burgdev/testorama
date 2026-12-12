# web-ui-defects Specification

## MODIFIED Requirements

### Requirement: The defect header fits every verified width (FX-1)
The defect detail header SHALL stay legible at the verified widths
(1440, 1180, 980) in both themes. The Change-state path popover SHALL
open rightward from its summary's left edge with its width clamped to
the detail container, so its bounding box stays inside the pane. The
state pill SHALL never clip its own word (its base style outranks the
shared info-line chrome) and SHALL fill with a solid status `-bg`
pairing an on-bg word (the report's StatusLabel grammar). The info
line SHALL wrap whole facts only: every fact is nowrap, and the gap
between wrapped lines SHALL measure at least 4px (the fact line's own
leading, through `TorMetaLine`; openspec unify-defects-runs-look), and
the hit/miss dots hide below a
520px detail container (a container query, never viewport media). The
defect title SHALL be a heading (h2) wearing the report's 2-line
clamp; rename SHALL be a separate pencil button or the `r` key, never
a click on the title. The tab strip SHALL keep every tab reachable
when it overflows: from 1024 by horizontal scroll with a fade-mask
affordance at the overflowing edge(s); below 1024 the tabs beyond the
measured strip width SHALL collapse into a More menu (a popover listing
each hidden tab with its label and count; its trigger reads the active
tab's label while the active tab is among them; openspec
unify-defects-runs-anatomy, Q4, PENDING THE OWNER'S WORD). The lifecycle track's exit label SHALL never
truncate and SHALL carry its from-any-state law in words, never as a
connector under one node; the track caps at ~560px. Below 1024 the
track SHALL wrap one state per line (glyph and word whole) with the exit
label on its own line and no connector between wrapped nodes.

INLINE DEFECT RENAME SETTLES BEFORE UNMOUNT (openspec
fix-product-follow-ups-batch-3, item 1: before this change, real Escape
on an edited draft fired `PATCH /defects/{id}` on unmount blur at both
1440 and 390). Cancelling an inline defect title rename via Escape
(`DefectHeader` `cancelRename`) SHALL settle the rename BEFORE the input
unmounts so the browser's unmount `blur` SHALL NOT send a `PATCH` for
the cancelled draft. Committing (Enter or an uncancelled blur) SHALL
settle before the request so unmount blur never sends a duplicate
`PATCH`, while a failed `PATCH` SHALL clear the settled mark so the
still-open input stays retryable.

#### Scenario: the popover at the verified widths
- **WHEN** the Change-state popover opens at 1440, 1180 or 980
- **THEN** its bounding box lies inside the detail pane and the
  viewport, and the lifecycle track it teaches is fully readable

#### Scenario: the pill keeps its word
- **WHEN** any state pill renders in the header info line
- **THEN** the pill's scrollWidth does not exceed its clientWidth and
  the word reads whole in both themes (the Open pill's word sits on
  the white on-bg, not a dark tone-on-tone pair)

#### Scenario: narrow widths wrap facts, never words
- **WHEN** the info line outgrows the pane below ~1200px
- **THEN** whole facts move to a wrapped line (a gap of at least
  4px) with no mid-word breaks and no fact overlapping another; under
  a 520px detail container the dots cede the line to the facts

#### Scenario: a stray click on the title
- **WHEN** the defect title is clicked
- **THEN** nothing happens: the title is an h2 heading, and rename
  opens only through its pencil button or the `r` key, both seeding
  the draft from the current title

#### Scenario: cancelling a defect rename never PATCHes on unmount blur
- **WHEN** a viewer opens inline defect rename (`DefectHeader`), edits
  the draft to a different string, and presses real Escape (at 1440
  standalone or 390 sheet) so the input unmounts and fires `blur`
- **THEN** zero `PATCH /defects/{id}` requests are sent and the defect
  keeps its original title; committing via Enter sends exactly one
  `PATCH` even when unmount `blur` follows, an uncancelled click-away
  `blur` commits once, and a failed `PATCH` leaves the input retryable;
  dropping the settled guard before `editing = false` restores the
  unmount-blur `PATCH` and reds both the unit and journey pins

#### Scenario: the exit reads whole, draws no false branch
- **WHEN** the lifecycle track renders (popover or Overview rail)
- **THEN** the exit label reads "Closed: not a defect" in full beside
  "from any state", no connector implies a single exit node, and the
  track spans at most ~560px

#### Scenario: the tabs and the track on a phone

- **WHEN** the defect detail renders in the sheet at 390 or 360
- **THEN** every tab is reachable: the tabs that fit render in the strip
  and the rest are items of the More menu, the active tab never hiding
  (the trigger reads its label while it is among them), and the
  lifecycle track shows each state's word whole, one state a line
