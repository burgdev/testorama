# web-ui-defects Specification (delta)

## MODIFIED Requirements

### Requirement: Manual secondary defect links

A user SHALL attach a second defect to a result by hand (`POST
/results/{id}/defects`, detach via DELETE; triage role, audited) while automatic
matching keeps choosing one `match` link (at most one per result, enforced by a
partial unique index). Custom supplement links carry their own `custom` kind.
Re-triage SHALL move only the `match` link; `manual` and `custom` links survive.
The frozen first-match stamp (`test_results.defect_id`) is never rewritten; the
primary is read from the link kind. Tree grouping picks the primary; occurrence
recounts and auto-verify/reopen evidence count `match` links only — and the
same ruling governs EVERY occurrence surface (deliberate, review fix 12): the
defect's occurrence evidence list, the timeline's occurrence counts, the
case-runs case set, the query grammar's `testcase`/`testrun` filters, the
snapshot boundary tie and the fingerprint-claims seeding all count `match`
links only, because manual/custom rows are evidence — their surface is the
result's defect-links list (the primary first, then the evidence rows).
The `link_kind` migration SHALL name the row matching `test_results.defect_id` the
`match` (else the earliest `created_at`) and mark all other pre-existing rows
`manual`.

THE ATTACH VERB's PICKER IS A DIALOG OVER ITS LIST. The section's attach
picker (`ResultDefectLinks.vue`: the result detail's own surface and the
case view's) SHALL open through the popover engine's `dialog` kind: a
panel whose role is `dialog`, named "Defects to attach", holding the
combobox field ("Search defects to attach"), the search notes and, once
a search answers, the candidates list (in the case view a pick arms the confirm strip in the search's place); the list SHALL be the one listbox
under the panel, named "Defects to attach", its id the field's
`aria-controls` and its rows the options. The trigger's `aria-haspopup`
SHALL read `dialog`, and by the keyboard contract a Tab from the trigger
of the open panel SHALL enter the field. Measured before this change on
the report's Defects tab at 1440 and at 390 in both themes: the panel
wore the listbox role over the field and the notes, axe read
`aria-required-children` critical on the panel at open and with a
candidate, and a Tab from the trigger left the trigger and closed the
panel.

#### Scenario: The manual secondary survives re-triage

- **WHEN** a result carries a manual secondary link and re-triage moves its
  primary to another defect
- **THEN** the manual link survives the move and the occurrence recount stays
  keyed to the primary

#### Scenario: The attach picker's panel is a dialog over one listbox

- **WHEN** the attach picker is open for a triage viewer on the report's
  Defects tab at 390 with touch in each theme, at open and after a search
  answers, its panel and trigger are read by role and attribute, a Tab
  is pressed on the trigger while the panel is open, and axe scans the
  panel at every impact level

- **THEN** the panel's role is `dialog` under its name, the trigger's
  `aria-haspopup` is `dialog`, the one listbox under the panel is the
  candidates list under its own name (none at open, before a search
  answers), the Tab lands on the combobox field with the panel still
  open, and `aria-required-children`, `aria-required-parent` and
  `aria-allowed-role` read zero; with the `listbox` kind mounted again
  the panel's role and the trigger's attribute read `listbox`, the Tab
  leaves the trigger, the panel closes and the scan reads
  `aria-required-children` critical on the panel
