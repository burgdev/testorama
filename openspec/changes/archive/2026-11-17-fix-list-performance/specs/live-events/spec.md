# live-events Specification

## ADDED Requirements

### Requirement: The shared live transport defaults to the platform fetch

The web client's shared live connection (the fetch-based SSE
transport) SHALL use the platform `fetch` when no test fetcher is
injected: a healthy deployment MUST reach the SSE stream on first
connect, and the polling fallback MUST engage only after genuine
transport failures (proxy-stripped streams, server down), never
because no fetcher was provided. Injected fetchers keep precedence
(tests and sandboxed environments).

Rationale (fix-list-performance F1): the store required an injected
fetcher but no production caller passed one — every live page's
`connect()` threw synchronously, four instant "failures" tripped the
poll fallback within ~2s, and every open tab refetched the full runs
list every 3s forever (38 identical list GETs measured in 64s on an
idle page; at the review's bar scale each poll costs 347–625ms of DB
time — PG-3).

#### Scenario: SSE-first with no injected fetcher

- **WHEN** a consumer subscribes without a fetcher and the events
  endpoint is reachable
- **THEN** the connection uses the platform fetch, reaches conn=live,
  and no poll timer is created

#### Scenario: The poll fallback still guards broken streams

- **WHEN** the events endpoint genuinely fails repeatedly
- **THEN** the fallback poll engages exactly as before (re-probing
  SSE every 5th tick), and recovers to SSE when the stream returns
