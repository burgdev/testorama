# journey-battery Specification (delta)

## MODIFIED Requirements

### Requirement: The fetch guard judges a failure by its kind
Every journey's fetch guard SHALL judge a failure by its kind. The
guard (`collectFetchFailures` in `web/tests/journey/helpers.ts`) SHALL
count as a failed fetch: an HTTP status of 400 or more (except the
designed probes the helper names), a request that failed for a server or
network reason (its own error text — a refused connection, a failed
request, an unresolved name), or a page error. A CANCELLED request —
`net::ERR_ABORTED`, the text Chromium gives a client-side cancellation (by
its construction: a navigation's cancel of what was still in flight, an
`AbortController`, a teardown — any method, any URL) — SHALL NOT count: it
is not a server or network failure. The
exemption SHALL match that full text and nothing else, and SHALL be
pinned by negative controls that stage a refused and a failed request and
read the guard's list by name (`fetchGuard.e2e.ts`).
A positive control SHALL stage a cancelled request on an API URL
(`route.abort('aborted')`, witnessed on `requestfailed` as exactly that
text) and read the guard's live list free of it; the same cell SHALL read
the exemption exact: the text with a suffix, or behind one, given to the
collector, is counted.

#### Scenario: A navigation-cancelled request does not fail a cell
- **WHEN** a journey leaves a page by `goto` while that page's requests
  are still in flight, and the harness reports them on `requestfailed`
  as `net::ERR_ABORTED`
- **THEN** the guard records none of them and the cell's `clean` holds

#### Scenario: A refused connection fails a cell
- **WHEN** the events stream's request is refused at the route level
  (`net::ERR_CONNECTION_REFUSED`) or an API request fails
  (`net::ERR_FAILED`)
- **THEN** the guard records it by name with its text, and a cell
  asserting `clean` reds

#### Scenario: A cancelled API request is exempt, and only by its exact text
- **WHEN** an API request is aborted at the route level and the harness
  reports it on `requestfailed` as `net::ERR_ABORTED`
- **THEN** the guard's list does not name it, while the collector, given
  the same text with a suffix or behind one, records it

#### Scenario: A cell's own staged answer is read by name, never exempted
- **WHEN** a journey stages a condition whose designed answer is an HTTP
  status of 400 or more that the PAGE itself fetches (the embedded
  report's own download of an attachment removed behind the ledger's
  back, answered by the storage's not-found inside the lazy law's window;
  `awesome-trace-opener.e2e.ts`, its `attachment-download-refused`,
  `attachment-refused-in-modal` and `attachment-guard-scope` cells)
- **THEN** the cell reads the guard's live list (`fetchFailures`) and
  asserts it equals exactly the lines its staging designed (each refused
  read's status, method and URL, and the routed status it staged), never
  `clean`, and `DESIGNED_PROBES` gains no entry for it (the helper's
  exemptions are the product's standing contracts, never one cell's
  staged condition); with the shell's refusal leaving an uncaught error
  in the page the list carries a PAGEERROR line and the cell reds
