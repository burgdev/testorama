# Proposal: fix-version-label-scope-view

## Why

The settings-sections stage-1 record (opus, Dec 28), verbatim: "At the project
scope `CaseVersionLabelForm.vue` reads the global value from an admin address;
when that is refused it treats the value as not set. A maintainer can then read
"off" while the server applies a global key (`internal/query/casedesc.go`)."

**Cause.** `CaseVersionLabelForm.vue` (`load()`) reads the global label from `GET /api/v1/settings`. The server's permission rules refuse that to every project role, project admin included, and the form treats the refusal as "not set". No other read I checked returns the value. The server still applies the global label (`caseVersionLabelTx` in `internal/query/casedesc.go`).

**It is worse than a wrong display.** For a maintainer, one click on **Manual** saves an empty value to the project. That overrides the global label and turns it off.

I checked this with a temporary unit test (API mocked, since deleted), with global `label:version` and no project value:

| Global read | Form shows | Manual saves |
|---|---|---|
| allowed (instance admin) | "Inherit from global", `label:version from global` | `label:version` |
| refused (maintainer) | "Inherit", `the built-in default` | `""` (off) |

## What changes

The master's ruling (option B): the accidental override stops now.

- A global read that did not answer is unknown, never unset. A 403 reads "not
  visible to this role", any other failure "could not be read".
- While it is unknown and the scope stores nothing, Manual saves nothing until a
  value is picked.
- The Global tab is the same component and states the same phrase.
- A reader whose global read answers sees no change.

## Rulings

- "The Manual switch persists on the switch" (add-ui-page-anatomy, design 10)
  holds only where the form knows what it would write. An unread global value
  seeds nothing.
- An explicit click on Off is a picked value: it writes the empty override. It is
  the reader's own choice, and the one way to turn the label off for a project.

## Not in this change

Showing the effective value and its source to a maintainer needs
`GET /projects/{p}/settings/effective` to carry the key: a response format and a
permission surface. The master has queued it as its own change.
