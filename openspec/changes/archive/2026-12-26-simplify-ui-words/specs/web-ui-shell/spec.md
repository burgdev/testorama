## ADDED Requirements

### Requirement: The storage page speaks in the reader's words
The storage page SHALL name its four figures "Attachments", "Pinned",
"Database" and "Test results", and its visible text SHALL NOT name the
database's probe, blobs, the ledger, the rollup or database rows. The exact byte counts
of Attachments and Database, the probe that measured the database and the key of
each retention rung SHALL be in the tooltip of the element they explain. The
Attachments tooltip SHALL name what the total holds beside test attachments.
The two label laws SHALL stay visible text: the project rows do not add up to
the total, and a project's database size is an estimate. The retention line
SHALL read "Kept for", every rung with its number (a grace of 0 reads "no extra
time after a view"), and the next pass SHALL read as a cleanup, with its time in
server time when the server has a fixed one and without a time when it has none.

#### Scenario: An admin opens Storage
- **WHEN** the usage read answers a total measured by `page_count*page_size`
- **THEN** the page reads "Attachments", "each file counted once", "Pinned",
  "Database", "the whole database" and "Test results"; `page_count*page_size`
  and the exact bytes are in the Database figure's tooltip and nowhere in the
  visible text; the probe's name back in the note reds the cell

#### Scenario: The rows do not add up
- **WHEN** the page lists its projects
- **THEN** the text above them reads "A file used by two projects counts in both,
  so the rows do not add up to the total. Database sizes per project are
  estimates."; either half dropped, or moved to a tooltip, reds the cell

#### Scenario: No fixed cleanup time
- **WHEN** the usage read answers a next sweep with an empty anchor
  (`TESTORAMA_GC_AT=off`)
- **THEN** the line reads "in about 24 h" and nothing after it; a line that
  prints "daily at" without a time reds the cell

#### Scenario: On a phone
- **WHEN** a project without attachments is listed below 1024
- **THEN** its row reads "no attachments" and names no blob, DB or row, and
  nothing scrolls sideways at 390

### Requirement: The sign-in page says what to do next
The sign-in page SHALL NOT explain how a session is stored or sent, nor where
API keys live. When a password sign-in is refused with a 401 the page SHALL show
its own two sentences, chosen by the status and never by the server's prose:
"Login or password is wrong", then "If they are right, the account may be
disabled or have no password. Ask an admin." They SHALL NOT reveal which cause
applies. Every other failure SHALL keep the server's message and guidance. The
server's sentences SHALL stay as they are for its other clients.

#### Scenario: A wrong password
- **WHEN** the sign-in answers 401, once with the message "login failed" and once
  with another message
- **THEN** the two sentences show both times and the server's message shows
  nowhere, so the text is the same for an unknown login, a wrong password, a
  disabled account and an account without a password; a pair chosen by the
  message reds the second

#### Scenario: Another refusal
- **WHEN** the sign-in answers 429 with its message and guidance
- **THEN** the page shows that message and that guidance; the 401's sentences
  shown for every failure red the cell

#### Scenario: The form at rest
- **WHEN** the page renders with single sign-on off
- **THEN** it holds the login, the password, "Device name (optional)" and the
  button, with no text below the button

### Requirement: The keyboard help lists only keys that work
The generated keyboard help SHALL leave out a binding that is reserved for later
and never runs. The reservation itself SHALL stay in the key registry.

#### Scenario: The palette's key
- **WHEN** the keyboard help opens while Ctrl+K is reserved
- **THEN** no entry names Ctrl+K or the word "reserved", the registry still
  holds the reserved binding, and pressing Ctrl+K runs nothing; a sheet built
  without the filter reds the cell

### Requirement: A test run card names only a finish worth reading
A test run card SHALL NOT show the finish reason of a run that was finished
explicitly, as the runs table and the report do not. Any other finish reason
SHALL stay on the card.

#### Scenario: Two finished runs as cards
- **WHEN** one run finished with the reason "explicit" and one by a timeout
- **THEN** the first card shows no reason and the second shows its own; a card
  that hides every reason reds the cell

### Requirement: Milestones and test case panels use plain words
The New milestone form SHALL say that milestones also appear by themselves when
a run names one, with the default property set as code, and the empty milestones
list SHALL say the same; neither SHALL name source rules, ingest or an origin. A
milestone without case data SHALL say "no case data" once in its row, in the
Verdict; Readiness SHALL show the empty mark with its spoken word. In a test
case's comments and members the post button, the attach button and the user id
field SHALL be in sentence case.

#### Scenario: The New milestone form
- **WHEN** the form is open
- **THEN** its hint reads "Milestones also appear by themselves when a run names
  one (in its milestone property by default).", with `milestone` as code

#### Scenario: A milestone no finished run belongs to
- **WHEN** its row renders in the table
- **THEN** "no case data" is in the row once and Readiness is read as "none"; the
  words in both cells red the cell

#### Scenario: Commenting on a test case
- **WHEN** an editor opens the comments and the members
- **THEN** the controls read "Comment", "Attach (0/5)" and "User id", and adding
  a member without an id answers "Enter a user id"
