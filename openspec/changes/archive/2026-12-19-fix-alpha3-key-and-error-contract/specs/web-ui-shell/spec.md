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
