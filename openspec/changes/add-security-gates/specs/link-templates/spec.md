## ADDED Requirements

### Requirement: Link scheme allowlist
When a link template is saved, the server SHALL accept it only if its
literal prefix (before the first variable) is a URL with an `http`,
`https` or `mailto` scheme. When a template is rendered, the server
SHALL drop any resulting link whose scheme is outside that allowlist,
after variable substitution. A variable value therefore cannot turn a
link into `javascript:`/`data:`. Links that are already stored and
fail the rule SHALL be reported by `testorama doctor` (or an
equivalent admin check) and rendered as text.

#### Scenario: Script scheme on save
- **WHEN** an admin saves the template `javascript:alert(1)`
- **THEN** the API responds 400 naming the disallowed scheme

#### Scenario: Scheme injected through a variable
- **WHEN** the template `{props.link}` renders with
  `props.link = "javascript:alert(1)"`
- **THEN** the rendered link is omitted, and the value is available
  only as text
