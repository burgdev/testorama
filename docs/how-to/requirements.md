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

Coverage claimed in code is **reconciled at every ingest**, per the
project's **effective sources** (global base minus hidden + project
adds): a case's latest result decides which `source=code` links exist —
drop the label from the code and re-run, and the link disappears on its
own. Manual and import links are never touched by that reconciliation.

## 1. Configure sources (named, two planes)

Traceability extraction is driven by **named sources** with two planes:

- the **global plane** (`/api/v1/config/requirements-sources`, admin
  `config:read`/`config:write`) defines the base list every project
  inherits;
- each **project** adds its own sources
  (`/api/v1/projects/{p}/requirements/sources`, `requirements:read`/
  `write`) and may **hide** an inherited global one — hide + add only,
  never modify.

A source is one extraction rule set:

```json
{
  "name": "requirements",
  "labelName": "requirement",
  "linkType": "requirement",
  "keyPattern": "REQ-(\\d+)",
  "urlTemplate": "https://req.example.test/browse/REQ-{g1}",
  "enabled": true,
  "position": 0
}
```

- `name` is unique within its plane (409 on a duplicate); `position`
  orders the list within the plane (drag-and-drop reorders it; equal
  positions resolve deterministically by name).
- `labelName` / `linkType` are **independent toggles** — either, both or
  neither (empty string = that seam off). `enabled: false` switches the
  whole source off.
- `keyPattern` normalizes matched values: with capture groups **group 1
  is the key**, otherwise the **whole match**. Values that do not match
  are **ignored and recorded** (scan notes below) — never fatal.
- `urlTemplate` renders the `external_url` of code-provisioned stubs
  ({g0} = whole match, {g1}… = capture groups, {var.*} works too).
  Absolute http(s) only, like every rendered link.

**Default-empty**: a fresh installation seeds nothing — a new project
  extracts **no** requirements until a source exists (global inherited
  or project-owned). Extraction never runs silently. Upgrading from
  the single-config world migrates every config row to a project source
  named `requirement` and materializes the implicit default (label +
  link `requirement`) as an explicit global source, seeded once — with
  a hide for every project that had its own row, so extraction behaves
  identically across the upgrade.

The project view answers the **effective** list — globals first
  (`origin: "global"`, with a `hidden` flag), then the project's adds
  (`origin: "project"`):

```sh
# the effective list for a project
curl $API/api/v1/projects/shop/requirements/sources -H "Authorization: Bearer $TOKEN"

# add a project source (appends at the tail)
curl -X POST $API/api/v1/projects/shop/requirements/sources \
  -d '{"name":"prs","linkType":"pr","keyPattern":"PR-(\\d+)"}'

# hide an inherited global for this project (idempotent; unhide = POST …/unhide)
curl -X POST $API/api/v1/projects/shop/requirements/sources/<id>/hide
```

A source change applies at the **next ingest touching a case** —
existing links are not retroactively rewritten, but a hidden/disabled/
deleted source's `source=code` links reconcile away on the next run of
the affected cases (manual and import links are never touched).

> **Compat**: the older single-config endpoint
> `GET/PUT /projects/{p}/requirements/config` still works — GET answers
> the first effective source's fields (zero config when the list is
> empty), PUT writes the project's `requirement` source and hides the
> seeded global default. The named-sources surface supersedes it.

Sources also ride the project settings export/import
> (`requirement_sources` + `requirement_hidden` sections; hidden globals
> export and import **by name**, so docs stay portable across
> deployments).

## 2. What ingest does (source=code tier)

At case-commit, per affected case, the **case's latest result** (the same
case-plane row behind *current status*) reconciles the `source=code`
links against the project's **effective sources** (each source extracts
its own seam; claims union — the first effective source to claim a key
owns its URL template):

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
# (the detail path takes the requirement's KEY — what the source's
# keyPattern captured. With the section-1 example pattern `REQ-(\d+)`
# the key is `42`; with no keyPattern the key is the whole value, `REQ-42`)
curl -X PATCH $API/api/v1/projects/shop/requirements/42 \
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

Reads ride `read:*` (viewer). Project writes need `requirements:write`;
the **global base list** is the admin config plane — `config:read` /
`config:write` (the same scopes as link templates and trackers). Mint
explicit keys (`POST /api/v1/admin/keys`); no default role carries them
yet, the same posture as tracker scopes.
