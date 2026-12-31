import Shot from '@site/src/components/Shot'

# Requirements

The compliance question: is every requirement tested, and did it pass?
Requirements are first-class entities per project; test cases link to
them, and coverage, untested lists and a traceability matrix fall out
of the links.

## Claim coverage in code

Two hooks extract requirements straight from the test code, the
Allure pytest style:

```python
@allure.label("requirement", "REQ-42")       # label source
@allure.link("REQ-42", url="https://req/REQ-42", type="requirement")  # link source
def test_login(): ...
```

Extraction runs per **named source** (Settings, Requirement sources):
a source names the label key and/or link type to read, a `keyPattern`
that normalizes matched values into stable keys, and an optional
`urlTemplate` rendering each requirement's external link. A fresh
installation extracts nothing until a source exists. Sources live at
two levels: a global base list every project inherits, plus per-project
adds; a project may hide an inherited source it does not want.

<Shot name="settings-requirements" alt="Requirement sources: the label and link sources that claim coverage">
  Requirement sources in Settings: the label and link sources that claim coverage.
</Shot>

Coverage claimed in code is **reconciled at every ingest**: the case's
latest result decides which `source=code` links exist. Drop the label
from the code, re-run, and the link disappears on its own. Manual
links are never touched by reconciliation.

## Manage requirements by hand

Code-provisioned stubs are enrichable: edit title, description and
status freely; manual edits survive every re-provision.

```sh
# create a requirement (manual)
curl -X POST "$API/api/v1/projects/shop/requirements" \
  -H "Authorization: Bearer $KEY" \
  -d '{"key": "S009", "title": "Search", "status": "active"}'

# link cases manually
curl -X POST "$API/api/v1/projects/shop/requirements/S009/links" \
  -H "Authorization: Bearer $KEY" \
  -d '{"caseIds": ["c1a2…"], "source": "manual"}'
```

Deleting a requirement that still lives in code is refused (the claim
in the code would resurrect it at the next run): remove the label
first. Requirements with only manual links delete freely.

## Coverage and the matrix

- The requirements list carries the coverage rollup per requirement:
  linked cases, passed, coverage % (null when never run), with the
  usual filters (`status==active;untested==true`,
  `coverage=lt=50`).
- The detail page shows linked cases with their latest verdicts and
  where each claim came from.
- The **matrix** is the traceability grid: requirements × test runs,
  cells counting each run's results for that requirement's cases.
  `?format=csv` exports it; its `coverage_pct` is rounded down to one
  decimal, so 100.0 means every linked case passed.
- Coverage over time uses metric history: every finished run
  snapshots `requirement_coverage_pct`, one point per requirement plus
  a project aggregate.

A case linked to two requirements contributes to both rows but once
to the project ratio.

## Scan notes

A value the source's `keyPattern` does not match is ignored and
recorded, never fatal. The scan-notes list (Settings, Requirement
sources) shows every ignored value with counts, so a pattern gap is visible
instead of silent.
