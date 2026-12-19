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
