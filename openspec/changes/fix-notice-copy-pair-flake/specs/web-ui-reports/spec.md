## MODIFIED Requirements

### Requirement: The embedded report never saves an error answer as an attachment's file

The shell SHALL carry an attachment fetch guard on every document that
boots the viewer: a wrapper on the shell's own `window.fetch`, written
before the viewer's bundle (the eighth recorded deviation, after the trace
notice's script), nonce'd where the shell carries a nonce and bare in the
offline export's `index.html`. THE GUARD READS WHAT THE CALL NAMES: the
request's URL, resolved against the document's base URL, is in scope when
its protocol is `http:` or `https:`, its origin is the document's and its
pathname ends in `/data/attachments/<one segment>`; the query is not read.
An answer that is ok SHALL pass untouched, its body never read by the
guard. An answer that is not ok on the scoped path SHALL be refused: the
guard SHALL NOT hand the response to the caller (the vendored download
reads no status and would save an error body as the attachment's file),
SHALL tell the shell's notice by an event on the document
(`tor:attachment-refused`, carrying whether the answer was the storage's
not-found, the status and the file name), and SHALL reject with a marked
error; the shell SHALL consume its own marked rejection (the
`unhandledrejection` event's default prevented for the mark alone), so the
page carries no uncaught error of the shell's. Every other request SHALL
be the browser's own fetch. THE SERVER SHALL NOT CHANGE: the refused read
is a read through the server's store and flags the row as any read does
(the `storage` requirement "A registered-but-absent blob is flagged, never
probed for"); the API lists the attachment missed on the next read, and
the report's row follows the data files at the page's next fetch of them.
THE NOTICE on the refusal SHALL be the standing trace notice in a new
state: a modal alertdialog named by its title and described by its text
alone, the command and the primary hidden, Close the one control and
holding the focus; for the storage's not-found answer (the one envelope
for a file removed from the storage and for a storage that did not answer
alike: the guard cannot tell them apart) the title "This attachment is
not available right now" and the text "The instance's storage did not
give this attachment's file: it was removed, or the storage did not
answer. Nothing was saved. Reload the page and try again. If the file was
removed, the report then shows it as not found; for a finished test run
this can take up to five minutes. To get it back, upload it again, or ask
the test run's owner to upload it."; for any other answer
that is not ok the title "This attachment could not be loaded" and the
text "Nothing was saved. Try again; if it still fails, ask the test run's
owner for the file."; each of the two texts SHALL end in a whole sentence
(no elided infinitive) and carry no parenthetical;
the focus SHALL return to the element the refused action was pressed on;
the viewer's own attachment modal SHALL be neither hidden nor closed by
the notice; the standing and the missed copies SHALL NOT show for a
refusal; a refusal that arrives while the notice is open or closing SHALL
show nothing again; CLOSING LASTS until the shell has heard the dialog's
`close` event, which follows the dialog's leaving the screen (a hidden
notice still marked `is-closing` is closing), so a script that raises one
refusal after another waits for that mark to be lifted. THE COPY IS A RECORDED DIFFERENCE FROM THE ORACLE
(parity's ruling): the vendored report saves a 404's body as the
attachment's file under a vanished object, and Testorama's storage can
outlive its data under the lazy law, so the shell refuses the vendored
path and says what happened in Testorama's own words.

#### Scenario: A download answered not-found saves no file and shows the notice
- **WHEN** a reader, inside the window (an attachment removed from the
  storage behind the ledger's back, still listed present by the report's
  data), presses the row's own download of an attachment of ANY type in
  the Awesome mount
- **THEN** no file is saved (the `download` event never fires), the notice
  shows in its refused state: named by the refused title, described by the
  text alone, the standing, missed and failed copies and the command and
  the primary hidden, Close alone holding the focus, one alert dialog in
  the accessibility tree, axe clean; Close returns the focus to the same
  download button and no vendored modal is in the mount; the API lists the
  attachment missed after that read and the run's other removed attachment
  not; with the guard's script removed a file is saved with the envelope's
  bytes (red), with the scope narrowed to the trace's road the text
  attachment's file is saved (red), with the refused copy edited or the
  standing copy shown the wording legs fail (red), and with the shell's
  consumption removed the page carries an uncaught error (red)

#### Scenario: The notice's own primary road reaches the refused copy
- **WHEN** the row of a trace attachment inside the window offers the trace
  action, the reader presses it (the standing notice, its standing copy
  and "Download trace"), and presses "Download trace"
- **THEN** the notice closes, the row's download is pressed for the reader,
  no file is saved, and the notice shows again in its refused state;
  Escape closes it and the focus is on the row's download button the
  notice's script pressed; the API lists the trace attachment missed; with
  the notice not re-shown, or re-shown in its standing copy, red

#### Scenario: The vendored attachment modal stays under the refused notice
- **WHEN** inside the window the reader expands the attachment's row (the
  viewer's own attachment modal opens and its preview's read is refused),
  closes the notice by its Close button, presses that modal's own download
  (refused again), closes the notice by its Close button a second time,
  presses the modal's download a third time, presses Escape, and presses
  Escape again
- **THEN** the notice shows above the vendored modal with the overlay
  carrying no inline style; after the first Close the vendored modal is
  still open with its own "Failed to load attachment" state and the focus
  on the expand button; after the second refusal and its Close the modal
  is still open and the focus on that download button; after the first
  Escape the notice alone is closed, the modal still open and the focus on
  that download button; after the second Escape the vendored modal is
  closed, the scroll lock is released and the result stays on the screen;
  no file is saved; with the refused show hiding or closing the vendored
  modal red, and with the first Escape reaching the modal red

#### Scenario: The refusal's answer that is not the storage's not-found shows the failed copy
- **WHEN** the mount's attachment path answers a status that is not ok and
  not the `report-attachment-unavailable` envelope (a routed 500 on the
  attachment's URL)
- **THEN** no file is saved and the notice shows its failed copy: the
  failed title and text, the refused copy hidden, Close focused; with
  every refusal shown in the refused copy red

#### Scenario: A refusal after a closed notice shows its own state
- **WHEN** the refused notice is raised by the storage's not-found answer,
  closed by its Close button, and, once it is hidden and its `is-closing`
  mark is lifted, raised again by a routed 500, at 1440 and at 390
- **THEN** each show is the notice of its own answer (the refused class
  without the failed one, then both) with that state's text read whole;
  with the `close` event heard late and the mark not awaited the second
  notice never shows (red), and with the second answer left the storage's
  not-found the failed class never shows (red)

#### Scenario: The guard reads what the call names
- **WHEN** a script in the Awesome mount's document fetches through the
  shell's `window.fetch`, inside the window: the removed attachment's URL
  without the `?attachment` query; a `data:` URL; the mount's synthesized
  data files under a name that does not exist; a URL whose pathname
  carries `data/attachments/` with a segment after the file
- **THEN** only the first is refused (the notice shows, and the guard's
  list carries its 404 by name): the `data:` URL is out of scope (the
  served mount's CSP, `connect-src 'self'`, refuses it before any answer:
  a rejected promise the cell's script catches; no notice, no line in the
  guard's list), and the other two pass with their own 404 and no notice
  (the browser's own fetch, untouched); with the scope keyed on the query
  the first passes (red), with the scope keyed on a substring of the
  pathname the last is refused (red)

#### Scenario: The refused read is the lawful flag
- **WHEN** the guard refuses the storage's not-found answer for an
  attachment whose ledger row is unflagged
- **THEN** the server has flagged the row before that answer left
  (`blobstore.Reader`), the API lists the attachment missed on its next
  read, the report's row shows it as not found at the page's next fetch of
  the data files (a finished run's files are served `private,
  max-age=300`), and no server byte, route or envelope changed with this
  requirement; with the reader's not-found flag removed the API still
  lists the attachment present (red)

#### Scenario: The shell carries the guard and its notice state
- **WHEN** the served shell and the export's `index.html` are read, and the
  `<dialog>` element's markup alone is searched
- **THEN** the guard's script is there exactly once, by its marker, after
  the notice's script and before the bundle's tag, carrying the document's
  nonce when it has one and none when it has none; its body names the
  fetch it wraps, the path it scopes, the ok test, the storage's envelope,
  the event's name and the consumed rejection, and names neither the open
  guard's predicate (the host beside `window.open`) nor the notice's
  marker nor a script's closing tag; the notice's script carries the
  event's name too; the mirror comparison strips the guard's script
  REQUIRED PRESENT; the `<dialog>`'s markup carries the four new strings
  verbatim and the standing four, and the banned list finds nothing in
  it; the nonce is on six inline scripts and the shell carries seven
  script tags; with the guard dropped, late, unnonce'd, its event's name
  drifted, or a copy edited, each red
