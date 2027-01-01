## ADDED Requirements

### Requirement: A defect's case-runs name their base in full

`GET /api/v1/projects/{project}/defects/{id}/case-runs` SHALL describe the resolved base in `base`, on
every page: `rid` and `resolved` as before, and `testrunId`, `runTitle`, `at`, `status`, `caseId` and
`caseName`, each with the meaning it has for a row or a group of `data` (`at` is the creation of the
base's testrun; `status` is the status of the result `rid` names). They SHALL be answered whether or
not the base is a row of the page, of any page, or inside the window of `runs`. For a defect with no
visible occurrence `rid` SHALL stay "", the other texts SHALL be "" and `at` 0. The route's scope and
what it hides SHALL NOT change. The OpenAPI document SHALL name the fields, and SHALL give the default
of `runs` as the route answers it, 30.

#### Scenario: A base on the page

- **WHEN** the base is a row of the answered page
- **THEN** its fields equal that row's and its group's; `at` taken from the occurrence reds the test

#### Scenario: A base outside the window

- **WHEN** the base's test has run in more runs since than `runs` asks for, by default and named by
  `base`
- **THEN** no row of the walk is the base, and its fields are answered all the same

#### Scenario: A base that is an earlier attempt

- **WHEN** the default base is the first attempt of a retried test, and its status is not the last one's
- **THEN** `status` is the first attempt's; the status of the row the rail shows reds the test

#### Scenario: A defect with no visible occurrence

- **WHEN** every occurrence of the defect is hidden
- **THEN** the answer is 200 with `rid` "" and the six fields empty
