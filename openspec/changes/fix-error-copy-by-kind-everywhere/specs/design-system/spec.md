# design-system Specification (delta)

## ADDED Requirements

### Requirement: A failed load's copy is derived from the thrown value by one shape
Every host of `TorErrorState` SHALL derive the state's `message`,
`guidance` and `correlationId` from the THROWN value of its failed load
through the one error-copy helper's kind table (`loadFailureCopy` in
`lib/errorText.ts`), by ONE shape: the host keeps the thrown value and
derives the copy from it (`useErrorCopy`, the composable: a holder for
the thrown value, the derived copy, a way to record and a way to clear —
the projects store's getter is the same shape in a store), never a
message flattened at the catch, never a literal hint or a literal
operation handed to the state. (The one standing exception is a surface's
own credential sentence the shell spec names as truer than the
reachability hint — the storage view's admin-plane pair on a 401 and a
403; the styleguide's exhibit is a showcase, not a host.) Each host SHALL
name its operation once, as the composable's `what` ("<Thing>
unavailable", sentence case). Two calls of the composable SHALL share no
state. The chapter (`web/styleguide/TorErrorState.md`) SHALL document the
shape and SHALL carry no sentence deferring the kind to another change.

#### Scenario: A host keeps the thrown value
- **WHEN** a host's read fails with a 500 carrying the correlation
  sentence and the host recorded the thrown value
- **THEN** the state renders "server error (500)" under its `what` with
  the id line; with the host flattening the value to its message before
  the helper, the id line is lost and the pin fails

#### Scenario: Two hosts on one page fail independently
- **WHEN** two components on one page each call `useErrorCopy` and only
  the first's read fails
- **THEN** the first renders its error state and the second renders
  none; a holder shared between the two fails the pin

#### Scenario: A thrown value with no status
- **WHEN** a host's read fails with a thrown value that carries no HTTP
  status and its own guidance
- **THEN** the state renders "<what>: <the message>" with the guidance
  verbatim and no reachability hint; with a thrown value that carries
  none, the message alone and no hint; with the carried guidance dropped
  or an invented hint worn, the pin fails
