# web-ui-reports delta

## MODIFIED Requirements

### Requirement: Attachments stay where they were taken
An attachment that belongs to a step SHALL be shown in that step and nowhere
else on Results. The result's own attachments SHALL be rows of the Test body
after its last step and before the error. An attachment the document repeats
at the end of the body although a step already carries it, by the same id and
the same name, SHALL be shown once, at the step.

The Attachments tab SHALL list every attachment of the result once per place,
in run order: Set up, Test body in step order, the result's own, Tear down.
When the list has more than one origin it SHALL be headed by origin. Two
attachments with the same bytes and different names SHALL both be listed.

Opening an attachment fullscreen SHALL set the `fs` key of the URL and change
nothing else: not the tab beneath, no other key, not the selected test. Closing
it by Escape, by its close control, by a click outside its dialog or by browser
Back SHALL give the `fs` key back the state it had before the opening, change no
other key, and return the reader to the same tab, the same open rows and the
same place, with the focus on the control that opened it. An
attachment, a traceback or a description opened inside the result's full-size
view SHALL lie over that view, and each way of closing it SHALL return the
reader to the full-size view at the same place. A URL with an attachment's
fullscreen rung, opened cold, SHALL open the attachment over the Attachments
tab with its row in view.

#### Scenario: One screenshot, one row
- **WHEN** a nested step carries a screenshot and the document repeats it at
  the end of the body
- **THEN** Results shows it once, in its step

#### Scenario: Fullscreen from a step keeps the place
- **WHEN** the reader opens a step's image fullscreen from Results and closes
  it by Escape, then again by the close control, then again by browser Back
- **THEN** each time Results is still the open tab, the step is open and its
  row is where it was, and the URL never carried `tab=attachments`

#### Scenario: Opening writes one key
- **WHEN** the reader opens a step's attachment from a URL that carries other
  keys, and closes it
- **THEN** while it is open the URL differs by `fs` alone, and afterwards it is
  the URL the reader had

#### Scenario: From the full-size result
- **WHEN** the reader opens an attachment inside the result's full-size view and
  closes it by Escape, then again by the close control, then again by Back
- **THEN** each time the full-size view is still open, on the same tab and at
  the same scroll

#### Scenario: The pane beneath the full-size view stays out
- **WHEN** the reader opens Set up in the full-size view alone and opens its
  step's attachment there, and then the result's description
- **THEN** each time the URL differs by `fs` alone and the pane beneath adds no
  dialog of its own

#### Scenario: A shared fullscreen link
- **WHEN** a URL with an attachment's fullscreen rung is opened cold and the
  fullscreen is closed
- **THEN** the reader is on Attachments with that attachment's row in view

#### Scenario: The tab's order
- **WHEN** a result has an attachment in Set up, two in steps, one of its own
  and one in Tear down
- **THEN** the tab lists them in that order under the headings Set up, Test
  body, Test result and Tear down

## ADDED Requirements

### Requirement: An attachment opens in a dialog where the window has room
In a window 1024 px wide or wider an attachment opened fullscreen SHALL be a
modal dialog over the report: 90 % of the window's width and 80 % of its height,
at least 320 px tall or the window's height where that is less, centred, with
the dimmed report visible around it. In a narrower window it SHALL fill the
window. A resize across that width SHALL change the form alone. The other
fullscreen artifacts SHALL keep the whole window at every width.

The dialog SHALL be named by the file's name and show its size; a removed file
has none to show. Its header SHALL
stay in view while the file scrolls, and SHALL offer, in this order and where
each applies: the switch between preview and source, the syntax switch, "Open in
a new tab", Download, Maximize, Close. "Open in a new tab" SHALL be the row's own
link, to the attachment's bare page in a new browser tab; a file of the test run
itself has no such page and SHALL NOT offer it.

Maximize SHALL give the dialog the whole window and become Restore. It SHALL be
offered only where the dialog form is, SHALL NOT be written to the URL, and SHALL
be forgotten when the dialog closes.

A click outside the dialog SHALL close it, but not when the press began inside.
Escape, the focus on opening and closing, and the background SHALL follow the
layer stack's law. Every control of the header, Close included, SHALL have a hit
area of at least 44 by 44 px under a coarse pointer.

#### Scenario: The dialog at the breakpoint
- **WHEN** an attachment is opened fullscreen at 1440, at 1024 and at 1023
- **THEN** the first two show a dialog with the report around it, and the third
  fills the window

#### Scenario: A phone
- **WHEN** an attachment is opened fullscreen at 390 with touch
- **THEN** it fills the window, offers no Maximize, and every control of its
  header takes a tap over 44 by 44 px

#### Scenario: The raw file in the browser
- **WHEN** the reader activates "Open in a new tab" in the dialog's header
- **THEN** a new browser tab shows the attachment's bare page, and the dialog is
  open as it was

#### Scenario: Maximize
- **WHEN** the reader maximizes the dialog, closes it and opens it again
- **THEN** it filled the window, the URL did not change with it, and it opens in
  its first size

#### Scenario: A selection dragged outside
- **WHEN** the reader presses on the file's text, drags past the dialog's edge
  and releases
- **THEN** the dialog stays open; a press and release outside closes it

### Requirement: A file has one view in its row and in its dialog
An attachment SHALL show the same view in its row and fullscreen, for every kind
and on both sides of its switch; only the room differs. The preview SHALL be the
view it opens with. Markdown SHALL be rendered, and its source shown as text. A
comma-separated file SHALL be a table split on commas and a tab-separated one a
table split on tabs, each with its source as text; a table that is cut SHALL say
so in both places. A file of type `application/xml` SHALL be shown as inert text
with syntax colours. The source of Markdown SHALL offer the syntax switch.

A switch, between preview and source or of the syntax colours, SHALL be offered
only when its two sides differ: a language the highlighter does not have, or
draws in the text's own colour as it does CSV, SHALL offer no syntax switch. A file without content
SHALL say "This file is empty." and offer no switch. A kind without a preview
that a URL opens fullscreen SHALL say so and offer the download. An attachment
whose file was removed from the storage SHALL say so there, and SHALL offer
neither the download nor the new tab. No state SHALL show a loading note after
its read has ended, or where there is none.

A file taller than its space SHALL open at its first line, and every line SHALL
be reachable by scrolling.

#### Scenario: Markdown fullscreen
- **WHEN** the reader opens a Markdown file fullscreen and activates "Source
  code", then "Rendered view"
- **THEN** it opens rendered, with its headings and lists, then shows its source,
  then is rendered again

#### Scenario: A tab-separated file
- **WHEN** a `text/tab-separated-values` file with two columns is opened in its
  row and fullscreen
- **THEN** both show a table of two columns

#### Scenario: A long log
- **WHEN** a log of 200 lines is opened fullscreen
- **THEN** its first line is visible, and scrolling to the end shows its last

#### Scenario: A language without colours
- **WHEN** a YAML file is opened, then the source of a CSV, and then a Python
  file
- **THEN** the first two show their text and offer no syntax switch, and the
  third offers one that changes its colours

#### Scenario: An empty file
- **WHEN** an empty text file is opened in its row and fullscreen
- **THEN** both say "This file is empty." and neither shows a loading note

#### Scenario: A link to a file without a preview
- **WHEN** a URL whose fullscreen rung names a ZIP file of the result is opened
- **THEN** the dialog says that there is no preview and offers the download

#### Scenario: A link to a file that was removed
- **WHEN** a URL whose fullscreen rung names an attachment the result marks as
  missed is opened
- **THEN** the dialog says that the file was removed, shows no loading note, and
  its header offers neither Download nor "Open in a new tab"

### Requirement: A JSON attachment reads formatted
A JSON attachment that is not a chart SHALL open formatted, two spaces for each
level, with syntax colours, in its row and fullscreen; the switch SHALL show the
file's own text. The formatting SHALL change white space outside strings and
nothing else: every number, string and key SHALL stand as the file writes it,
in the file's order, repeated keys included.

A file that is not valid JSON, one whose formatted text is the text it has
(line ends and white space after the last value aside), and one whose formatted
text would pass 2 MiB SHALL show their own text without a
switch and without an error. The download and the bare page SHALL give the file
as it is.

#### Scenario: JSON on one line
- **WHEN** a JSON file of one line is opened fullscreen
- **THEN** each member stands on its own line, indented by its level, and "Source
  code" shows the one line

#### Scenario: Values as written
- **WHEN** the file holds `12345678901234567890`, `1.0` and one key twice
- **THEN** the formatted view shows that number digit for digit, `1.0`, and both
  members

#### Scenario: A file that is cut off
- **WHEN** a file named `.json` ends in the middle of an object
- **THEN** its text is shown as it is, with no switch and no error

#### Scenario: A file that is formatted already
- **WHEN** a JSON file of two spaces a level ends in a newline, and another has
  Windows line ends
- **THEN** each shows its text and offers no switch

#### Scenario: A hostile nesting
- **WHEN** a file under the inline cap nests arrays so deep that its indentation
  would pass the bound
- **THEN** its own text is shown and the page stays responsive
