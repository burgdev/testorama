# web-ui-shell Specification

## ADDED Requirements

### Requirement: The case description answers HTTP

The case description endpoints SHALL serve the landed query service
(GET/PUT + reset), gated by the case-collaboration scopes, with
the OpenAPI documenting them.

#### Scenario: The card loads

- **WHEN** the case detail opens the description card
- **THEN** GET answers 200 with the stored description and pin state
