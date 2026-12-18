# design-system Specification (delta)

## ADDED Requirements

### Requirement: TorErrorState carries a cited reference whole
`TorErrorState` SHALL accept an optional `correlationId` prop. When it is
set, the state SHALL render one line between the message and the guidance:
the label `Correlation id` and the id in the id type (`.tor-mono
.tor-nums`, on one line, never below `--tor-text-min`), the same string in
the element's `title`. The id is the server's log key, not an entity id:
it SHALL be shown whole exactly as the server sent it, never shortened,
never re-cast into a display prefix plus a tail (the entity-id registry
stays the citable kinds alone), never re-cased, and it SHALL NOT become a
copy affordance. Without the prop the state SHALL render as before, to the
pixel. The styleguide section and the chapter SHALL show and document the
prop.

#### Scenario: A 500 with a correlation id
- **WHEN** a host passes `correlation-id="4895250ed57b"` with a message and
  a guidance
- **THEN** the alert renders `Correlation id` and `4895250ed57b` in the
  mono id type between the title and the hint, the element's `title` the
  same string; with the id re-cut, re-cased, or the `title` dropped, the
  pin fails

#### Scenario: No id, no line
- **WHEN** a host passes no `correlationId`
- **THEN** the state renders exactly as before the change: the message,
  the hint when one is given, and Retry
