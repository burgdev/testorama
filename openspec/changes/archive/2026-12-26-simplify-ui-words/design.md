# simplify-ui-words: design

Words only. Read at `main` `49e7000e`. The product truth is `PRODUCT.md` ("Who
it's for", "Core value props"); the copy law is `DESIGN.md` ("every word earns
its place; errors say what happened + what to do next") and "The copy laws" of
`web/STYLEGUIDE.md`.

## 1. What the check against the code found

| Claim | What the code does | Effect |
|---|---|---|
| Metrics "Strict: Only allowlisted dim keys are accepted." | `DetectAndParse` uses the mode for one thing: JSON that is not marked as metrics is read in Auto and skipped in Strict. Unlisted keys stay on the points (`DimClass`) in both | the hint is false; section 2.4 replaces it |
| Metrics "Auto: Known dims ride the ingest envelope automatically." | Auto finds metrics in CSV and JSON attachments | the same |
| "Attachments" as the name of the org total (UX26's cure) | `GlobalUsage` sums the whole blob ledger: attachments, run artifacts, comment attachments and space icons (`blobledger.Referrers`). A project's figure (`ProjectUsageAll`) is attachments alone | the label stays short; the tooltip names the rest |
| "Name the session from the browser and let the reader rename it" (UX28) | an unnamed session reads "unnamed device" in Sessions; the page has no rename | not a word; the field stays (section 6) |
| "Personal API keys live in Settings" | they are in Preferences (`PreferencesView`, Access tokens) | the sentence goes |
| "the users settings page lists them" (adding a reviewer) | Settings has no such topic (`TOPICS`) | the half sentence goes |

## 2. The sentences

"Old" is the source's text; line breaks are joined, `{…}` is a value. A string
of a named file that is not in a table stays.

### 2.1 Storage (`StorageView.vue`), lot 1

| Where | Old | New |
|---|---|---|
| Description | External blobs and database bytes, per org and project, from the hourly usage rollup: every figure is the rollup’s as-of state; uploads landing since then appear on the next sweep or a refresh, never by aggregating the ledger live | What is stored, in total and per project. Updated hourly. |
| Stamp, tooltip | the usage rollup’s last write: the data’s age | When these figures were last updated |
| Stamp, tooltip, no snapshot yet | no rollup yet: figures answered live | Counted just now |
| Figure 1, label | Org blobs | Attachments |
| Figure 1, note | union of distinct blobs, dedupe-aware | each file counted once |
| Figure 1, tooltip | (none) | {exact bytes} bytes. Includes run artifacts, comment attachments and space icons. |
| Figure 2, note (label "Pinned" stays) | pin-protected, counts toward quota | kept forever, counts toward the quota |
| Figure 3, note (label "Database" stays) | whole DB, {method} | the whole database |
| Figure 3, tooltip | (none) | {exact bytes} bytes, measured by {method} |
| Figure 4, label | Rows | Test results |
| Figure 4, note | {n} live attachment refs | with {n} attachments |
| Quota, none | no quota configured | No quota set |
| Quota bar, name | quota use {…} | Quota used: {…} |
| Quota flag | quota unreachable: keep rules or pins protect everything deletable | Over quota: everything left is pinned or protected by a keep rule |
| Retention, label | Retention ladder | Kept for |
| Rungs 1 and 2 | large attachments; attachments | stay |
| Rung 3 | raw, passed | raw files of passed tests |
| Rung 4 | raw, failed | raw files of failed tests |
| Rung 5 | result grace | more for test results |
| Rung 6 | run rows | test runs |
| Rung 7 | access grace | after the last view |
| Rung 7 at 0 | off access grace | no extra time after a view |
| Each rung, tooltip | (none) | its key, e.g. `access_grace_days` |
| Sweep, label | Next sweep | Next cleanup |
| Sweep, value | ~in {n} h (daily at {time} local, estimate) | in about {n} h, daily at {time} server time |
| Sweep, past | ~past due (daily at {time} local, estimate) | due now, daily at {time} server time |
| Sweep, no fixed time (`TESTORAMA_GC_AT=off` sends an empty one) | ~in {n} h (daily at  local, estimate) | in about {n} h |
| Projects, note | Per-project blob bytes are dedupe-aware per project and NOT additive: a blob shared by two projects counts in each row, once in the org total. DB bytes per project are estimates ({method}). | A file used by two projects counts in both, so the rows do not add up to the total. Database sizes per project are estimates. |
| Heads | Blobs; DB, estimated; Rows | Attachments; Database (estimate); Test results |
| Trend, name | {project} blob bytes | {project} attachments |
| Retention cell | org default | default |
| Phone row | {…} blobs; no blobs | {…} attachments; no attachments |
| Phone row | {…} DB; no DB bytes | {…} database; no database size |
| Phone row | {n} rows | {n} test results |
| Phone row | org retention | default retention |

The two label laws stay COPY, as the storage spec says, in plain words; only
the probe's name goes to a tooltip. "as of", "live figures", "no snapshots yet",
"shortened" and "Storage analytics unavailable" stay: the docs, the storage spec
or the error table quote them.

### 2.2 Sign in (`LoginView.vue`), lot 1

| Where | Old | New |
|---|---|---|
| Under the button | The session token is stored in this browser only and sent as a Bearer credential. Personal API keys live in Settings. | (removed, with its paragraph) |
| Third field | Device label (optional) | Device name (optional) |
| Third field, example | ci-laptop | Work laptop |
| Refused with 401, line 1 | login failed (the server's) | Login or password is wrong |
| Refused with 401, line 2 | check the login and password (the account may also be disabled or have no password set) (the server's) | If they are right, the account may be disabled or have no password. Ask an admin. |

"or have no password" goes beyond the review's words: an account made by single
sign-on has none, and its owner would try the same password forever. The pair
never says which of the causes it is, as the server does not.

### 2.3 Keyboard help and the card, lot 1

| File | Old | New |
|---|---|---|
| `keys.ts` | Command palette (reserved), under Ctrl+k | not listed; the binding stays registered and reserved |
| `TestRunCard.vue` | explicit | nothing, as in the report and the runs table; another finish reason stays |

### 2.4 Settings, lot 2

| File | Old | New |
|---|---|---|
| `SettingsView`, description | Scopes stack global → space → project; explicit beats inherited. Topics stay in place at every scope. My account is yours alone. | A project uses its own value, then its space's, then the global one. |
| `SettingsView`, no project (every section) | Settings at the project scope need a project: ingest a first testrun to create one, or work at the global scope meanwhile. | Upload a first test run to create a project, or change the global settings. |
| `SettingsView`, the "No projects yet" branches inside Detectors, Detection policy and Milestones | three more texts with "ingest a first testrun" | (removed: the row above answers first in every section, so no reader can reach them) |
| `InheritableSetting` | the key on its own line, e.g. grouping_options | the `title` of the setting's name; no visible line |
| `ReportDefaultsForm`, paragraph | How test results group in reports. The Flat list is always offered regardless; every tab here is hide-able, all of them too (only Flat stays). Every change saves at once. | How reports group test results. The flat list is always there. |
| `ReportDefaultsForm`, tabs | Which tree tabs reports render, in order. | The tabs a report shows, in this order. |
| `ReportDefaultsForm`, hierarchies | Levels autocomplete from this project's label registry; a result missing a mid-level key attaches under its nearest known parent (no Unknown nodes). A completed hierarchy joins the tabs above. | Each level suggests this project's labels. A finished hierarchy becomes a tab above. |
| `MetricsSettingsForm`, paragraph | Whether metric dims ride ingests, and which dim keys are accepted. Identity dims partition series; breakdown dims annotate points. Every change saves at once. | Which metrics Testorama reads from the files your tests attach. |
| `MetricsSettingsForm`, Off | No metric dims are extracted from ingests. | Reads no metrics. |
| `MetricsSettingsForm`, Auto | Known dims ride the ingest envelope automatically. | Finds metrics in CSV and JSON attachments. |
| `MetricsSettingsForm`, Strict | Only allowlisted dim keys are accepted. | Like Auto, but skips JSON that is not marked as metrics. |
| `MetricsSettingsForm`, table | Dim key; Class | Column; Use |
| `MetricsSettingsForm`, choices | identity (partitions series); breakdown (annotates points) | Identity: a line per value; Breakdown: a note per point |
| `MetricsSettingsForm`, field | dim key (envelope/CSV column name) | Column name |
| `MetricsSettingsForm`, error | A dim key is required before this row saves. | Enter a column name to save this row. |
| `MetricsSettingsForm`, button | Add dim | Add column |

The names a screen reader hears follow in the same file: "Dim key {n}" is
"Column {n}", "Dim class {n}" is "Use of column {n}", "Remove dim" is "Remove
column". "Identity" and "Breakdown" stay the words: the metrics guide teaches
them. The other sections' paragraphs are `simplify-settings-sections`'
(section 6).

### 2.5 Milestones, lot 2

| File | Old | New |
|---|---|---|
| `MilestonesView`, form | Ingest auto-materializes milestones from source rules on first sight (the `milestone` property key by default); creating here is the operator path (origin manual). | Milestones also appear by themselves when a run names one (in its `milestone` property by default). |
| `MilestonesView`, empty | They appear automatically once a run carries the milestone source-rule property, or create the first one here. | They appear by themselves when a run names one. You can also create one here. |
| `MilestonesTable`, Readiness cell | no case data | the empty mark with its screen-reader word "none"; the cell's tooltip stays |

The Verdict chip keeps "no case data": it is the one a phone row shows too.

### 2.6 Keep forever, lot 3

| File | Old | New |
|---|---|---|
| `TestRunReportView`, toast | Run pinned: exempt from the retention sweep | Kept forever: cleanup will skip this run |
| `TestRunReportView`, toast | Run unpinned: the retention ladder resumes at the next sweep | No longer kept forever: the next cleanup includes this run |
| `TestRunReportView`, dialog | The retention ladder resumes at the next sweep; a layer past its TTL goes then. Pinning again before that sweep restores the protection. | Cleanup can delete this run's data once it is past its keep time, or sooner if storage is over quota. Choose Keep forever again to protect it. |
| `TestRunReportView` and `RunTriage`, tooltip | pinned: exempt from the retention sweep and quota tiers; pinned bytes still count toward quota | Kept forever: cleanup skips this run. Its files still count toward the quota. |

### 2.7 Test case, lot 3

| File | Old | New |
|---|---|---|
| `CaseMembersPanel`, field and its name | user id | User id |
| `CaseMembersPanel`, toast | Enter a user id (the users settings page lists them) | Enter a user id |
| `CaseCommentsPanel` | comment; posting… | Comment; Posting… |
| `TorMarkdownEditor` | attach ({n}/{max}) | Attach ({n}/{max}) |
| `TorMarkdownEditor`, tooltip | attach up to {max} files, 4 MiB each | Attach up to {max} files, 4 MiB each |

## 3. Rulings

- **R1 What a sentence is for.** It says what the reader sees or can do. How the
  server gets there belongs in the docs. Why: `PRODUCT.md` names a QA lead
  first, and the operator has "Watch usage" and "Retention" in the docs.
- **R2 The method and the key go to the tooltip.** Exact bytes, the probe's
  name, a retention rung's key and a setting's key are for the few who script.
  A tooltip does not open on a phone or by keyboard, so nothing a reader needs
  to act on may live only there. The setting keys are also in the docs.
- **R3 A server sentence is the server's.** Its words serve the UI, the CLI and
  the API's readers at once, and the UI shows them as sent through
  `errorText`. A server sentence that is wrong or unclear is changed on the
  server, once, for all. The UI writes its OWN sentence only where it knows more
  than the server's reader does, and then by status, never by matching prose.
- **R4 The one use of R3 here is the sign-in's 401.** On that form a 401 has one
  meaning. The Go sentence ("login failed" with its guidance) stays: API
  clients read it, and `testo login` prints its own. A 429, a 503, a network
  failure and the single sign-on claim keep `errorText`'s copy.
- **R5 Vocabulary.** `testrun` and `testcase` in code; "test run" and "test
  case" on screen, in sentence case. "First testrun" in Settings breaks that law
  today and is cured. "Keep forever" is the verb (the owner's ruling); "pinned"
  stays the state's one word on the chip, the tag and the storage figure.
  "Cleanup" is the screen's word for the retention sweep. No id changes form
  (hard rule 7). No em dash in a title or a sentence; `EMPTY_VALUE` is the one
  licensed mark, and `MilestonesTable` uses it with its spoken word.
- **R6 A note under a figure is a fragment**, in lower case as the notes are
  today. A label, a head, a button, a toast, a tooltip and a hint start with a
  capital.
- **R7 A true sentence before a short one.** Where the review's cure would be
  untrue or drop a cause the reader meets (section 1; the account without a
  password), the longer true form wins.
- **R8 No "Learn more" links here.** UX27 asks for them. A link is a new control
  with its own docs target and hit area, and the owner approves the section list
  first. The one line stands alone until then.
- **R9 "Every change saves at once" goes from the two General sections.** The
  save model is the page's own and is unchanged; an error still shows at the
  field.
- **R10 A count agrees with its noun (the fold's D1).** Section 2.1's "with {n} attachments" and phone "{n} test results" read in the singular at 1 (`pluralize`).
- **R11 The quota sentence names the live run (the fold's Q1).** It supersedes section 2.1's: "Over quota: everything deletable is pinned or protected by a keep rule, or belongs to a run still in progress."
- **R12 The dialog promises no deletion (the lot 3 review).** The next cleanup spares a run viewed within the access grace (14 days by default; the reader has just viewed it), and over quota data younger than its keep time goes too. So the dialog says what cleanup can delete and names no pass.

## 4. The evidence (A18)

Every surface owes a pair, base and tip by one recipe, 1440 and 390, both
themes. The FULL form is owed where a label's length or a removed line moves the
layout.

| Surface | Form | Why |
|---|---|---|
| Storage | full | column heads and the figures' notes change width; the table must not scroll sideways at 1024 and the phone rows must not either |
| Sign in | full | a paragraph leaves the panel; shot in the refused state |
| Settings, General | full | the key line leaves every inheritable row, also on Defects, Detection policy and Labels |
| Milestones, form and list | cheap | two sentences and one cell |
| Keyboard help | cheap | one row fewer |
| Test run cards | cheap | one word fewer |
| Report, pinned tag, toast, dialog | cheap | the same elements, other words |
| Test case, comments and members | cheap | the first letter |

In every case the surface's own cell asserts the new text AND that the old one
is gone. Tooltips are asserted by attribute; a picture cannot show them.

## 5. Three lots by surface

| Lot | Product files | Tests | Count |
|---|---|---|---|
| 1 Storage, sign in, keys, card | `StorageView`, `LoginView`, `ui/keys.ts`, `TestRunCard` | `storageView`, `auth`, `nav/keys`, `uploadingState` | 8 |
| 2 Settings, milestones | `SettingsView`, `InheritableSetting`, `ReportDefaultsForm`, `MetricsSettingsForm`, `MilestonesView`, `MilestonesTable` | `settingsShell`, `inheritableSetting`, `settingsProjectPlane`, `milestones` | 10 |
| 3 Keep forever, test case | `TestRunReportView`, `RunTriage`, `CaseMembersPanel`, `CaseCommentsPanel`, `TorMarkdownEditor` | `testRunReportPin`, `runsPinnedBadge`, `journey/pin.e2e`, `caseCollab`, `journey/mobileDefectsComments.e2e` (its message names "attach (0/5)"; the check stays) | 10 |

No file is in two lots. Lots 1 and 2 can run now, together or in turn. Lot 3
starts when `improve-run-view` has landed: `TestRunReportView.vue` has one owner
at a time. Each lot has its code review and its UI review; one archive follows
the last.

**Docs.** No page quotes a sentence of section 2, so no docs file is in a lot.
`database-storage.md` keeps "as of" and "live figures", which stay on screen;
`projects-settings.md` names `grouping_options`, which R2 relies on;
`metrics.md` keeps identity and breakdown. The docs' `settings-general` picture
is retaken at the landing by the docs' own generator.

## 6. Back to the queue

1. **The error hint by kind** (UX31's fourth sentence, "Check the server is
   reachable and your API key is valid (Settings)."). One constant serves a
   network failure and a 401 or 403. Splitting it is logic, thirteen spec files
   assert the one hint for a refused key, and its requirement in `web-ui-shell`
   is being modified by `simplify-filter-field`. Its own change, with these
   words: network: "Check that the server is running, then try again."; 401 and
   403: "Check your API key in Preferences, under Connection & data, or sign in
   again.". The storage page's "Storage analytics are on the admin plane" sits
   in the same requirement and goes with it: "Only admins can see storage",
   "Ask an admin for access, or use a key with the usage:read scope.".
2. **The device field** (UX28): removing it needs a name taken from the browser
   and a rename in Sessions. A feature with a server half.
3. **The storage trend** (UX26): its frame and its raw 7,113,384,579 belong to
   `MetricSparkline`, which the metrics pages share. For
   `refine-shell-and-tables`.
4. **The other Settings sections' paragraphs**, "Learn more", the section order
   and the phone strip (UX27): `simplify-settings-sections`, after the owner
   approves the list.
5. **Unassigned runs as run rows** (UX29): `simplify-phone-lists`. The New
   milestone labels that stand out of line (UX29) are a style, for
   `refine-control-look`.
6. **The people picker** for reviewers (UX31): a feature.
7. **"Bearer credential {key} (Settings manages keys)"**, the tooltip of the
   account button under an API key (`IdentityCluster`), found on the way: the
   same leak and the same wrong place. It would take lot 3
   past ten files. For the next micro: "Signed in with {key}".
8. **A docs error, found on the way**: "Retention" in `database-storage.md` says
   `0` keeps a tier forever; the server refuses to start with 0 for every tier
   but the access grace and the cold age. For the next micro.
9. **A docs gap**: the hierarchies' note loses "a result missing a mid-level key
   attaches under its nearest known parent", and no docs page says it. For the
   next micro: one line under "Report defaults" in `projects-settings.md`.
