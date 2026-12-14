# web-ui-query-builder Specification (delta)

## MODIFIED Requirements

### Requirement: Named saved filters

A saved filter applied to the query SHALL render as a single named
token (bookmark glyph, name, scope glyph), with the URL keeping the
full expanded RSQL and saved-filter id annotations. The topbar mount
SHALL keep the bar vertically aligned with its row, and in-bar
interactions SHALL keep the editing overlay open (only blur-outside
or Escape collapses it); the dialog's picker SHALL stay contained
within the dialog body.

THE ANNOTATION IS THE LINK'S. The bar SHALL NOT remove a `?saved=` id
while the project's saved list has not answered (an unloaded list is
not an empty one; a list the API does not answer is no verdict, and
every annotation stays); once the list has answered, an id SHALL leave
the URL only when the filter it names no longer covers the query (two annotations naming one token keep the one written first in the URL), and
THE BAR SHALL NOT add an id to `?saved=` on its own (an annotation
enters by applying or saving a filter, or by the link itself); a saved
filter whose text equals the query without an annotation MAY lend its
name to the token, and the URL SHALL NOT be rewritten for it. A
filterless deep link SHALL keep its annotation until its RSQL lands,
in either landing order.

#### Scenario: A shared link outliving the filter

- **WHEN** a URL carries a filter whose saved annotation names a
  deleted or changed filter
- **THEN** the expression still applies and renders as plain tokens

#### Scenario: Interacting inside the editing overlay

- **WHEN** the overlay is open and the viewer clicks a token or the
  input
- **THEN** the overlay stays open and the picker or value step shows;
  the bar does not collapse

#### Scenario: A filterless deep link beside a same-text filter

- **WHEN** the viewer opens a URL carrying `?saved=` naming one of two
  saved filters that share one expression, with no `?filter=`, in a
  real browser, once with the host's resolved RSQL landing in the route
  before the bar's saved list answers (the bar's list request held by
  the test, the `?filter=` read in the URL while the hold is on) and
  once in the natural order

- **THEN** every URL the page wears carries the same `?saved=` id (read
  through the history's replaceState before the page's scripts), the
  named token and the card name that filter, and Rename, scope and
  favorite on the card write to its id; on the tip the URL wears no
  annotation and then the other filter's id, the token and the card
  name the other filter and the card's writes reach it; with the
  list-answered guard dropped the same; with the annotated-first order
  dropped the token names the other filter

#### Scenario: The link that arrives with its query

- **WHEN** the viewer opens a URL carrying both `?filter=` and
  `?saved=` naming one of two saved filters that share that expression

- **THEN** the URL keeps its id and the named token and the card name
  that filter; on the tip the id is dropped in the bar's own setup,
  before any list exists, and the first same-text filter's id takes its
  place; with the list-answered guard dropped the same

#### Scenario: The saved list does not answer

- **WHEN** the bar's request for the project's saved list fails on a
  URL whose annotation names a live filter

- **THEN** no annotation is removed, the expression still applies and
  its terms render as plain tokens; on the tip the annotation is
  dropped; with the failure read as an empty list the same

#### Scenario: A query equal to a saved filter, unannotated

- **WHEN** a URL carries a filter equal to a saved filter's expression
  and no `?saved=`

- **THEN** the bar MAY show that filter's name on the token, and the
  URL SHALL NOT gain an annotation; on the tip the first such filter's
  id is written into the URL; with the watch's addition kept the same

#### Scenario: A dead annotation beside a same-text filter

- **WHEN** a URL's annotation names a deleted filter and a live filter
  carries the same expression as the query

- **THEN** the dead id leaves the URL and no id enters it; on the tip
  the live filter's id is written in its place; with the watch's
  addition kept the same
