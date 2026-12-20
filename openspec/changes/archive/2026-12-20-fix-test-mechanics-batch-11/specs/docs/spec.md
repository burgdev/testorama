# docs Specification (delta)

## MODIFIED Requirements

### Requirement: The landing carries the product
The docs site root SHALL present the product landing (the main
Testorama page, designed under the impeccable skill), with the
documentation as a part of it; screenshot pairs SHALL open full-size
on click; handbook versions SHALL be semver while the API docs keep
their dated views.

THE DOCUMENT NEVER SCROLLS SIDEWAYS. Every page of the docs site — the landing, every handbook page, the API reference and the page a
missing route answers — SHALL fit a phone's screen: at every viewport from 320 pixels up, the document's width SHALL be the screen's
(`document.documentElement.scrollWidth` and `window.innerWidth` both equal to the viewport's width), and nothing a reader must reach
SHALL be clipped at either edge (the landing's hero, its buttons and every heading stay whole). A code block, a table or a figure wider
than its column SHALL scroll INSIDE its box (the box scrolls sideways within its column's width; a grid or flex child holding one gives
up its content minimum), never the page; a comment with no break SHALL wrap where it sits rather than run past the right edge; an
inline token in prose wraps where no line has room for it, and one inside a table cell stays in the scrolling table until the owner
rules whether it should break there. The built site SHALL prove it before it deploys: a check loads the built pages at the phone widths
412, 390, 360 and 320 (every page outside the API reference; the API reference per version — its entry, its tag pages and one
operation page per tag; every page by hand) in a phone's emulation, fails naming the page, the width and the element at the end of the
overflow chain when a document is wider than the screen, runs after the docs build in the docs workflow and by hand, and nothing it
names deploys.

EVERY COPY BUTTON'S HIT AREA STANDS AT 44 BY 44 PIXELS ON A COARSE POINTER. Every Copy button of the docs site — the quick-start band's
three on the landing, and every code block's on a handbook page and on an API operation page, of both theme families (the Docusaurus
code block's and the OpenAPI plugin's code blocks) — SHALL take a tap over a hit area at least 44 pixels wide and 44 pixels tall wherever
the pointer is coarse (`@media (pointer: coarse)`), at every viewport width; the button's visible box SHALL NOT grow (the hit area is an
invisible band around the box, reaching into the gaps the layout already has, so no page reflows); the floor SHALL stand on the pointer's
media, never on a width line, and a fine pointer SHALL get nothing (its floor is 24 pixels and the buttons already meet it). The band's
Copy button, a text control, keeps its own width; a code block's icon-only buttons stand 44 wide as well as 44 tall, and two neighbouring
ones SHALL NOT have overlapping hit areas (their centres at least 44 pixels apart under any root font size from 12 pixels up: the check
proves it at 14 pixels, a phone's text scaling at about 85 per cent). The built site SHALL prove it before it deploys: a check loads the
built landing, one handbook page with code blocks and one API operation page at 390 and 1440 pixels under a coarse pointer, measures every
rendered Copy button's hit area — and every icon-only button beside one's — from its centre outward (`document.elementFromPoint` swept
until the point no longer lands on the button) and taps each edge of a centred 44-pixel square on it, measures the code-block pages once
more at 390 pixels under a coarse pointer with the root font size at 14 pixels, fails naming the page, the width, the button and the
measured hit area when a sweep stops short of 22 pixels or a tap targets another element, proves under a fine pointer at the same widths
that the boxes are unchanged and no band exists, runs after the docs build in the docs workflow and by hand, and nothing it names
deploys.

#### Scenario: The capture opens large

- **WHEN** a reader clicks a screenshot pair
- **THEN** the full-size capture opens in a lightbox with keyboard and
  focus handling

#### Scenario: The handbook version is semver

- **WHEN** a handbook version is cut
- **THEN** its name is a semver, and dated names appear only in the
  API reference's version set

#### Scenario: A phone reads the landing without panning
- **WHEN** the built landing is loaded at a 390-pixel viewport, or at 412, 360 or 320
- **THEN** the document's width is the screen's (`scrollWidth` and `window.innerWidth` both 390 at the 390-pixel viewport), the hero's
  title and the buttons are whole at the left edge, and the quick-start band's comment line wraps inside its box while its commands
  scroll inside theirs

#### Scenario: A wide box scrolls inside itself
- **WHEN** a code block, a table or a figure on a handbook page is wider than its column at a phone width
- **THEN** the box scrolls sideways inside the column and the document does not: its width is the viewport's at every phone width

#### Scenario: A page that pans never deploys
- **WHEN** the built site carries a page whose document is wider than the screen at 412, 390, 360 or 320
- **THEN** the docs workflow fails after the build and before its upload, naming the page, the width and the element at the end of the
  overflow chain, and nothing deploys; the same check runs by hand over the built tree

#### Scenario: A phone taps the edge of a Copy button
- **WHEN** the built landing and a handbook page with code blocks are loaded at a 390-pixel viewport under a coarse pointer
- **THEN** each Copy button keeps its box (the band's 53 by 32, a code block's 32.8 by 32.8 or 34 tall beside its sibling) and its hit
  area measures at least 44 by 44 from its centre outward; a tap on any edge of a centred 44-pixel square on it targets that button; the
  document's height is the same with and without the floor

#### Scenario: The floor follows the pointer, not the width
- **WHEN** the same pages are loaded at 1440 pixels under a coarse pointer, and at 390 and 1440 pixels under a fine pointer
- **THEN** the touch plane reads the same 44-by-44 hit areas as the phone, and the fine pointer reads the buttons' boxes alone with no
  band: a floor written on a width line fails the check on one of the two

#### Scenario: A reader's smaller text keeps the pair apart
- **WHEN** the handbook page and the API operation page are loaded at 390 pixels under a coarse pointer with the root font size at 14 pixels
- **THEN** the earlier button of every pair still measures at least 44 by 44 from its centre outward and no two hit areas overlap

#### Scenario: A Copy button under the floor never deploys
- **WHEN** the built site carries a Copy button, or an icon-only button beside one, whose hit area stops short of 44 pixels on either axis
  under a coarse pointer, or a band under a fine pointer
- **THEN** the docs workflow fails after the build and before its upload, naming the page, the width, the button and the measured hit
  area, and nothing deploys; the same check runs by hand over the built tree

#### Scenario: The check's context gate asserts the root in every leg
- **WHEN** a leg of the docs hit-area check asks for a root font size —
  the default root as much as the small-root pass — and the context's
  computed root font size is not the root the leg asked for
- **THEN** the check faults before any button is judged (a harness fault
  naming the leg, every load judged, exit 2), the default-root legs
  compared against the browser default the manifest asks for, the
  small-root legs against the setting's own value as before; the
  comparison dropped back to the small-root legs alone reds the pin: a
  default-root leg on an engine whose default root is not the browser's
  passes unchecked today — the measures true, the label wrong
  (`fix-test-mechanics-batch-10`, `scripts/docs-hit-check.mjs`)

#### Scenario: The check's settle is the hydration signal, not a timing
- **WHEN** the docs hit-area check reads a page whose Copy buttons mount
  after hydration, group by group and possibly in more than one commit
- **THEN** the page's button list is read only once the built runtime's
  hydration signal has fired (`data-has-hydrated` on the html element),
  the list's completeness a fact rather than a timing, and a page that
  never signals is a harness fault (exit 2), never a partially-judged
  list; a stability loop over two reads may stay as the belt and is
  never the gate; the signal's wait removed reds against a page whose
  buttons mount in two commits — a list read between the commits misses
  the second commit's buttons, a list read too early shifting every
  index after it — while a per-page minimum count is refused as the
  cure (a minimum is either a ratchet on content or sits under the
  true count and is vacuous again)
  (`fix-test-mechanics-batch-10`, `scripts/docs-hit-check.mjs`)

#### Scenario: The check's settle pin requires the awaited signal
- **WHEN** the hit-area check's startup read of its own settle holds
  the hydration signal's wait before the first button read, and the
  wait is written without its `await` (a floating promise: the read
  passes and the gate is silently absent) or a comment inside the
  settle carries the call's text while the call itself is un-awaited
- **THEN** the read refuses (exit 2, naming the fault, before any
  server or load): the needle is the awaited statement at a line's
  start — `await`, then the call — so the call's text alone, a decoy
  comment, a wait moved after the read, or a reformat that splits the
  statement never pass silently (a rewrite updates the needle in the
  same change); the plainer pins are refused with their reasons: the
  check importable behind a main guard (a wrong guard would turn the
  deploy gate into a silent no-op), and the standing two-commit rig
  leg is its own change (`fix-test-mechanics-batch-11`,
  `scripts/docs-hit-check.mjs`)

#### Scenario: A page that never signals faults once per load
- **WHEN** the check loads a page that never sets the hydration signal
- **THEN** exactly one harness fault is logged per load (the settle's
  own line, naming the leg, the selector and the bound): the settle
  returns a sentinel and the judges return on it before the
  vacuous-pass fault, which stays for a page that signalled and holds
  no rendered button — a list that WAS read; the sentinel collapsed
  back to an empty list reds the pin (two faults per load again)
  (`fix-test-mechanics-batch-11`, `scripts/docs-hit-check.mjs`)
