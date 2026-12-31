## MODIFIED Requirements

### Requirement: Attachments stay where they were taken
An attachment that belongs to a step SHALL be shown in that step and nowhere
else on Results. The result's own attachments SHALL be rows of the Test body
after its last step and before the error. An attachment the document repeats
at the end of the body although a step already carries it, by the same id and
the same name, SHALL be shown once, at the step.

Two attachments of one name and different contents SHALL each open their own
file: a step's attachment link SHALL name the file the step's own ref names. A
ref whose file has not arrived SHALL carry no link, never another file of the
same name. A fixture's attachments SHALL be left out of the Test body's rows by
the files the fixture's own refs name: a note of the result's own under a
fixture's name, of other contents, SHALL be a row of the Test body. A run
ingested before its refs kept their files is a known limit: there a step's
attachment of a name the result holds twice carries the first row of that name,
and the Test body lists no attachment under a fixture's name.
A second known limit: after a file is replaced under its ref, a ref of the
same name whose own file has not arrived may open the replaced file.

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

#### Scenario: Two files under one name
- **WHEN** a result has a note of its own and a step carries a note of the same
  name, of other contents
- **THEN** the step's chip opens the step's file and the result's own row the
  result's file

#### Scenario: Two steps, one name
- **WHEN** two steps each carry a note of one name, of other contents
- **THEN** each step's chip opens its own file, and the Attachments tab lists
  both, once each, in step order

#### Scenario: A file that has not arrived
- **WHEN** two steps each name a file under one name and only the first step's file has arrived
- **THEN** the first step's chip opens its file and the second step carries no chip

#### Scenario: A fixture's note and the result's
- **WHEN** a fixture carries a note and the result has one of the same name, of
  other contents
- **THEN** the fixture's node opens the fixture's file, and the result's note is
  a row of the Test body and opens the result's file

#### Scenario: A run from before
- **WHEN** a run's rows keep no file for their refs and a name is held twice
- **THEN** the step carries the first row of that name: the known limit
