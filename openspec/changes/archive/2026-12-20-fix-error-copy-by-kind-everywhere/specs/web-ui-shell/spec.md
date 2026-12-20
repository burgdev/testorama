# web-ui-shell Specification (delta)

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
with retry (a failed runs list is an outage, not a missing run).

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
keeps its own message and guidance. What yields to the table: a literal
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
