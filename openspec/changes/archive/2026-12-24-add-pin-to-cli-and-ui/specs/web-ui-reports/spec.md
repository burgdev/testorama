# web-ui-reports Specification (delta)

## ADDED Requirements

### Requirement: Keep forever in the report's actions menu
The report's 3-dot menu SHALL offer the retention pin beside the Hide item,
gated by the caller's principal: "Keep forever" on an unpinned run (one click,
no dialog — granting the sweep's protection needs no confirmation) and "Stop
keeping forever…" on a pinned run (an explicit confirmation dialog whose copy
names the consequence: the retention ladder resumes at the next sweep). The
menu item's label SHALL carry the state (the Hide item's own grammar — no
checkbox, no pressed state), and the dialog SHALL be the primitive's (the
hide family's shape: transient, a title question, a body sentence naming the
resumed ladder and the re-pin escape, Cancel and the action button). Both
verbs SHALL post the run's pin and unpin routes with a reason naming the
surface, answer a toast on success (the pin naming the exemption, the unpin
naming the resumed ladder), and refetch the run; an error renders through the
house error path. The control SHALL render only for a principal whose own
profile carries `testruns:write` on the run's project (admins and the
auth=none anonymous-admin inherit; the server's 403 stays the final word on
every click) — hidden, never disabled, for a reader without it. The pinned
state SHALL show on the report's sub row as a pinned tag (the pin glyph and
the word "pinned", a title sentence naming the exemption and the quota law)
in the hidden tag's own form, ungated. The report's live consumer SHALL treat
the run's pin and unpin events as a refresh of the run.

#### Scenario: Pin is one click and the state shows
- **WHEN** a principal with the run write scope opens an unpinned run's menu and picks Keep forever
- **THEN** the POST fires with the reason, the toast names the exemption, the refetched run's sub row shows the pinned tag, and the menu item reads Stop keeping forever… on reopen; an item that ignores the run's pinned state, a hard-coded label, reds the cell

#### Scenario: Unpin confirms and names the sweep
- **WHEN** the same principal picks Stop keeping forever… on a pinned run
- **THEN** the confirmation dialog opens with the title question and the body naming the resumed ladder, Cancel leaves the run pinned, and confirming posts the unpin, toasts the ladder's resumption and clears the tag; a one-click unpin with no dialog reds the cell

#### Scenario: The permission's two states
- **WHEN** the same report renders for a principal whose profile carries the run write scope on the project, and for one whose does not
- **THEN** the menu offers the item to the first and not the second (hidden, never disabled), and the sub row's tag shows for both (the state is data, not an action); an ungated item reds the cell

#### Scenario: An open view follows the pin events
- **WHEN** another principal pins or unpins the run while its report is open
- **THEN** the run's pin or unpin event on the stream refreshes the report, and the tag and the item's label follow without a manual reload; a consumer that ignores the events reds the cell
