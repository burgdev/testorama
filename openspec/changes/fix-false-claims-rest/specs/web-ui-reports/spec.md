## MODIFIED Requirements

### Requirement: The search index is fetched when something reads it

The report SHALL ask for the run's search index only when the reader opens
the tag menu or a filter on a label is active, and at most once for a run
until its results change. Until the index has arrived the tag menu SHALL say
that it is loading, never that the run has no tags, and a label filter SHALL
show the rows the server returned for it, never an empty list. When the index
cannot be fetched the menu SHALL say so and offer Retry.

A report's arrival SHALL still meet a report mount that refuses the session:
after its first paint the page SHALL make one small read of the mount, whatever
the address holds, and one more when the reader switches to another run, and a refusal there SHALL be handled as every refusal of the
mount is ("A refused session shows the state, never a second redirect"). Any
other failure of this read SHALL show nothing. The refused state's Retry SHALL
repeat it. While the run is known to have no result the mount has nothing to
serve, and no road SHALL make this small read: the arrival, the switch and Retry
alike. When the first result of that run lands while it is open, the read owed
SHALL be made, once. Leaving it for another run SHALL make that run's own one
read and no other.

#### Scenario: An arrival without a filter

- **WHEN** a report opens without a filter in the address
- **THEN** no request for the search index is made, and one small read of the
  report mount is, after the first paint; the fetch on arrival reds the cell

#### Scenario: The tag menu opens

- **WHEN** the reader opens the tag menu
- **THEN** one request for the search index is made, the menu shows that it is
  loading and then the tags; a second opening makes no request

#### Scenario: A label filter is committed

- **WHEN** the reader commits a filter that names a label, the tag menu never
  having been opened
- **THEN** the index is asked for once, the rows the server returned for the
  filter are shown while it is on its way, and they match the filter once it
  has arrived

#### Scenario: The report mount refuses a live session

- **WHEN** the session is live, the report mount answers 401, and the reader
  arrived through the single sign-on return, on an address without a filter
- **THEN** the refused-session state replaces the page with the refusal's
  correlation id, though nothing asked for the index, and Retry against the
  same mount shows it again; without the small read the report stays and the
  cell reds

#### Scenario: A run with no result

- **WHEN** the report of a run with no result opens
- **THEN** no request of the page fails and the mount is not read; the read made
  whatever the run holds answers 404 and reds the cell

#### Scenario: The first result lands

- **WHEN** that run is open and its first result arrives, and then a second
- **THEN** the mount is read once and answers 200; the read skipped for good, or
  made at each result, reds the cell

#### Scenario: From a run with no result to another

- **WHEN** the reader switches from a run with no result to one with results
- **THEN** the second run's mount is read once and the first's never; a read made
  whenever the page stops knowing its run as empty reads it twice and reds the cell
