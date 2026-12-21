# security Specification (delta)

## MODIFIED Requirements

### Requirement: Safe URLs in links
The SPA SHALL only render links whose scheme is allowed. Every `href`/`src` built from data (link templates, tracker links,
result links, issue URLs, attachment URLs) SHALL go through one shared
helper. The helper SHALL allow only `http:`, `https:`, `mailto:`, the
SPA's own relative paths and `blob:` URLs the SPA created itself. Any
other scheme (`javascript:`, `data:`, `vbscript:`) SHALL be rendered
as plain text. A repo Semgrep/eslint rule SHALL flag a `:href` or
`:src` binding that doesn't use the helper. This is a second layer on
top of the server-side check in the link-templates spec.

#### Scenario: javascript: link reaches the browser
- **WHEN** an API response contains a link URL `javascript:alert(document.cookie)`
  (for example from older stored data)
- **THEN** the SPA shows it as text, not as a clickable link

#### Scenario: The repository links bind through the helper
- **WHEN** the report head's commit chip and the Links section's repository links render
- **THEN** every `href` binds through the shared helper; the server refuses a `javascript:`, protocol-relative, credentialed or attribute-breaking repository address at save (never storing it), percent-encodes every run value it places in a path segment, and makes no request to the repository host
