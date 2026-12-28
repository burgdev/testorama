## ADDED Requirements

### Requirement: Off on the Global tab says why it saves nothing
A click on Off SHALL send no write and SHALL show a message naming the reason,
on the Global tab of the version label's form while the global value is unread:
"not visible to this role" after a 403, "could not be read" after any other
failure. The message SHALL go when a qualifier is picked.

#### Scenario: Off after a refused or failed read
- **WHEN** the global read answered 403 or 500 and the reader clicks Off
- **THEN** the message appears as an alert and no write is sent; with the click
  left silent the pin fails
