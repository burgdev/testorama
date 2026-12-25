## MODIFIED Requirements

### Requirement: One shared not-found / error state for resources

Every surface whose resource failed to load SHALL render the one shared
component (a test run, a test case, a defect, a project are all in scope): the ONE shared `ResourceState`
component instead of a per-surface variant: the EmptyState grammar
(watermark, title, hint) with the page's h1 and a back link to the
section list. The mode derives from the captured error's status
(`errorStatus` in errorText.ts): a 404 renders "[Kind] not found"
with an honest hint and NO retry (retrying a missing resource is
pointless); any other failure renders "[Kind] did not load" with the
message and guidance copy plus BOTH the retry and the back link. A
declarative mount with no captured error (the router-level 404) renders
the not-found posture with its explicit title and hint. List-level
failures that are not missing resources keep their list error state
with retry (a failed runs list is an outage, not a missing run), save
for a filter the server cannot read: asking again returns the same
refusal, so that state offers Edit filter and Clear filter in Retry's
place (openspec simplify-filter-field, "A list whose filter cannot be
read offers Edit and Clear").

THE COPY OF THE PROJECTS LIST'S FAILURE IS BY FAILURE KIND, composed through
the one error-copy helper (`errorText.ts`) — the two projects-list states
are the ones that wore a literal key hint; every other list-level failure
keeps the copy it shows today and owes the kind in its own change: a
network failure (status 0) and a 401 or 403
keep the reachability hint ("Check the server is reachable and your API
key is valid (Settings)."); a 5xx reads "server error" in the title, shows
the correlation id the server sent — read from the message's "correlation
id <id>" sentence, shown whole as sent — and never wears the API key hint:
with an id the hint is to quote it; without one the server's own guidance,
or, when it sent none, a retry-and-report sentence; a failure with no
status keeps its message and wears no hint; any other 4xx keeps its own
message and its own guidance. No view hands the state a literal API key
hint. The projects list (`DashboardView`, `SpaceView`) SHALL derive its
error state from the kind; the store keeps the thrown value, never a
flattened message.

THE KIND IS EVERY `TorErrorState` HOST'S (fix-error-copy-by-kind-everywhere:
the debt the paragraph above names, paid). The eleven other `TorErrorState`
hosts — `TestRunsView`, `CasesView`, `DefectsView`, `MilestonesView`,
`StorageView`, `CustomPatternsSection`'s two states, `ResultDefectLinks`,
`DetectorsSection`, `DetectionPolicyForm`, `UnassignedRunsLane`,
`MetricHistoryPanel` — SHALL derive their copy from the kind through the
same helper by the one shape the design-system spec states (the thrown
value kept, the copy derived, the operation named once as the `what`:
"<Thing> unavailable"), so on a 5xx each reads "server error (<status>)"
with the correlation id whole as sent and never names the API key, a
network failure and a 401 or 403 keep the reachability hint, and a 4xx
keeps its own message and guidance, save for the `filter` kind (a 400
whose code is `bad-filter` or `unknown-field`), whose title is "This
filter cannot be read" and whose guidance is the server's reason
(openspec simplify-filter-field). What yields to the table: a literal
guidance that named no next step a reader can take (the milestones
list's and the unassigned lane's developer notes), a title's claim about
the server's mounting that the server no longer answers (a 404 on the
milestones list reads the client kind), a local fallback hint (the
storage view's "retry is safe") and the literal guidance that carried the
operation while the title carried the server's message (the custom
patterns list, the plugin switches, the result's defect links). What
stands: a surface's own credential sentence that is truer than the
reachability hint — the storage view's admin-plane pair on a 401 and a
403, verbatim. A host whose failed refresh keeps rows on screen SHALL
feed its inline stale note the server's message alone, as before (the
note is the one-line strip's own contract, not this rung).

#### Scenario: An unknown test run

- **WHEN** a user opens the report of an id no run matches
- **THEN** the page renders the resource state with the h1 "Test run
  not found", an honest hint, a back link to Test runs, and no Retry
  button

#### Scenario: A failed load that is not a miss

- **WHEN** the run fetch fails at the network level
- **THEN** the page renders "Test run did not load" with the message
  and guidance, a Retry, and the back link

#### Scenario: A 500 on the projects list
- **WHEN** the project list answers 500 with the message "internal
  error; quote correlation id 4895250ed57b when reporting this"
- **THEN** the error state reads "Projects unavailable: server error
  (500)", shows `4895250ed57b` whole between the title and the hint, the
  hint reads "Quote the correlation id when reporting this.", and no API
  key hint renders; under a 403 and under a network failure the key hint
  stays; with the kind test inverted or the hint restored on 5xx, the pin
  fails

#### Scenario: A 500 on any other error state
- **WHEN** any of the eleven hosts' own read answers 500 with the message
  "internal error; quote correlation id 4895250ed57b when reporting this"
- **THEN** the error state reads "<its what>: server error (500)", shows
  `4895250ed57b` whole between the title and the hint with the same
  `title`, the hint reads "Quote the correlation id when reporting this.",
  no API key hint renders and the opaque sentence is nowhere; under a
  network failure and a 401 the reachability hint stays (the storage
  view's 401 and 403 excepted: its scenario below) and under a 404 the
  server's own message and guidance render; with the kind test inverted
  at any host, the hint restored on a 5xx, or a host still flattening
  its message to a string (no id line under a 500), the pin fails

#### Scenario: A 404 on the milestones list
- **WHEN** the milestones list answers 404 with the server's own message
- **THEN** the list tab reads "Milestones unavailable: <the server's
  message>" with the server's guidance and no claim about the server's
  mounting; the tabs and the Unassigned lane stay live as before; with
  the old claim back the pin fails

#### Scenario: The storage view keeps its admin-plane sentence
- **WHEN** the usage read answers 401 or 403
- **THEN** the state reads "Storage analytics are on the admin plane"
  with "use an admin key, or ask for a key with the usage:read grant",
  verbatim; under a 500 the same page follows the table ("Storage
  analytics unavailable: server error (500)", the id line, the quote
  hint, no "retry is safe"); with the generic hint replacing the
  admin-plane pair the pin fails

## ADDED Requirements

### Requirement: A list whose filter cannot be read offers Edit and Clear

Test runs and Test cases SHALL show one error state in the list's place when
the server refuses the filter (a 400 whose code is `bad-filter` or
`unknown-field`): the title "This filter cannot be read", the server's reason
without its "malformed filter:" lead and without its character position, and two
verbs, Edit filter and Clear filter. No Retry SHALL be offered. The state SHALL
be the same whether the refused filter came with the address or was typed over
a loaded list: rows from the filter before it SHALL NOT stay on screen, no
"could not refresh" note SHALL show, and nothing on the page SHALL state a count
or a result for the refused filter (the header's count and its details, the
status counts, the cases overview, the export). An arriving live event SHALL NOT
ask the server again for a refused filter.

Edit filter SHALL focus the filter's text input with the filter unchanged.
Clear filter SHALL remove `filter` and `saved` from the address and keep every
choice the address holds under another key (Test cases' quick filters and
status picks, grouping, sorting); a saved filter's chip is part of `filter`
and leaves with it. After a Clear by keyboard,
focus SHALL land on the filter's text input; a Clear by pointer SHALL NOT focus
it, so no phone keyboard opens. Every other failure SHALL keep its state, its
note over kept rows and its Retry.

#### Scenario: A refused filter in the address
- **WHEN** Test runs opens with `?filter=verdict==broken` at 1440, 390 and 360
- **THEN** the state reads "This filter cannot be read" and a reason that
  starts "Invalid value" and names `verdict`, with Edit filter and Clear
  filter and no Retry, and the header shows no count; with the kind dropped
  from the copy table the state reads "Test runs unavailable" with a Retry

#### Scenario: A refused filter typed over a loaded list
- **WHEN** Test cases shows its rows and the reader types `nofield==1`
- **THEN** no row, no count, no status count and no "could not refresh" note
  is on the page, the state is the one the address gives, and the overview
  states no result; with the rows kept the count of rows reads above zero

#### Scenario: The two verbs
- **WHEN** the reader chooses Edit filter, then Clear filter, on Test runs
  with a grouping set and on Test cases with the Flaky quick filter on
- **THEN** Edit lands on the filter's text input with the condition still
  there; Clear leaves the grouping and Flaky, removes `filter` and `saved` from the
  address and the rows return

#### Scenario: A live event under a refused filter
- **WHEN** a test run arrives while Test runs shows the refused state
- **THEN** no list request is sent and the state does not flash a skeleton

#### Scenario: A failure that is not the filter's
- **WHEN** the list answers 500, or 400 with another code, with a filter set
- **THEN** the state and the note over kept rows are as before, with Retry
  and without Edit filter
