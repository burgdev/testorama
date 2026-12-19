# api-platform Specification (delta)

## ADDED Requirements

### Requirement: The opaque 500 names its correlation id in one sentence
An error the API answers as an opaque 500 SHALL be opaque and SHALL carry
its correlation id in the one sentence every writer shares: `internal
error; quote correlation id <id> when reporting this`, the id an
alphanumeric string the server logs under `correlationId`. The web shell
reads the id from that sentence and shows it as sent until the envelope
carries it as a field.

#### Scenario: The one error writer
- **WHEN** the server's one error writer answers an opaque error
- **THEN** the answer is status 500, error `internal`, and a message of
  exactly that sentence with an alphanumeric id; a reworded sentence fails
  the pin

#### Scenario: The project list's internal error
- **WHEN** the project list is forced to an internal error on its route
- **THEN** the answer is the same sentence, and the web shell's copy for
  that answer shows the id the sentence carries

#### Scenario: An upload's internal error
- **WHEN** an upload is forced to an internal error on its route, on the
  same broken-schema server
- **THEN** the answer is the same sentence from the third writer, so a
  reworded sentence in any one of the three writers fails the pin
