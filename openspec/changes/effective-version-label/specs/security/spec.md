## ADDED Requirements

### Requirement: One instance setting is readable in a project
The project's effective-settings read SHALL disclose exactly one instance
setting, `cases.version_label`, to a reader who holds `project-settings:read` in
that project, and of it only the parsed key in force and the word naming its
source. It SHALL NOT disclose:

- another instance setting, by name or by value;
- the row's writer or its time;
- the stored text where it is no valid key: the read answers off;
- the value of a row flagged secret, to any reader: the read answers `null`;
- the instance's value where the project stores its own.

The instance's settings read SHALL stay refused to every project role, and the
effective read SHALL gain no route, scope or role. Another instance setting
SHALL join a project's read only by a change to this requirement.

#### Scenario: A viewer reads the label and nothing else
- **WHEN** the instance stores the label and other settings, and a `read:*` key
  of the project calls `GET /api/v1/settings`, then the project's effective read
- **THEN** the first answers 403; the second answers 200 with the label's value
  and source, and holds no other instance setting's name or value, no writer and
  no time; with the row sent whole the pin fails

#### Scenario: Text that is no key
- **WHEN** the instance row of that name holds a text that is no valid key
- **THEN** the read answers `""` from `global` and the text is nowhere in the
  body; with the stored text sent the pin fails

#### Scenario: A secret row
- **WHEN** the instance row holds a valid key and is flagged secret
- **THEN** a viewer and an instance admin both read `null` from `global`, the key
  is nowhere in either body, and manual revisions are still tagged; with the flag
  not read the pin fails

#### Scenario: No access to the project
- **WHEN** a reader without the project, or the service role, calls the read
- **THEN** the first gets the 404 of an unknown project and the second a 403, and
  neither body holds the label
