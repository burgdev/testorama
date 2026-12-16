# api-query Specification (delta)

## MODIFIED Requirements

### Requirement: Multiplexed SSE stream
GET /api/v1/events SHALL carry all subscribed topics on one stream with canonical event
names (spec 01 registry), view-only progress events, and Last-Event-ID resume from the
event outbox. Every event the stream carries SHALL be reached however or whenever
it was written: the stream's cursor is the greatest identifier it has
seen, so every outbox identifier SHALL carry its writing millisecond as
the prefix (time-ordered, never random) and an ops alarm or a run pin or
unpin event never silences an event written in a later millisecond
(`fix-outbox-random-id-strand`). An installation that already holds events
written with a random identifier SHALL be repaired when its schema is
next migrated (at start by default; where start-up migration is off, by
the out-of-band migration, after which the live event stream resumes at
the server's next start):
every such event whose identifier sorts more than a day above the moment
it was written is removed and the stream's reading position becomes the
newest remaining event, so the next event whose identifier sorts above it
is carried to a stream opened after the repair (a genuine event a clock
wrote ahead stays the newest and holds the stream until the clock passes
it — it is never removed; a stream whose last event is a removed one
receives nothing after it reconnects either — both clients re-send that
last event id — until a reload opens a fresh stream; a separate change
resets it); the owner's call, so that no flood of stale notifications
follows: the events left behind before the repair are not sent later.

#### Scenario: Resume after reconnect
- **WHEN** a client reconnects with Last-Event-ID within the outbox window
- **THEN** missed events for its topics are replayed in order

#### Scenario: Outbox overflow
- **WHEN** the reconnect point is older than the outbox window
- **THEN** the server emits `resume: reset` and the client refetches full state
- **AND** the reset is one event frame whose event name is `resume:reset` (one word on the wire; the spaced token above names it), whose data
  carries the action `reset` and a reason and which carries no event id; the server emits it
  under that one name and every client — the web live store and the TUI's
  stream reader — acts on exactly that name

#### Scenario: A reconnect point above the newest retained event
- **WHEN** a client reconnects with a Last-Event-ID greater than the newest event the outbox retains (the server never issued such an id: only a removed event or a restored database puts a client there)
- **THEN** the server emits the reset frame under the same name, replays nothing, clears that client's reading position so every event written afterwards is carried to it live, and the client refetches full state and keeps applying the live frames

#### Scenario: The reset frame reaches every client
- **WHEN** the server writes the reset frame and a web live store or a TUI stream reader receives its bytes
- **THEN** the web live store fires every consumer's refetch advisory — the same advisory each (re)connect fires, which each view answers with its own true-up — and the TUI's stream reader signals its refetch and drops its resume cursor, and both keep streaming; and the server's frame name, the web store's name and the TUI reader's name are one and the same name

#### Scenario: An alarm or pin event never silences the stream
- **WHEN** an ops alarm is raised or a run is pinned or unpinned and a later event lands in the outbox
- **THEN** the stream carries the alarm or pin event and the later event, in writing order across milliseconds, and the cursor stays inside the time-ordered identifier range

#### Scenario: An installation that already holds randomly identified events streams again after its next start
- **WHEN** an installation holding events written with a random identifier starts after the repair
- **THEN** every such event whose identifier sorts more than a day above the moment it was written is removed, the stream's reading position is the newest remaining event, and the next event whose identifier sorts above it is carried to a stream opened after the repair (one whose last event was a removed one is not carried, reconnects included, until a separate change resets it)

**Non-goal (this change):** multi-replica T2 fanout — single-node stream; the shared
outbox/Redis constraint lands with T2 (spec 05).
