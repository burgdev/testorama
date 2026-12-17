# Proposal: fix-micro-2026-12-17

<change type="fix_micro" scope="tui, security, web-ui-reports, ci-release, docs">The micro of Dec 17: the third train's A19 confirmation read in both records — Sonnet's three pins (the licence gate's third leg runs the notice pin too; the shell mirror compares the nested option keys recursively; the health check's budget break is pinned), and Opus's four docs items (the health check's TLS facts; the result document's five release keys in the OpenAPI schema and the dated snapshot recut; the UI image's container port in the upgrade guide; the guard's header names the exact host comparison and the `document.open` road)</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation and config fixes of the day. A16: like
items batch into one change, a section per item, each with its own pins and
its own named mutants. A4: this spec states what each test pins and which
mutant reds; the test mechanics are the implementer's.

THE OWNER'S STANDING WORDS, carried verbatim as the brief carries them: the
owner said "Fix the open issues first ..".

THE SOURCE — the A19 batched confirmation of the third train (PR #18
`de6eff43`, #19 `19c4803e`, #20 `824e0a1c`, #21 `1aa6f31a`; `main`
`1aa6f31a` at the confirmation), read first and in full by this lane:

- Sonnet, `_work/briefs/train-confirmation-1217-sonnet.md` — "CONFIRMED, with
  three NON-BLOCKING defects (gaps in pins, no product bug found)": defect 1
  (the licence gate's third leg is weaker than its prose), defect 2 (N1: a
  dropped nested option key survives all pins), defect 3 (the budget break in
  `Check` is unpinned), and §(2)'s nit (the trailing-dot host is not refused).
- Opus, `_work/briefs/train-confirmation-1217c-opus.md` — "CONFIRMED. NO LOGIC
  DEFECT, THREE HONESTY CORRECTIONS, THREE OWNER QUESTIONS": H2 (the public
  result-document API's wire change undocumented: five keys, `allureId`
  dropped when empty), R2 and R3 (the residual risks this micro carries), and
  §(1)'s unnamed road (`document.open(url, name, features)`).
- The master's dispatch (Dec 17): the seven items, the gates, the zone.

The change is built on `56cd3024` (`main` at the dispatch; its parent
`f92a44ef`), in a private clone; the worktree is read-only.

## The items (spec-as-list — a section per item, with its source)

### 1. The licence gate's third leg runs the notice pin too (`just _sec-licenses`)

**Source**: Sonnet's defect 1 (MEDIUM-LOW): "`just security licenses` runs only
`TestVendoredInventoryPins|TestVendoredTreeIdentityMatchesInventory`, so a
removed inventory row, an altered variant licence text or an altered canonical
text keeps the GATE green (the whole suite's `TestVendoredNoticeIsGenerated`
reds in CI; the gate does not)."

**What changes**: the third leg's `-run` list gains `TestVendoredNoticeIsGenerated`,
and the leg's comment says why. The pin: `TestVendoredNoticeIsGenerated` — the
committed notice (`assets/third-party-notices.txt`) and `VENDORED.md`'s licence
table are what the generator renders from the inventory, the licence texts
(`licenses/*.txt`) and the variant files; an edit to any of them without
`go generate ./internal/reports` reds.

**The mutants (each red in the GATE now, then restored)**: a row removed from
`vendor_licenses.yml`; a variant licence text altered
(`vendor_licenses/marked@16.4.2.LICENSE`); the canonical `licenses/mit.txt`
altered.

**The letter**: unchanged. The security spec's third-leg requirement already
says the notice "SHALL be generated from that inventory", and its scenario
"A new embedded library without a row" says the gate "stays red until the
inventory is re-made and the notice regenerated" — the gate now meets that
letter (before, a re-made inventory alone turned it green).

### 2. The shell mirror compares the nested option keys recursively (`TestShellMirrorsReference`)

**Source**: Sonnet's defect 2 (LOW) and its N1: "a dropped nested option key
(`ci.*`, `executor.*`, `runSummary.*`) survives all pins … Mutant: shellCI.JobRunName
`json:"-"` → ./internal/reports whole and ./internal/server Report|Conformance both
green. orderedKeys reads the top-level keys only."

**What changes**: `orderedKeys` (the top level alone) becomes `orderedKeyPaths`:
every key path of the options document in document order — the top level's and,
under every object value (and every object inside an array), its own,
recursively (`ci.type`, …, `runSummaryByEnv.default.duration`). Ours is
compared with the release's path for path. `executor` is the one object whose
shape is ours, not the release's: its keys are pinned as landed, in order,
against a constant in the test (`name, buildOrder, buildName, buildUrl,
reportName`).

**The pin (A4)**: the options object carries the release's keys in the
release's order at every depth — the "Embedded Allure viewer" requirement's
letter (web-ui-reports), which already says so; the pin had reached its top
level only.

**The mutants**: `ci.jobRunName` dropped (`json:"-"`) — red; and, for the
executor constant, `executor.buildOrder` dropped — red; for the deeper walk,
`runSummary.duration` dropped — red.

### 3. The health check's budget break is pinned (`TestCheckSpentBudgetStopsAtTheFirstLoopback`)

**Source**: Sonnet's defect 3 (LOW) and its reading: "`URLs()/Check` second
dial: `if i > 0 && remaining <= 0 { break }` is UNPINNED (mutant `i < 0 &&`
survives the whole package). With it gone a spent budget gives
`http.Client{Timeout: ≤0}` = no client timeout, so a second loopback that
accepts and never answers hangs past the image's HEALTHCHECK --timeout."

**What changes**: one test added to `internal/healthcheck`: a wildcard target
(`0.0.0.0:<port>`) whose first loopback (`127.0.0.1`) accepts and never answers
— the whole budget is spent awaiting its headers — and whose second (`[::1]`,
the same port) is an HTTP stub that would answer 200 at once, were it asked.
The pin: the second sees no connection and no request; the failure names the
first candidate alone (`http://127.0.0.1:<port>/healthz`, the deadline) and
never `[::1]`; `Check` returns within the budget (measured: 500.3–501.3 ms
under a 500 ms budget, three times under `-race`).

**The mutant**: the break dropped (`i > 0 &&` → `i < 0 &&`) — red: "the second
loopback was asked after the budget was spent: 1 request(s)".

**The letter**: no delta. The main spec's wildcard paragraph (ci-release,
"Container image") carries the candidates' order and not the budget; the
sentence the pin enforces — "the second loopback is asked only while budget
remains" — lives in the archived design of `fix-healthcheck-names-and-roles`
(§4, The budget) and in `Check`'s doc comment. That missing letter is
returned to the queue below (the review's correction: the first text cited
that clause as the main spec's).

### 4. The health-check section gains the TLS facts (`docs-site/docs/self-hosting/monitoring.md`)

**Source**: Opus's R3 and its §(1): "`monitoring.md` says 'verified under a
name taken from …'. It never says the trust anchor is the configured file
itself, so a reader may take `(healthy)` to mean clients will trust the
certificate. The side effects (an expired certificate, or one rotated on disk
without a restart, reads unhealthy; Kubernetes needs `scheme: HTTPS`) are
absent."

**What changes**: one paragraph after the wildcard/TLS sentence: the probe
trusts the server's OWN certificate file (`server.tls.cert_file`), read afresh
at every probe — a pass proves the listener is up and speaks TLS under a
certificate the file trusts, not that clients will trust the certificate or
its hostname; an expired certificate, or a self-signed pair rotated on disk
without a restart, reads `(unhealthy)` (the server loads its certificate at
boot — `newTLSListener`'s static pair, `internal/commands/full/serve.go`: no
reload), while a leaf re-issued under the same CA chain stays `(healthy)`,
the new file still trusting the old leaf (the review's fold); restart the
server with every rotation; Kubernetes' own probe reads no certificate file
and, over TLS, its `httpGet` needs `scheme: HTTPS`. One comment line in the
Kubernetes block says the same.

### 5. The result document's API change is documented (`internal/server/openapi.go`, `api/openapi-v1.json`, the dated snapshot)

**Source**: Opus's H2 and R2: "the OpenAPI `ResultDocument` names none of the
five new keys … an outside consumer who compares `testCaseHash` with an Allure
CLI report's value gets a different meaning under the same name (ours is a case
id; the CLI's is md5 of `testCaseId`) … `testCase.allureId` is dropped when
empty, unannounced."

**What changes**: `ResultDocument` gains the five keys the vendored viewer's
release names, each with its type and its meaning (read from the synthesizer,
`internal/reports/synthesize.go`: `resultIdentity`, `testCaseOf`,
`hasRetriesStatusChange`, the result detail's writer):

| key | type | meaning as Testorama writes it |
| --- | --- | --- |
| `testCaseHash` | string | Testorama's case id under the release's key name — NOT Allure's md5 of the adapter's `testCaseId`; it equals `testCase.id`; an opaque key the viewer echoes into fetch paths |
| `parametersHash` | string | the release's own derivation: the md5 of the canonical parameter string |
| `retryHash` | string | `testCaseHash.parametersHash` — the address of the result's env-group file |
| `environmentHash` | string, nullable | always null: one environment (`default`), whose hash the release leaves unset |
| `retriesStatusChange` | boolean | the current status and an earlier attempt's status are both among failed, broken and passed, and differ |

`testCase`'s object and `allureId` descriptions state that an empty
`testCase.allureId` is omitted (the CLI omits the key when there is none).

`api/openapi-v1.json` is regenerated (`./devtool openapi`: +24 −3 lines — the
five properties and the three `testCase` descriptions, nothing else) and the
dated snapshot `docs-site/static/openapi-specs/2026-11-09.json` is recut by the
documented law (`scripts/docs-versions-check.mjs`: while no shaper CLI exists,
the dated artifact is the canonical spec as of its cut date — copy the canonical
over the dated; the recuts `cf7f01ed` and `13a53bad`): byte-identical again.

**The pins**: `TestOpenAPIGolden` (the artifact is the emitter's) and
`TestDeleteGroupOpenAPIDeclaresFilterCascadeAndDocsMatch` (the dated snapshot
equals the generated document) — both green; both red with the pre-change
artifacts put back (`openapi_test.go:42`, `:134`). The alpha amendment
(api-platform): an intentional change regenerates the goldens under review; no
dated version is cut.

### 6. The upgrade guide names the UI image's container port (`docs-site/docs/self-hosting/upgrade.md`)

**Source**: Opus's §(1) on the licence plan and the docs against the PR bodies
(the hardening change `fix-image-hardening-2026-12-16`, PR #17, moved the UI
image's listen port from 80 to 8080 — `docker/nginx-default.conf`, uid 101 —
after the last tag `v0.1.0-alpha.1`, which still listened on 80); the master's
item.

**What changes**: one paragraph under "The basic upgrade": upgrading
`testorama-ui` from `v0.1.0-alpha.1` or earlier moves its container port from
80 to 8080 (the image runs unprivileged now); the Compose examples keep the
host port (`8090:8080`); a port mapped by hand (`-p HOST:CONTAINER`, a
Deployment's `targetPort` or `containerPort`) must name 8080 on the container
side.

### 7. The guard's header names the exact host comparison and the `document.open` road (`internal/reports/shell.go`)

**Source**: Opus's R4 and §(1): "The untaken roads … **The trailing dot and
`new String("")`**: in PR #19's body as queued micro items. They are not in the
design or in the guard's comment. **Not named anywhere:** the three-argument
`document.open(url, name, features)`, which runs the native window-open steps
and bypasses the guard. The bundle has zero uses today."; Sonnet's §(2) probe:
`new URL('https://trace.playwright.dev./').hostname` is `"trace.playwright.dev."`
(the dot kept; also `%2e`) — not refused (strict equality); unreachable for the
hand-off, which does `window.open("", "_blank")` FIRST and needs that returned
window.

**What changes**: `openGuardScript`'s header comment (the guard's, above
`openGuardBody`) gains one sentence at the end of THE RULE: the host is compared
exactly — a trailing dot, or a per-cent dot, is not refused (unreachable for the
hand-off, which needs the refused empty-destination window); and
`document.open(url, name, features)` is a native road the guard does not cover
(the shipped bundle never uses it — this lane's read of the vendored bytes:
five open sites, each a string literal or a string value; the one `new String(`
is a clone helper's, nowhere near an open). A comment: no served byte moves.

## Spec deltas (the ruling)

ONE delta, `tui` :: `The result-document API`, through the rooted assembler
(`micro-1217-logs/build-deltas.py`, not committed; a copy of the hc-names lane's,
re-rooted). The requirement's letter names no key, so it is **carried whole**
and gains **one scenario** ("The OpenAPI schema names the release's identity
keys"): the previous letter is cut from the root's own history
(`56cd3024:openspec/specs/tui/spec.md`, 83 words), the span is a pure
insertion after the block's last line, asserted to occur exactly once, and the
gate line reads `declared spans 1, replaced words 0 (declared), lost words 0`
(165 words as the lane built it, 168 after the review's fold, which splits the
scenario's THEN into two bullets). The root spec is not this change's to edit;
the delta is re-derived into it at the archive.

No other letter changes: items 1, 2, 3 and 5's second half are pins and
artifacts that bring the tree to letters already written (the security
third-leg scenario, the mirror's "keys and order" at every depth, the wildcard
budget clause, the fixture gate's alpha amendment); items 4, 6 and 7 are docs
and a comment.

## The pins and the mutants (each red, then restored)

| Pin | Red by |
| --- | --- |
| the GATE on a removed inventory row (`just _sec-licenses`) | `ansi-to-html@0.7.2`'s row deleted: `TestVendoredNoticeIsGenerated` at `vendor_inventory_test.go:137` (and `:164`, the table) — the OLD leg green by hand on the same mutant |
| the GATE on an altered variant licence text | one line appended to `marked@16.4.2.LICENSE`: `:137` — the OLD leg green |
| the GATE on an altered canonical text | one line appended to `licenses/mit.txt`: `:137` — the OLD leg green |
| the nested key paths (`TestShellMirrorsReference`) | N1 `ci.jobRunName` → `json:"-"`: `shell_mirror_test.go:82` ("at 18: got `ci.jobRunBranch`, want `ci.jobRunName`") |
| the executor constant | N1b `executor.buildOrder` → `json:"-"`: `:85` |
| the deeper walk | N1c `runSummary.duration` → `json:"-"`: `:82` |
| the budget break (`TestCheckSpentBudgetStopsAtTheFirstLoopback`) | the break dropped (`i < 0 &&`): `healthcheck_test.go:424` ("the second loopback was asked after the budget was spent: 1 request(s)") |
| the OpenAPI artifact and the dated snapshot | the pre-change artifacts put back: `openapi_test.go:42` and `:134` |

## What the brief was silent on, and this lane's decision (for the review)

- **`executor`'s shape is not the release's** (item 2). The brief says
  "`executor`'s VALUES are per-run, its KEYS are not" and names it among the
  objects to walk; the release's executor carries `type` and `reportUrl`
  (executor.json's fields) besides ours, so a path-for-path comparison with the
  release reds on the untouched tree (41 paths against 43). A product change
  (two keys on `shellExecutor`) is not a micro item: its keys are pinned as
  landed against the constant, the divergence is named in the test, and the
  item is returned to the queue below.
- **`new String("")` is not in item 7's sentence**: the brief's line names the
  trailing dot and `document.open`; Opus's R4 names `new String("")` beside
  them. The sentence states what it states truthfully; the third road is
  returned to the queue, not absorbed.
- **`environmentHash` is an explicit `nullable: true`** in the schema (the
  precedent at `openapi.go`'s `coveragePct`), not the bare description word
  the neighbouring nullable fields use: its type IS "a string, always null
  today".
- **Item 4's placement**: its own paragraph after the wildcard/TLS sentence
  (the section's one TLS passage), plus one comment line in the Kubernetes
  block; item 6's: a paragraph under "The basic upgrade", naming the last tag
  that listened on 80 so the line stays true after the next tag.
- **The GATE's mutants ran the whole recipe** (`just _sec-licenses`, its three
  legs) once each, and the OLD leg's command line by hand once each on the
  same mutant, to show the gap on this tree's own bytes.
- **Two conduct notes**: one `git checkout -- shell.go` restoring item 2's
  mutant also undid the uncommitted item 7 (the hazard the lane-worker skill
  records) — re-applied, and every later restore went through a kept copy; the
  first `./devtool openapi` failed on a compile error of this lane's (type
  elision in an `any` element) after the redirect had truncated the artifact —
  the artifact restored from git (it carried no edit of this lane), the
  literal fixed, the recipe re-run.

## Returned to the queue (named, never dropped)

- **The executor object's shape**: `shellExecutor` carries neither the
  release's `type` nor its `reportUrl`; either the two keys are added (the
  per-run values are the run's to give: `executor.type`, the report URL) or
  the difference joins a deviation list — product code, its own change.
- **`new String("")` as a destination**: the empty check is `url === ""`; a
  String object falls to the URL parser, which reads it as the document's own
  URL — not refused; the shipped bundle never passes one. A comment line with
  item 7's, or a `String(url)` before the empty check — the master's call.
- **The wildcard budget sentence in ci-release**:
  `openspec/specs/ci-release/spec.md` ("Container image") states the two
  candidates' order and not the budget (so since the hc-names archive); one
  sentence after it — "One timeout SHALL cover every attempt: a later
  candidate SHALL be asked only while budget remains" — through its own
  delta; the law stands in the archived design (§4) and in `Check`.
- Opus's O1–O3 and R1, R5–R8: the owner's questions and the other residual
  risks, untouched here.
