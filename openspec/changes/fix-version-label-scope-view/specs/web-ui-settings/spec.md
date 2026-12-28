## ADDED Requirements

### Requirement: The version label's form states a global value it cannot read
The version label's form SHALL treat an unanswered global read as unknown, never
as unset. This holds for `CaseVersionLabelForm` at the project and the global
scope: a 403 reads "not visible to this role", any other failure "could not be
read". At the project scope the global layer SHALL state that phrase, so the
inherited preview never reads "the built-in default". While the value is unknown
and the scope edited stores nothing:

- no radio of the key qualifier SHALL be checked;
- at the project scope, Manual SHALL write nothing until a value is picked: the
  preview keeps the inherited answer and the editor reads "Nothing is saved
  until you pick a value."; a qualifier with an empty key writes nothing; a
  valid key, or a click on Off, writes it;
- at the global scope, the effective note SHALL name the phrase, never "off".

Where the global read answers, the form SHALL behave as before: Manual writes
the seeded effective value at once.

#### Scenario: A maintainer's project form
- **WHEN** the global read answers 403 and the project stores no value
- **THEN** the preview reads "not visible to this role" from global; with "the
  built-in default" shown the pin fails

#### Scenario: Manual with no value picked
- **WHEN** that reader clicks Manual, then a qualifier, and commits an empty key
- **THEN** no write is sent; with the guard on the Manual switch dropped (the
  switch sends `""`) the pin fails

#### Scenario: A picked value is written
- **WHEN** that reader, on Manual, commits a valid key, or clicks Off
- **THEN** exactly that value is written to the project

#### Scenario: The instance admin is unchanged
- **WHEN** the global read answers `label:version` and the project reader clicks
  Manual
- **THEN** `label:version` is written at once

#### Scenario: The global tab, refused
- **WHEN** the global read answers 403 at the global scope
- **THEN** no qualifier radio is checked and the effective note reads "not
  visible to this role"
