# Track requirements and coverage

Answer the compliance question — **is every requirement tested, and did it
pass?** — without leaving Testorama. Requirements are first-class entities
per project; test cases link to them from three tiers, and coverage,
untested lists and a requirement × testRun traceability matrix fall out of
the links.

Two sources extract requirements **from the test code itself** (Allure
pytest-style):

```python
@allure.label("requirement", "REQ-42")      # label source
@allure.link("REQ-42", url="https://req/REQ-42", type="requirement")  # link source
def test_login(): ...
```

Coverage claimed in code is **reconciled at every ingest**: a case's
latest result decides which `source=code` links exist — drop the label
from the code and re-run, and the link disappears on its own. Manual and
import links are never touched by that reconciliation.

## 1. Configure extraction (per project)

`GET/PUT /api/v1/projects/{p}/requirements/config` (reads ride
`read:*`; writes need `requirements:write`):

```json
{
  "label_name": "requirement",
  "link_type": "requirement",
  "key_pattern": "REQ-(\\d+)",
  "url_template": "https://req.example.test/browse/REQ-{g1}"
}
```

- `label_name` / `link_type` are **independent toggles** — either, both or
  neither (empty string = that source off). Defaults (no row): both
  `requirement`.
- `key_pattern` normalizes matched values: with capture groups **group 1
  is the key**, otherwise the **whole match**. Values that do not match
  are **ignored and recorded** (see scan notes below) — never fatal.
- `url_template` renders the `external_url` of code-provisioned stubs. It
  uses the link-template engine plus **group vars**: `{g0}` = the whole
  match, `{g1}`, `{g2}`, … = capture groups; `{var.*}` works too.
  Absolute http(s) only, like every rendered link.

A config change applies at the **next ingest touching a case** — existing
links are not retroactively rewritten (a case re-uploaded without its
requirement label under a new config reconciles immediately).

## 2. What ingest does (source=code tier)

At case-commit, per affected case, the **case's latest result** (the same
case-plane row behind *current status*) reconciles the `source=code`
links:

- label/link **present** → upsert the link and auto-provision the
  requirement stub (`source=code`, status `draft`, `external_url` from
  the template). Stubs are **enrichable**: edit title/description/status
  freely — manual edits are preserved on every re-provision; an empty
  `external_url` fills in when a template is configured later.
- label/link **absent** (removed from code) → the `source=code` link is
  **deleted**; the requirement entity itself stays. Manual and import
  links on the same case are never touched.
- Re-ingesting identical content is a no-op (no writes, no events).

## 3. Manage requirements and manual links

```sh
# create (source=manual)
curl -X POST $API/api/v1/projects/shop/requirements \
  -H "Authorization: Bearer $TOKEN" -d '{"key":"S009","title":"Search","status":"active"}'

# enrich a code stub — edits survive re-provisioning
curl -X PATCH $API/api/v1/projects/shop/requirements/REQ-42 \
  -d '{"title":"Login","status":"active"}'

# link cases manually (or "import" for plugin/script tier)
curl -X POST $API/api/v1/projects/shop/requirements/S009/links \
  -d '{"caseIds":["c1a2…"],"source":"manual"}'
```

`source=code` links are read-only on this surface (409 on delete —
remove the label from the test code, or turn that extraction source off).

**Deleting requirements that live in code is refused the same way**: a
requirement with live `source=code` claims answers **409** on `DELETE`
(`requirement-in-code-use`) — the claim still lives in the test code, so
a delete would silently **resurrect** at the next ingest. Remove the
label/link from the code (or disable that extraction source), re-run so
the claim reconciles away, then delete. Requirements with only
manual/import links — and code-stubbed ones whose claims are already
gone — delete freely (links cascade; nothing re-creates them).

## 4. Coverage, untested lists, matrix

- `GET /projects/{p}/requirements` — RSQL list with the coverage rollup:
  `cases`, `passed`, `coveragePct` (null = never-run). Example filters:
  `filter=status==active;untested==true` (URL-encode `;` as `%3B`),
  `filter=coverage=lt=50`.
- `GET /projects/{p}/requirements/{id}` — detail (id or key): linked
  cases with latest verdicts and the claim `sources` per pair.
- `GET /projects/{p}/requirements/matrix` — the traceability grid:
  requirements × the (up to 100) testruns with linked-case results;
  cells count in-run latest results. `?format=csv` streams the export
  (`run:<external_ref>` columns, `passed/total` cells).
- Coverage % over time rides the metrics history: every finished testRun
  snapshots `requirement_coverage_pct` points — one per linked
  requirement (`dims {"requirement": key}`) plus a project aggregate
  (`dims {"scope": "project"}`) — visible in the standard metrics
  series/charts API.
- Aggregate semantics: per-requirement rows count that requirement's
  linked cases; the **project aggregate counts each linked case once**
  (distinct across all requirements — consistent with the DISTINCT-pair
  counting everywhere else). A case linked to two requirements
  contributes to both rows but only once to the project ratio.

## 5. Scan notes (why didn't my label become a requirement?)

`GET /projects/{p}/requirements/scan-notes` lists the extraction values
the `key_pattern` ignored, with occurrence counts and first/last sight.
Fix the pattern or the value; the batch itself always succeeds.

## 6. Events

Every requirement mutation writes an outbox event in its transaction —
`requirement.created|updated|deleted|linked|unlinked` — broadcast on the
SSE stream's `project.<id>` topics (`GET /api/v1/events?topics=…`), with
Last-Event-ID resume semantics like every event.

## Scopes

Reads ride `read:*` (viewer). Writes need `requirements:write` — mint an
explicit key (`POST /api/v1/admin/keys` with
`"scopes":["requirements:write"]`); no default role carries it yet, the
same posture as tracker scopes.
