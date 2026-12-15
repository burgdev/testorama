# api-query Specification (delta)

## MODIFIED Requirements

### Requirement: Multiplexed SSE stream
GET /api/v1/events SHALL carry all subscribed topics on one stream with canonical event
names (spec 01 registry), view-only progress events, and Last-Event-ID resume from the
event outbox.

#### Scenario: Resume after reconnect
- **WHEN** a client reconnects with Last-Event-ID within the outbox window
- **THEN** missed events for its topics are replayed in order

#### Scenario: Outbox overflow
- **WHEN** the reconnect point is older than the outbox window
- **THEN** the server emits `resume: reset` and the client refetches full state
- **AND** the reset is one event frame whose event name is `resume:reset` (one word: the name above as the wire writes it, never two), whose data
  carries the action `reset` and a reason and which carries no event id; the server emits it
  under that one name and every client — the web live store and the TUI's
  stream reader — acts on exactly that name

#### Scenario: A reconnect point above the newest retained event
- **WHEN** a client reconnects with a Last-Event-ID greater than the newest event the outbox retains (the server never issued such an id: only a removed event or a restored database puts a client there)
- **THEN** the server emits the reset frame under the same name, replays nothing, clears that client's reading position so every event written afterwards is carried to it live, and the client refetches full state and keeps applying the live frames

#### Scenario: The reset frame reaches every client
- **WHEN** the server writes the reset frame and a web live store or a TUI stream reader receives its bytes
- **THEN** that client treats the frame's event name as its signal to refetch full state and keeps streaming, and the server's frame name, the web store's name and the TUI reader's name are one constant

**Non-goal (this change):** multi-replica T2 fanout — single-node stream; the shared
outbox/Redis constraint lands with T2 (spec 05).
