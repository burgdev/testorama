# Design: plugin-supplied tier-0 rules, proposed by a plugin, activated by a human, fenced when auto-merged

## 1. Context: what exists, verified in the tree

### 1.1 The customs model (tier-0) and its author

- `custom_patterns` (migration `00056_custom_patterns.sql`): one row
  per rule, `project_id` the tenant key, the regex pair with the
  ''-filled sides and the unique ACTIVE pair index, the optional
  `target_defect_id` (the signature ref), `priority`, `mode`
  (`replace | supplement`), the routing flag `auto_merge` (the 2x2: on
  attaches directly, off lands suggestions on the target, the confirm
  gate), `created_by`, `active`. Every row's author is a human: the
  create, edit and delete verbs ride `defects:write`
  (`internal/auth/routes.go:281` to `:306`), the developer's triage
  bundle (`internal/auth/scope.go`, `ProjectRoleScopes`).
- The pass (`internal/triage/custom_matcher.go`): `loadCustomCandidatesTx`
  (`:186`) loads the ACTIVE rows `ORDER BY priority DESC, created_at, id`
  (`:201`) once per project per batch (the `overrideBatchCache`);
  `customPassTx` (`:251`) answers the FIRST matching candidate, and its
  switch (`:290` to `:296`) is the 2x2: standalone or replace+on
  ATTACHES and suppresses the computed ladder; replace+off SUGGESTS on
  the target and suppresses; supplement+on writes a custom-kind link
  beside the computed match; supplement+off lets the computed match land
  and suggests on the target. `resolveMatchTx` (`:384`) is the one
  resolution engine; `matchResultTx` (`internal/triage/matcher.go:144`)
  mints the confirm gate's suggestion (`:181`, `:190`) with
  `proposed_by = 'custom'`, one OPEN suggestion per (project, fp_type,
  fingerprint) by `uq_suggestions_live_fp` (migration 00006).
- A standalone create forces the routing flag ON
  (`custom_patterns.go:313`, "standalone attaches directly") and mints
  its pattern-born defect in the same transaction (fix 9, `:382`
  onward). The DB's CHECK on `mode` does not tie `supplement` to a
  target; only the API refuses a standalone supplement.
- The customs kind (`internal/triage/customs_kind.go`) is a VIEW over
  the pass (the archived R9): `DetectorKindOf` maps provenance to
  `builtin | plugin | js | custom`; an allow-list AST test pins that the
  file evaluates nothing (`customs_kind_test.go:131`,
  `TestCustomsKindAllowList`); the order law with a real plugin primary
  is `TestCustomsOrderLawWithARealPluginPrimary` (`:325`). This change
  does NOT edit that file.

### 1.2 The detector provider: the precedent for a plugin that supplies content

- A capability is `role:resource[.qualifier]` over one closed registry
  (`internal/plugin/resources.go`); `provider:triage.detector` gates
  `detector.describe` and `detector.detect` (plugin API 1.2.0). The
  registry is the source of the generated protocol artifacts, and
  `TestProtocolDocsNotDrifted` (`docs_drift_test.go:23`) fails the gate
  when they are stale.
- `detector.describe` is asked ONCE per process spawn, after
  `initialized` (`host.go:822` to `:839`, gated by the negotiated
  version at `:831`; `registerDetectors` `:2123`), validated against the
  manifest under a text law (`cleanDetectorText`: byte caps, no control, line
  separator, zero-width or bidirectional character), and stored on the
  plugin state; a refusal is a protocol error that follows the
  restarting-then-disabled arc and writes
  `plugin.detector_describe_rejected` (`internal/plugin/audit.go`).
- The hook `Options.OnDetectorDescribe` (`host.go:115`) fires on the
  supervise goroutine after the state transition (`:2157`); the server
  hands it to the generation drainer (`routes_plugin.go:1580`,
  `runGenerationDrainer` `:1621`), which books it with retries
  (`bookPluginGeneration` `:1928`) and writes its audit row IN the
  booking transaction (`auditInsertTx`, `:1537`).
- The wire's seam law: a detect request carries raw text only, "no
  result id, project id, org id, case id, defect id, stored hash or
  domain tag ... in either direction" (the plugins spec, "The detect
  wire carries Keys and raw text only"). Structural garbage rejects a
  batch; content garbage drops the fact (the same spec, "Garbage answers
  are classified, not trusted").
- The process sandbox (`internal/plugin/process.go`): a separate OS
  process, own process group, a CLEAN environment, stdio only. Crash
  isolation and secret hygiene, not trust: a plugin's bytes are
  untrusted content, which is why every surface above validates them.
- The plugin API: `PluginAPI = "1.2.0"` (`protocol.go:61`),
  `PluginAPIRange = ">=1.0.0 <2.0.0"`; `MethodDeprecationsRemovedIn =
  "1.3.0"` (`:84`) and the one deprecated method, `importFormats.list`,
  is served to 1.0.x plugins by the adapter at `host.go:779` to `:787`
  ("removed at 1.3.0"). `TestDetectorCapabilityInProtocolReference`
  pins the current version (`detector_adversary_test.go:342`);
  `TestPreviousMinorPluginAgainstCurrentHost` drives the 1.0.0 fixture
  through that adapter (`compat_test.go:150`, the send at `:303`).

### 1.3 The audit plane and the transactional row

- `internal/auth/audit.go`: `AuditWriter.Record` is best-effort, bounds
  the before and after JSON to 4 KiB with a marker, and stamps the
  tenant org from the context. Actions are strings; the metric counts
  each action. The triage service's hook is wired in
  `internal/server/server.go:526`; triage writes AFTER commit because
  the write pool is one serialized connection and an in-tx write through
  the hook would self-deadlock (`internal/triage/defects.go:828`). The
  server's generation booking writes its row IN its transaction through
  `auditInsertTx` (`routes_plugin.go:1537`, the JS Activate precedent).
  The sqlc `InsertAudit` (`internal/db/queries/settings.sql:36`) takes
  any `DBTX`, so a transaction can carry it.

### 1.4 The RBAC ladder and the project admin

- Project roles `viewer < developer < maintainer < admin` plus
  `service` (`scope.go`). The developer carries `defects:write`; the
  maintainer adds `project-settings:write`; the admin is the flat `*`
  that "covers PROJECT routes only". `adminResources` (`scope.go:87`)
  names the resources `read:*` never unlocks: `plugins` is one, and
  today every `plugins:read|write` route is an instance-plane lane
  (`routes.go:799` to `:808`). The org owner carries the content `*`;
  the org admin is content-blind. `TestRBACRouteTableRoleColumns`
  (`internal/server/it_rbac_test.go:166`) walks every project route per
  org role and asserts the 403 boundary.

### 1.5 The API shape law

- The fixture gate (`it_version_test.go:685`, `TestAPIVersionFixtureGate`)
  pins a fixed scenario per supported version; additive fields elsewhere
  have been ruled "NO version cut, additive-within-major per the API
  law" (its header, 2026-11-06). `TestOpenAPIGolden`
  (`openapi_test.go:24`) pins the route table's document.

### 1.6 The org-scope SQL lint

- `scripts/check-org-scope.sh` derives the tenant-owned tables from the
  migrations (a `project_id` or `org_id` column) and fails any sqlc
  statement over one of them without an `org_id` or `project_id`
  predicate or a reasoned `-- tenancy: global` marker. The sqlc file's
  comments are ASCII only (sqlc v1.30.0 pins its `SELECT *` rewrites by
  byte offset; `js_detectors.sql`'s header records the finding).

## 2. THE RULINGS

Each ruling names its why; a deliberate departure from the advice's
letter would be named here as such. None departs: every ruling is the
advice's letter made concrete in this tree. THE OPUS REVIEW OF RECORD
(round 1, FIX-FIRST on nine items, its rulings on Q-R1 to Q-R8:
`_work/briefs/spec-review-plugin-supplied-rules.round1.md`) IS FOLDED:
its fixes and rulings are marked REVIEW ROUND 1 where they land. Two of
its findings were PROVEN, not argued, by SQLite 3.37 probes (FIX 1, the
identity index; FIX 2, the merge's collision with the pair index). THE
OPUS RE-REVIEW OF RECORD (round 2, FIX-FIRST on three items, Q-R9,
Q-R10 and A1 to A7 found sound:
`_work/briefs/spec-review-plugin-supplied-rules.round2.md`) IS FOLDED:
its items are marked REVIEW ROUND 2 where they land (item 1, the
suggestions' RELEASE, never a dismiss; item 2, `overrides.go` is never
edited, its adoption could not run; item 3, the summary row is written
only when a booking changed a row), with its advisory A8 (section 4.2).
THE OPUS THIRD REVIEW OF RECORD (round 3, FIX-FIRST on two text-only
items, item 3 found sound; the record
`_work/briefs/spec-review-plugin-supplied-rules.round3.md`) IS FOLDED:
its items are marked REVIEW ROUND 3 where they land (item 1, the
release's next-failure claim split into the MISS and the ATTACHED case
in R-R6, the delta's scenario and the test leg; item 2, the three legs'
setups of `TestPluginRuleOverrideVerbsNeverReachAMergedRow` named in
R-R10 and section 3), with its advisory A9 (R-R6).

### R-R1 The states: four new, one pre-existing

`custom_patterns.lifecycle` is `authored | proposed | accepted |
auto_merged | revoked`.

- `authored`: every row before this change (the migration's DEFAULT):
  a human created it. The author is `created_by`, `proposed_by` is ''.
- `proposed`: a plugin proposed it. `proposed_by = plugin:<id>`,
  `rule_key` the plugin's stable key, `content_hash` the SHA-256 of the
  proposed regex pair. It is INACTIVE twice: the pass's load predicate
  names the acting lifecycles (`authored`, `accepted`, `auto_merged`)
  and `active = 1`, and every writer of `proposed` writes `active = 0`.
  It matches nothing, suggests nothing.
- `accepted`: a human accepted a proposal. `created_by` becomes the
  human (the author), `accepted_by` and `accepted_at` record the act;
  `proposed_by` KEEPS the plugin (provenance is never erased). The rule
  is the human's: it orders among human-authored rules, its 2x2 is
  whatever the human chose at accept.
- `auto_merged`: the opt-in activated a proposal without a human. The
  plugin stays the author (`created_by = proposed_by`); `accepted_by`
  is the admin whose opt-in allowed it. Fenced (R-R4 to R-R6).
- `revoked`: ended. `revoked_kind` says by what: `optin_off` (the
  switch, R-R6), `superseded` (a NEWER content of the same key went
  live: accepted by a human, merged by the switch or chosen at the
  switch's ON as the key's newest waiting content; ONE law in every
  place, R-R8 and R-R10; REVIEW ROUND 1, FIX 6), `human` (a human's
  revoke). `active = 0`.

The identity of a plugin's proposal is `(project_id, proposed_by,
rule_key, content_hash)` (a unique index, PARTIAL on `WHERE proposed_by
<> ''`, section 4.1: every row that exists today reads `('', '', '')`
on the identity columns, and an unpartial index would refuse a
project's second rule at migration time and a human's second create
after it; REVIEW ROUND 1, FIX 1, proven by a SQLite probe). A plugin
that changes a
rule's regex proposes a NEW content: a new row, `proposed` again, never
a silent edit of a live one. The content hash covers the regex pair
only (the same regex is the same proposal: a rule carries no name on
the wire — CODE REVIEW ROUND 1, item 6, RULED by the master: the host
stores and shows none, so the wire refuses one by presence; the pattern-
born defect is titled like any other's, by its first regex line).

WHY: the advice's "a proposed rule is inactive, with provenance
`proposed_by = plugin:<id>`" and "accepting it records the human as its
author", on the table that already holds the law; and a changed regex
is the one change that must never reach a live row without a human.

### R-R2 The wire: `provider:triage.rules`, `detector.rules`, API 1.3.0

- A NEW capability `provider:triage.rules` (role provider, the
  existing `triage` resource, qualifier `rules`; `Since: 1.3.0`) gates
  ONE new host-to-plugin request, `detector.rules`. A manifest declares
  the capability alone: there is no `rules:` manifest key (the rules
  are the plugin's runtime content, free to change between plugin
  versions without a manifest edit; the operator's approval is the
  manifest that declares the capability and the directory that holds
  the binary). A plugin that does not declare it is never asked.
- `PluginAPI` becomes `"1.3.0"`: a new method and a new capability are
  a minor, as 1.1.0 and 1.2.0 were. THE DEPRECATION'S DUE REMOVAL RIDES
  THE BUMP: the house's law is "two protocol minors after the
  deprecation" and `MethodDeprecationsRemovedIn` already reads 1.3.0.
  The adapter at `host.go:779` to `:787` (the `importFormats.list` call
  for plugins negotiated below 1.1.0) is removed in this change, in the
  same zone; a manifest declaring `provider:results.format` whose
  negotiation lands below 1.1.0 is REFUSED at spawn with the
  deprecation named (permanent, like a wrong api range), and the
  deprecated constant and its protocol row go with it. The first-party
  format plugins declare `>=1.0.0 <2.0.0` and negotiate the host's
  current version, so none of them changes. RULED (Q-R1, REVIEW ROUND
  1): the removal rides this bump, decided by the house law above plus
  the owner's ruling 3 of 2026-12-02 ("We are in alpha without customer,
  just add breaking api changes", carried verbatim in
  `openspec/changes/fix-usage-rollup-transaction/proposal.md`),
  PROVIDED the test double's default answer moves, below.
  THE TEST DOUBLE'S DEFAULT ANSWER MOVES (REVIEW ROUND 1, FIX 7):
  `testplugin/main.go` answers 1.0.0 unless `TESTPLUGIN_API` is set
  (`:306-309`; its header, `:43`, documents that default), so every
  test that declares `provider:results.format` over the double WITHOUT
  the variable would be REFUSED at spawn by the new law:
  `internal/server/it_plugins_test.go` (`:144`, `:650`, `:675`),
  `internal/ingest/plugin_activation_test.go` (`:83`),
  `internal/importfmt/pluginadapt_test.go` (`:78`, `:88`, `:98`,
  `:330`), and the plugin package's own `host_test.go` (`:84`),
  `events_test.go` (`:27`), `host_admin_test.go` (`:26`) and
  `format_test.go`. Zone P moves the default to the host's CURRENT
  version and honors 1.0.0 only when `TESTPLUGIN_API` says so; the
  three foreign packages (`internal/server`, `internal/ingest`,
  `internal/importfmt`) are NOT edited and stay green through the
  double, and task 1's oracle runs their plugin tests beside the
  package's own. `TestFormatRegistrationLegacyList` (`format_test.go:108`)
  pins the adapter itself and is REPLACED by
  `TestImportFormatsListRemovedAt130`. The files that NAME the method
  and were not in the zone's list join zone P (section 5):
  `internal/plugin/gendocs/main.go:76` (the deprecation sentence),
  `manifest.go:132` (the `Formats` comment), `resources.go:101` (the
  capability's description, already P's) and `examples/plugins/hello/main.go`
  `:14` and `:131` (the dead `importFormats.list` case and its comment
  go; the example declares `>=1.0.0 <2.0.0` and speaks `format.describe`).
- The call: once per process spawn, after `initialized` and after the
  detector describe when the plugin declares both, under the call
  budget (`DefaultCallTimeout`, 5 s), params `{}`. The host sends NO
  identity: no project, org, case, result or defect id crosses in
  either direction; a rules plugin needs none (it supplies its static
  set).
- The result: `{"rules": [{"key", "messageRe", "traceRe"}]}` (CODE
  REVIEW ROUND 1, item 6, RULED: no `name`, no `description` — the host
  stores and shows neither, so both are REFUSED BY PRESENCE, below,
  rather than validated and dropped). At most 100 entries; the answer
  at most `DetectorMaxResponseBytes` (4 MiB). `key` matches
  `^[a-z0-9][a-z0-9-]{0,63}$` (the detector id shape, `manifest.go:315`)
  and is unique within the answer; each regex at most 2 KiB, the pair
  never both empty (the human path's `validatePatternPair`), each
  compiling under the host's engine (Go RE2: no backtracking, so a
  regex cannot stall the host; the cap bounds the compile and the
  stored text).
- CLASSIFIED, NOT TRUSTED (the detect law): STRUCTURAL garbage refuses
  the WHOLE answer (the result over the cap or not an object, `rules`
  absent, null or not a list, more than 100 entries, a duplicate key, a
  malformed key, or a REFUSED FIELD, below) and writes
  `plugin.rules_rejected`, one row per refused spawn, naming the
  field; CONTENT garbage drops the ENTRY and counts it in a
  rate-limited log line (a non-compiling regex, an over-long regex, an
  empty pair). A
  plugin whose every entry is dropped is a refused answer. AN EMPTY
  LIST IS A VALID ANSWER (REVIEW ROUND 1, FIX 6): `{"rules": []}` is a
  plugin that proposes nothing this spawn, booked as the no-op it is
  (R-R8); "every entry dropped" names a NON-EMPTY answer all of whose
  entries were dropped.
- REFUSED BY PRESENCE (the describe's `refines` precedent): an entry
  carrying `name`, `description`, `targetDefectId`, `target`,
  `defectId`, `mode`, `autoMerge` or `priority` refuses the whole
  answer. A name and a description are accepted NOWHERE (CODE REVIEW
  ROUND 1, item 6, RULED: a field is accepted as metadata only if the
  host stores and shows it — neither has a column or a surface, so the
  honest edge refuses it; the record's recommended amendment of R-R1,
  task 3 and the guide is folded with that ruling). The other six are
  exactly the
  fields guards 1 to 3 are about; unknown fields outside that list are
  tolerated and ignored (the version law's wire tolerance).
- A refused answer costs the plugin its rules for that spawn and
  NOTHING else: its other capabilities keep running. There is no
  breaker for rules (the surface is advisory and inert; a refusal per
  spawn is one call; the three-strike law stays with the capabilities
  that act).
- The validated set is stored on the plugin state (the describe's
  shape) and reported through a NEW hook `Options.OnDetectorRules`
  (`DetectorRulesEvent{PluginID, Rules, Epoch}`), fired after the state
  transition like the describe's: a NON-BLOCKING HAND-OFF on the
  supervise goroutine, where the describe's hook runs after the state
  transition (`host.go:115-134`, `:2152`), consumed by the server's
  drainer on its own goroutine (REVIEW ROUND 1, A2). A plugin that
  declared the capability but negotiated
  below 1.3.0 is never asked (a warning, the detector block's shape).
- The test double gains `TESTPLUGIN_RULES` (`ok` with N rules,
  `garbage-structural`, `garbage-content`, `target-field`, `hang`), the
  `TESTORAMA_TESTPLUGIN_DETECTOR_MODE` precedent (`testplugin/main.go:84`;
  REVIEW ROUND 1, A3).

WHY: the advice's "a `detector.rules` wire method"; the describe's
validation law reused because it is the house's proven text law for
plugin bytes; standalone-only and flag-less because guards 2 and 3 are
made structural this way (R-R3, R-R4); no manifest key because nothing
about a rule is known before the process speaks.

### R-R3 A proposal is standalone: it can never name a target (guard 2)

The wire has no target field and refuses one by presence (R-R2). A
plugin's row is therefore always `target_defect_id NULL`: it can only
ever route to a defect IT bore (its pattern-born defect, minted by the
host's existing standalone path), never to a defect a human linked. It
is never `replace` over anything. The cross-column law (an `auto_merged`
row has a NULL target, `mode = supplement` and the routing flag 0) is
the WRITERS' AND THE ENGINE'S: every lifecycle write through the verbs
is one of the sqlc compare-and-set statements (section 4), which spell
the fenced columns literally and name the from-state in their WHERE,
and the hand-written path that reaches a plugin row adopts it before a
human's write lands (R-R10); a db surface test drives each unlawful
transition through the generated code and reads 0 rows (the
`js_detectors` surface precedent, `db.TestJSDetectorGenerationsSurfaceIsImmutable`,
minus its trigger). THE CROSS-COLUMN CHECK IS TAKEN TOO (Q-R2, RULED,
REVIEW ROUND 1): the migration's `lifecycle` column carries a CHECK
naming the three fenced columns (section 4.1), so an `auto_merged` row
with a target, a `replace` mode or the flag on is refused by the ENGINE,
not only by the writers. The review proved the writers' law alone does
not hold: ONE hand-written path reached the row around the verbs, the
merge's standalone re-point (`defect_merge.go:331-382`: R-R10's
adoption law). Round 1 counted two; REVIEW ROUND 2, item 2 corrects the
count: `overrides.go`'s two verbs find their rows only by
`target_defect_id` (`defectCustomIDsTx`, `overrides.go:200-203`), which
a plugin row never carries, so they reach none. SQLite 3.37 accepts
and enforces a CHECK on `ADD COLUMN` that names other columns, and
`DROP COLUMN` still works
under it (probed); Postgres is the up/down cycle test's to prove (task
2). No trigger.

WHY: "it can never be a `replace` over a defect a human linked" is
strongest when the thing it forbids cannot be said on the wire at all.
A human who accepts a proposal may give it a target and a mode in the
accept body (R-R10): that is the human's authorship, not the plugin's.

### R-R4 The gated standalone cell: the confirm gate stays (guard 3)

An `auto_merged` row is stored `target_defect_id NULL`, `mode =
supplement`, `auto_merge = 0`. Today no row has that shape (a
standalone create forces the flag on, `custom_patterns.go:313`), and
the pass's switch (`custom_matcher.go:290`) attaches ANY standalone. So
the switch gains one line: the standalone branch attaches only when
the flag is ON; a standalone with the flag OFF falls through to the
`default` branch (`:296`), which is the supplement+off cell: the
computed ladder proceeds UNTOUCHED and the rule's contribution is a
confirm-gate suggestion on its pattern-born defect. THE CONSEQUENCE,
stated: an auto-merged rule never attaches a failure, never suppresses
the computed ladder, never writes a link, and never writes a defect's
STATE; the defect it names is its pattern-born one, minted at the merge
or REUSED when the pattern hash already owns a defect (a deleted human
rule's survivor, by the standalone-clear ruling, or a deactivated rule's
live one: the
reuse is the create path's own probe, so the defect a merged rule names
may be one a human's rule once bore; REVIEW ROUND 1, FIX 5 corrects "a
defect it did not bear", and the one thing it can never be is a defect
a human LINKED, R-R3); the most it does is put shapes in the queue for a
human. THE BOUND, STATED HONESTLY (REVIEW ROUND 1, FIX 3): the mint is
keyed on the FAILURE's computed fingerprint (`matcher.go:246-248` the
fingerprint, `:270-290` the upsert on `uq_suggestions_live_fp`,
`00006:125-127`), never on the
rule's pattern, and it fires beside a ladder attach (`matcher.go:172-182`),
so a hostile `.*` rule auto-merged by an opt-in opens ONE
medium-confidence suggestion per DISTINCT failure shape the project
sees, shapes already attached to known defects included: N shapes give
N open suggestions, each naming the rule's pattern-born defect. That is
the opt-in's real cost, bounded by the project's shape count and by
nothing else; the rule attaches nothing, and the switch OFF leaves 0 of
its suggestions open NAMING the rule's pattern-born defect while the N
shapes' rows stay open, candidate-less (R-R6's release; REVIEW ROUND 2,
item 1). As every tier-0 suggester, its suggestion
outranks the message-only tier's hint when the computed ladder misses.
The human API keeps its law: a HUMAN cannot
create a gated standalone (the existing 400 "auto_merge needs a
signature reference"), the cell is reached only by the auto-merge
writer; the accept body may choose it only through a ref'd
supplement+off shape, as today.

WHY: "the confirm gate stays" read as the advice wrote it: the 2x2's
gate (matches arrive as suggestions) is not removed by auto-merge; and
the DoS reading of tier-0 (suppress the ladder for any failure a regex
matches) is closed by never suppressing.

### R-R5 The priority fence (guard 1)

`loadCustomCandidatesTx`'s ORDER BY (`custom_matcher.go:201`) becomes
`ORDER BY CASE WHEN lifecycle IN ('authored','accepted') THEN 0 ELSE 1
END, priority DESC, created_at, id`. Human-authored rows come first
whatever any priority says; a plugin's `auto_merged` rows follow,
ordered among themselves by their own priority, then age, then id. The
pass answers the FIRST match (`customPassTx`), so a human rule that
matches a failure always preempts every plugin rule for it, and a
plugin rule answers only failures no human rule claims. The cap is a
sort key, not a stored number: a stored cap computed at merge time
would go stale the moment a human raised or lowered a priority, and
the ordering is the only thing tier-0 priority means.

WHY: "its priority is capped below every human-authored rule", true at
every instant rather than at merge time.

### R-R6 The opt-in is the project admin's switch (guard 4)

- STORAGE: a new table `plugin_rule_optins (project_id, org_id,
  plugin_id, auto_merge, set_by, set_at)`, primary key
  `(project_id, plugin_id)`, `auto_merge` 0 or 1. NO ROW means OFF: the
  default is the absence, so every project and every plugin start off.
- WHO: the opt-in is written under `plugins:write` AT THE PROJECT
  PLANE. Among project roles only `admin` carries the `*` that grants
  it; the developer and the maintainer do not; the org owner's content
  `*` grants it; the content-blind org admin is refused; an operator's
  instance bundle names `plugins:write` as well, and whether it reaches
  a project lane follows the existing plane rules (the battery is the
  oracle, not this sentence). The read rides
  `defects:read` so the section can SHOW the switch to every reader
  who can see the proposals, disabled with its reason for those who
  cannot flip it. THE ORACLES (REVIEW ROUND 1, FIX 8):
  `TestRBACRouteTableRoleColumns` (`it_rbac_test.go:81-101`) walks the
  ORG roles and its `admin` is the content-blind org admin, so it is the
  ORG columns' oracle (owner granted; viewer, developer, maintainer and
  the org admin refused); the PROJECT-role column is
  `it_plugin_rules_test.go`'s leg (zone S): an org DEVELOPER carrying a
  project `admin` override answers 200 on the PUT and the row is
  written, the same developer with a project `maintainer` override
  answers 403 before any handler runs, and a mutant that makes the PUT
  an instance-plane lane again (its class today, `routes.go:799-808`)
  turns the admin leg red. RULED (Q-R3, REVIEW ROUND 1):
  `plugins:write` at the project plane, admin only, the advice's "a
  project admin has opted", provided that leg exists. The actor may be
  the admin's API key: a key an operator hands a plugin as its
  credential would let that plugin flip its own switch (a plugin's own
  `torp_` token cannot call the API, `routes_plugin.go:1463-1488`);
  requiring a human session for the PUT is the owner's call, non-gating
  (section 8, Q-R9).
- ON: one transaction sets the row (`set_by`, `set_at`) and
  auto-merges, per key, the NEWEST `proposed` content of that plugin in
  that project (R-R8; REVIEW ROUND 1, FIX 6: a merge supersedes the
  key's other contents), one audit row per merge (R-R7) and one
  `pattern.opt_in` row naming how many merged, how many were superseded
  and how many were SKIPPED (a held pair, a voided pattern-born defect:
  R-R8's gates; REVIEW ROUND 1, FIX 2 and FIX 5); the PUT's answer
  carries the same counts. THE COUNT BEFORE THE FLIP is the count at the
  last read ("N proposals waiting will be merged"): a proposal that
  lands between the read and the flip merges too, and the answer's
  count is the true one (REVIEW ROUND 1, A1: no expected-count
  precondition; the UI words it "about to be merged").
- THE BOOKING SERIALIZES WITH THE FLIP ON THE OPT-IN ROW (CODE REVIEW
  ROUND 1, item 3; guard 4 on Postgres): the booking's FIRST statement
  is `LockPluginRuleOptin`, a portable no-op UPDATE of the project's
  opt-in row. On Postgres (READ COMMITTED, a write pool of more than
  one connection) a booking that read the switch ON and merged a row,
  uncommitted, was invisible to an OFF beside it — the switch read OFF
  and the row stayed `auto_merged` and active; with the row lock the
  flip's upsert waits for a booking in flight, and its OFF sees and
  revokes every row that booking merged. SQLite's single writer
  serialized the two already. No opt-in row locks nothing and merges
  nothing (OFF by absence).
- OFF: one transaction clears the flag and REVOKES every `auto_merged`
  row of that plugin in that project (`revoked_kind = optin_off`),
  running each row through the existing release pass
  (`releaseCustomTx`: a standalone's occurrences keep their links by
  the standalone-clear ruling, so there is nothing to release but the
  row's liveness; the pattern-born defects live on), THE SUGGESTIONS'
  LAW (REVIEW ROUND 1, FIX 3; REVIEW ROUND 2, item 1: a RELEASE, never a
  dismiss): every OPEN suggestion the revoked rows put in the queue is
  RELEASED in the same transaction (`ReleasePluginRuleSuggestions`,
  section 4.2): the row STAYS `open` and its candidate is cleared,
  `defect_id` NULL, `proposed_by` and `confidence` emptied, which is
  the shape a candidate-less miss-tier mint produces (`matcher.go:347`
  answers `('', '', '')`); the next failure of the shape answers the row
  exactly as it answers a native miss row (REVIEW ROUND 3, item 1): a
  computed ATTACH resolves it (`confirmed`, resolution `retriage`,
  `defect_id` the attached defect) through the attach's own suppress
  (`defects.go:574-581`, whose `proposed_by <> 'custom'` arm the emptied
  `proposed_by` satisfies); a miss whose suggest tier, or a human rule's
  confirm gate, yields a candidate refills it through the upsert's CASE
  arms (`matcher.go:286-288`); and a candidate-less miss bumps it and
  leaves it open and candidate-less (`matcher.go:347` answers
  `('', '', '')` and the CASE keeps the NULL). The suggestion row
  carries no pattern id (the mint is the pass's, keyed on the failure's
  shape), so the join is `defect_id` among the revoked rows'
  pattern-born defects and `proposed_by = 'custom'`; a row a human
  dismissed is never touched (the statement names `state = 'open'`).
  THE JOIN'S ONE OVERREACH (REVIEW ROUND 3, A9; said once so the test
  author does not read it as a defect): a HUMAN rule with a target and
  the flag off (the confirm-gate cell; any visible defect may be its
  target) that targets the same pattern-born defect mints rows of that
  same shape, so OFF releases those too; the damage is transient, the
  human rule's gate refills them at the shape's next failure through
  the CASE arms.
  After OFF, 0 open suggestions NAME the plugin's pattern-born defects
  and the N shapes' rows are still open, candidate-less: that is what
  makes "every rule gone at once" true. WHY NOT THE STICKY DISMISS (the
  code, re-read in REVIEW ROUND 2): `uq_suggestions_live_fp` allows ONE
  row per (project, fp_type, fingerprint) across `open` and `dismissed`
  (`00006:125-127`); the mint's upsert takes over the row that is
  already there (`matcher.go:270-290`); and on a computed miss the
  plugin's suggestion is the shape's ONLY triage question (the
  standalone rule with the flag off reaches the `default` branch,
  `custom_matcher.go:296`, and `matcher.go:184-189` returns before the
  ladder's suggest tier runs). A sticky dismiss would therefore silence
  every shape the project saw while the rule was on, for good: later
  failures of the shape would bump the dismissed row and never
  resurface, and the incident response would be the damage, against
  R-R4's "the most it does is put shapes in the queue". The same
  release rides a human's revoke and a supersede (R-R10, R-R8). One
  audit row per revocation and one `pattern.opt_in` row naming how many.
  `accepted` rows are NOT touched: a human ratified each. `proposed`
  rows stay proposed (inert). THE OFF APPLIES FROM THE NEXT BATCH: the
  candidates load once per project per batch (`overrideBatchCache`), so
  a batch that loaded before the flip finishes on the old set (REVIEW
  ROUND 1, A6). Turning the switch off and on again is a cycle an
  admin can reason about: every rule the plugin merged is gone at once,
  and nothing comes back without the plugin proposing it again.
- RE-PROPOSAL: at a later `detector.rules` booking with the switch ON,
  an `optin_off`-revoked row the plugin still proposes is merged again
  (a new audit row); a `superseded` or `human`-revoked row is a
  TOMBSTONE: never merged again, counted in the summary row of a
  booking that changed another row; a booking that meets only
  tombstones writes nothing, because re-proposing a tombstoned content
  changes nothing (REVIEW ROUND 2, item 3, R-R7).
  With the switch OFF nothing merges, whatever the row's history.
- THE DISABLED PLUGIN (the advice's "disables", made concrete): a
  plugin that is not RUNNING contributes no candidates. The candidates
  load drops `auto_merged` rows whose plugin is not running, read
  through the attached host once per batch (the `PluginHost` interface
  gains `IsPluginRunning(id) bool`; with no host attached, plugins are
  off and every plugin row is silent). An operator disable, an opened
  breaker, a stop, a reload that removed the plugin: its rules go
  silent with it and resume with it, no row changes. The switch is
  still the one durable control; this is the one that needs no one.

WHY: "one switch disables or revokes every rule of that plugin at
once": the OFF is one transaction over every row the plugin merged;
"disables or revokes" is taken as revoke (the stronger: what the advice
lists second is what an incident wants, a clean slate), and the
not-running silence covers the disable half without a write.

### R-R7 The audit rows (guard 5)

| action | actor | target | when | how |
|---|---|---|---|---|
| `plugin.rules_rejected` | `system` | `plugin:<id>` | a refused `detector.rules` answer, once per refused spawn | the host's audit sink |
| `pattern.propose` | `plugin:<id>` | `plugin-rules:<pluginId>@project:<id>` | ONLY a booking that CHANGED a row: an insert, a merge, a re-merge or a supersede (REVIEW ROUND 1, FIX 6; REVIEW ROUND 2, item 3). When written, it counts the skips it met too: tombstones, held pairs, voided pattern-born defects and cap refusals (REVIEW ROUND 1, FIX 2 and FIX 5). A booking that only RE-SKIPS writes NO row: a held pair, a voided pattern-born defect, a tombstone and a cap refusal all persist from spawn to spawn, so a skip-conditioned row would be written at EVERY later spawn of every affected project, forever (one human revoke in one project is enough to start it), which contradicts R-R8's "every later spawn writes nothing". The ON flip's answer and its `pattern.opt_in` row are per flip, not per spawn, and ALWAYS count their skips | IN the booking transaction |
| `pattern.auto_merge` | `plugin:<id>` | `pattern:<id>` | EVERY auto-merge and re-merge | IN the same transaction as the merge |
| `pattern.opt_in` | the admin (`user:<id>`, or the key) | `plugin-opt-in:<pluginId>@project:<id>` | the switch flips, either way | after commit (the human path's law); names merged, superseded and skipped; its before-snapshot is the switch as it WAS, read inside the flip's transaction (CODE REVIEW ROUND 1, item 7a: an ON→ON PUT records true→true, never a fabricated flip) |
| `pattern.accept` | the human | `pattern:<id>` | an accept | after commit |
| `pattern.revoke` | the human, or `system` | `pattern:<id>` | a human revoke; one per row the switch revokes | the human's after commit; the switch's IN its transaction |

The in-transaction rows go through the sqlc `InsertAudit` on the
booking's own `*sql.Tx` (any `DBTX`), with the project's org as the
tenant stamp and the before/after bounded to 4 KiB with the writer's
marker (a triage-local bound, the server's `auditInsertTx` precedent;
`internal/auth/audit.go` is not edited). The reason for the split is
the reason the house audits after commit everywhere else
(`defects.go:828`): the shared writer is one serialized connection.
The system-driven transitions are the ones an admin reads AFTER an
incident ("which rule merged when, under whose opt-in"), so they are
the ones that must be impossible to lose.

WHY: "an audit row is written per auto-merge", atomic with the merge.

### R-R8 The fan-out: every real project, at every spawn, idempotent

The server books a `DetectorRulesEvent` like a describe: its own
channel and drainer in the plugin plane (the generation drainer's
shape, its retries and its bounded attempts), then for every REAL
project (`projects.kind <> 'virtual'`, oldest id first) ONE transaction
`ProposePluginRules(ctx, project, org, pluginID, rules)`: for each rule
the identity probe `(proposed_by, rule_key, content_hash)`; absent and
under the cap: INSERT `proposed` (then merge if the switch is ON);
present and `proposed` with the switch ON: merge; present and
`revoked` by the switch with the switch ON: re-merge; otherwise a
no-op. THE MERGE'S GATES (REVIEW ROUND 1, FIX 2 and FIX 5; each leaves
the row `proposed`, is counted in the ON answer always and in a
booking's summary row when one is written (R-R7; REVIEW ROUND 2, item
3), and never fails the project's transaction): (a) THE PAIR IS HELD.
`uq_custom_patterns_pair`
(`00056_custom_patterns.sql:73-75`) allows one ACTIVE row per
(project, `message_re`, `trace_re`), so `MergePluginRule` and
`RemergeRevokedPluginRule` setting `active = 1` would fail the index
when an active human rule, another plugin's `auto_merged` rule or a
sibling already holds the pair; the booking being ONE transaction per
project, the whole project's booking would fail at EVERY spawn and the
ON flip too (proven by a SQLite probe). RULED: the merge probes the
pair first (`dupActivePatternTx`, the existing probe, the same
transaction) and SKIPS a held pair: the row stays `proposed`, the ON
answer always counts it, and the summary row counts it when the
booking changed a row (the landing proposal's insert is that change; a
later spawn that only re-skips writes nothing: R-R7). THE REVERSE CASE
is the
create path's own law, pinned: a human create of a pair an active
plugin row holds answers 409 naming the row (`dupActivePatternTx`
reads any active row whatever its lifecycle). (b) THE PATTERN-BORN
DEFECT IS VOIDED. The merge mints through the create path's reuse probe
(`patternBornDefectAnyStateTx`, any state) but NEVER its reactivation
(`custom_patterns.go:545-567` flips an `invalid` defect back to `new`):
a hash whose defect reads `invalid` (a human voided it) stops the
merge, so an auto-merge can never reverse a human's void with no human
involved; the row stays `proposed`, is counted as voided in the ON
answer always and in the summary row when one is written, and a later
ACCEPT may reactivate the defect as the create path does today (a
human's hand). The auto-merge writer never writes `defects.state`; the
mint is extracted from the create path into `mintPatternBornTx` with an
explicit reactivate flag (task 3). (c) ONE LIVE CONTENT PER KEY (REVIEW
ROUND 1, FIX 6): a merge supersedes the key's other contents exactly
as an accept does (R-R10): every other `proposed` or `auto_merged` row
of the same `(proposed_by, rule_key)` becomes `revoked` with
`revoked_kind = superseded`, its open suggestions released (R-R6's
release law: the rows stay open, candidate-less), counted in the
summary; and the switch's ON merges
only the NEWEST `proposed` content per key (`created_at`, then id) and
supersedes the rest, so contents A and B of one key are never both
live. A KEY MISSING FROM A LATER ANSWER changes nothing: the wire
carries no withdrawal and the host infers none from silence (a refused
answer books nothing; a short answer is the plugin's whole answer,
validated as such); the key's rows stay live-or-waiting until the
switch or a human ends them and count toward the cap, so a plugin that
rotates keys faster than a human revokes reads its cap refusal in the
summary row of the next booking that changes something (a booking that
only re-skips writes nothing: R-R7, REVIEW ROUND 2, item 3; section 8,
Q-R10, non-gating). An EMPTY answer
(`{"rules": []}`) books nothing and changes nothing. BOUNDS: at most 100 rules per call (R-R2) and at most 100
live-or-waiting rows (`proposed`, `auto_merged`, `accepted`) per
plugin per project (`pluginRulesCap`); a rule beyond the cap is counted
in the summary row when one is written, and never written. The first
sight of a plugin writes at most P x M rows (P projects, M rules);
every later spawn is P point-read transactions that write nothing, the
summary row included (a summary row needs a change: R-R7, REVIEW ROUND
2, item 3). A project created after a
spawn receives the plugin's proposals at its next spawn (the booking is
idempotent, so a later spawn is always harmless). Proposals land in
every project because a proposal is inert (R-R1) and a project's humans
are the ones who decide; a project that never looks at them is exactly
as it was.

WHY: the detection policy's enabling-plane machinery (which projects
enable which types) is not reused: a rule is not a type, a project has
no "enable the rules plugin" setting, and inventing one to then ignore
it for proposals would be a setting with one job (the opt-in) under
another name.

### R-R9 The plugin's own priority orders its rules among themselves

A plugin's rules carry no priority on the wire (R-R2). Among a plugin's
`auto_merged` rows the order is `priority DESC, created_at, id` with
every priority 0: age, then id. Deterministic, and the advice's cap
holds. (A plugin that needs an order among its own rules gets it from
the regexes, not from a priority it cannot send.)

### R-R10 Accept is authorship

- `POST /api/v1/projects/{project}/custom-patterns/{id}/accept`, body
  `CustomPatternInput` (every field optional; the defaults are the
  proposal's own pair, standalone, the flag on), scope `defects:write`.
  The accept runs the create path's whole law on the final shape — ONE
  law, `resolveCustomPatternShape`, called by the create and the
  accept alike (CODE REVIEW ROUND 1, item 2: the accept's second copy
  had drifted): the 2x2 (a ref needs a visible target, the honest 404;
  a standalone rejects an explicit flag and a supplement mode), the
  pair dedup 409 on the FINAL pair whatever moved (a proposal whose own
  pair an active row holds answers the 409 naming the holder, never the
  pair index's raw 500; the same accept with an edited, unique pair
  rescues it), the EXACT breadth preview with its 409
  `pattern-breadth-confirm`, the pattern-born defect minted in the same
  transaction for a standalone (the existing reuse probe), and the
  narrowing pass for a ref'd replace. It then sets `lifecycle =
  accepted`, `created_by = accepted_by = the actor`, `accepted_at`, and
  the body's `active` (CODE REVIEW ROUND 1, item 1: `{"active": false}`
  adopts the row INACTIVE — accepted, the human the author, a human
  standalone's cell, its confirm-gate suggestions released, nothing
  attaching — never the attaching, ladder-suppressing rule the standard
  toggle made of a fenced regex; nil keeps `active = 1`. The release
  names the defect by what it IS, resolved BEFORE an edit's rehash
  moves it — the OLD pair's own pattern-born defect: a body that edits
  the pair and switches off rehashed the defect first, so a probe on
  the old pair AFTER it answered nothing (CODE REVIEW ROUND 2, item 1,
  the fix round's own defect), and the mint's answer on the final pair
  is ANOTHER defect when that hash already owned one (CODE REVIEW ROUND
  3, advisory A-R3-1)), the whole
  final shape in ONE statement (the final pair no later than the
  activation; A8), and supersedes the key's OTHER contents (every other
  `proposed` or `auto_merged` row of the same `(proposed_by, rule_key)`
  becomes `revoked`, `revoked_kind = superseded`, its `pattern.revoke`
  row's actor the accepting human — R-R7: the human, or system; CODE
  REVIEW ROUND 1, item 7b). A `proposed` row never owned a pattern-born
  defect: an accept-with-edit rehashes nothing (the old hash's defect,
  if any, is another rule's) and the mint on the final pair reuses or
  mints; an `auto_merged` row owned one and rehashes it as before.
  Refusals: 404 (unknown or foreign id), 409 `pattern-not-a-proposal`
  (an `authored` or `revoked` row).
- AN EDIT ADOPTS: `PATCH` on an `auto_merged` row is the accept with the
  edits (the human becomes the author; the row leaves the fence; the
  body's `active` honoured as above).
  `PATCH` on a `proposed` row answers 409 `pattern-not-a-proposal`
  ("accept it; the accept body carries the edits"); on a `revoked` row
  the same 409. `PATCH` on `authored` and `accepted` rows is unchanged.
- `POST .../{id}/revoke`, body `{note?}`, scope `defects:write`, on any
  plugin-origin row (`proposed`, `accepted`, `auto_merged`): the row
  becomes `revoked` with `revoked_kind = human`, `revoked_by` the
  actor; a live row runs the release pass first and its open
  suggestions are released in the same transaction (R-R6's release law:
  they stay `open`, candidate-less). 400 on an `authored`
  row, the error's CODE `pattern-not-plugin-authored` (the web's
  `isNotPluginAuthored` reads the code; CODE REVIEW ROUND 1, item 4:
  the verb answered `bad-request` with the code in the message); a
  second revoke is a 200 no-op.
- THE HAND-WRITTEN PATH ADOPTS (REVIEW ROUND 1, FIX 4; REVIEW ROUND 2,
  item 2): three hand-written writers of `custom_patterns` are not the
  project-level verbs. ONE reaches a plugin row around the fence:
  `repointCustomsTx` (`defect_merge.go:323-383`: the merge's re-point).
  Its standalone walk (`:332-381`, `active = 1 AND target_defect_id IS
  NULL`) fills `target_defect_id` on any ACTIVE standalone row whose
  pattern-born defect is the merge's source, an `auto_merged` row
  included. That walk ADOPTS first, on the same `*sql.Tx`, through the
  accept's compare-and-set (`AcceptPluginRule`: `accepted`,
  `created_by = accepted_by = the actor`, a `pattern.accept` row naming
  the path), so the fence's column is left by a human's hand BEFORE the
  re-point lands; without the adoption the cross-column CHECK (R-R3)
  refuses the write and fails the whole merge. The walk's first UPDATE
  (`:325-327`: the rows already targeting the source) needs no
  adoption: it matches on `target_defect_id`, and a plugin row never
  carries one. THE OTHER TWO NEVER REACH A PLUGIN ROW, SO
  `overrides.go` IS NOT EDITED (REVIEW ROUND 2, item 2): the
  per-defect pattern PUT and the merge's broaden step
  (`upsertDefectCustomTx`, `overrides.go:109-196`, which rewrites the
  pair and sets `mode = 'replace'` on the row that targets the defect)
  and the per-defect pattern DELETE (`ClearPatternOverride`,
  `overrides.go:226-278`) find their rows ONLY through
  `defectCustomIDsTx` (`:200-203`: `target_defect_id = ? AND active =
  1`), and an `auto_merged` row's target is always NULL by the
  cross-column CHECK, so neither verb can ever match one; they reach a
  former plugin row only after the re-point's adoption, when it is an
  `accepted` (human) row. Each verb is a HUMAN act under
  `defects:write` with a named actor, and each reaches only ACTIVE
  rows, so `proposed` and `revoked` rows are never touched. The
  per-defect PUT on a merged rule's pattern-born defect therefore
  creates a NEW human replace custom over that defect, or answers 409
  through the duplicate probe (`dupActivePatternTx`) when the pair is
  the merged row's own; the per-defect DELETE does nothing to the
  merged row (on a gate-less pattern-born defect the DELETE answers 409
  before it reads any row, `overrides.go:237-239`; REVIEW ROUND 3, item
  2). Oracles: `TestPluginRuleMergeRepointAdopts` and
  `TestPluginRuleOverrideVerbsNeverReachAMergedRow` (section 3).
- `DELETE` is unchanged for every lifecycle (a deleted proposal returns
  at the plugin's next spawn; the verb that keeps it away is revoke).
  The UI offers revoke, not delete, on plugin-origin rows.

WHY: "accepting it records the human as its author" with every gate a
human author meets; an edit is the strongest form of acceptance; a
tombstone is the only way a human says "never this content" to a plugin
that proposes it at every spawn.

### R-R11 The breadth guard stays the human's

The exact >10% preview (`previewPatternPair`) runs at ACCEPT (R-R10).
It does NOT run at auto-merge: it walks every failure of the project,
per proposal, and at P x M per spawn it could not fit the booking's
bounded attempt; and the confirm gate already bounds what a broad rule
costs (R-R4's honest bound: one suggestion per shape it matches).
RULED (Q-R4, REVIEW ROUND 1): no breadth check at auto-merge, the
advice listing five fences and not six, PROVIDED the cost is stated
honestly, which R-R4 does; the owner may reopen it after reading that
number (section 8).

### R-R12 No MCP verb, no boot key, no first-party rules pack

- The MCP surface gains no verb for accept, revoke or the opt-in: the
  JS authoring ruling's posture ("authoring executable content stays on
  the human-in-the-loop GUI/HTTP lanes") applies to a trust switch and
  to the act that makes a plugin's regex a routing rule (Q-R5, RULED:
  the house posture).
- No boot key: the caps are constants (`pluginRulesCap = 100`,
  `pluginRulesPerCall = 100`, `pluginRulesRegexCap = 2 KiB`), the
  switch is a row.
- The first-party and example plugins declare no rules capability in
  this change (Q-R6, RULED: scope; the advice names none).

### R-R13 No dated API version cut

The custom-patterns list gains fields and the route table gains four
routes; nothing existing is renamed or removed. The fixture gate's
scenario does not cover the custom-patterns routes, and the house's
precedent for additive fields is "NO version cut, additive-within-major
per the API law" (`it_version_test.go`, 2026-11-06), and the owner's
ruling 3 of 2026-12-02 ("We are in alpha without customer, just add
breaking api changes") stands behind R-R2's removal in the same spirit
(REVIEW ROUND 1, A4). The OpenAPI golden
is regenerated.

### R-R14 The archived customs files are edited here, by ruling

The plugins spec's "The customs kind is the platform's view of the
existing pass" allows an edit to `custom_matcher.go`, `custom_patterns.go`
and their siblings only when "a master ruling recorded in the design
names the edit". THIS IS THAT RULING: this change edits
`internal/triage/custom_matcher.go` (the ORDER BY of `:201`, the
standalone branch of the switch at `:290`, the candidates' running
filter after the load) and `internal/triage/custom_patterns.go` (the
API view's new fields and column list, the lifecycle guards on `PATCH`
and the accept and revoke verbs), adds `internal/triage/plugin_rules.go`
and one line to the `PluginHost` interface (`plugindetector.go:106`),
whose only other implementer is the test stub `fakePluginHost`
(`plugindetector_test.go:735-746`, in zone T's file list: REVIEW ROUND
1, FIX 9b). REVIEW ROUND 1, FIX 4 EXTENDS THE RULING: this change also
edits `internal/triage/defect_merge.go` (`repointCustomsTx`: the
adoption before the standalone re-point), zone T, because that path's
standalone walk reached a plugin row around the verbs (R-R10).
`internal/triage/overrides.go` is NOT edited (REVIEW ROUND 2, item 2):
its two verbs find their rows only through `defectCustomIDsTx`, by
`target_defect_id`, which a plugin row never carries (R-R10).
It does NOT edit `customs_kind.go`, `matcher.go`, `retriage.go` or
`custom_backfill.go`; the allow-list test and the
order-law test stand untouched.

## 3. The five guards, each with its oracle

| # | guard (the advice) | mechanism | oracle (the test, the mutant that must turn it red) |
|---|---|---|---|
| 0 | a proposed rule is inactive, `proposed_by = plugin:<id>` | the load predicate names the acting lifecycles; every `proposed` writer writes `active = 0` | `internal/triage`: `TestPluginRuleProposedMatchesNothing` (a failure matching a proposed rule attaches by the computed ladder and mints no suggestion; red if the load predicate drops the lifecycle arm); `internal/db`: the surface test reads `active = 0` and `proposed_by` on every `proposed` row it writes |
| 0b | accepting records the human as its author | the accept's compare-and-set writes `created_by = accepted_by = actor` | `TestPluginRuleAcceptRecordsTheAuthor` (red if the statement keeps the plugin as `created_by`) |
| 1 | priority capped below every human-authored rule | the ORDER BY's leading CASE key | `TestPluginRuleFenceHumanFirst` (a human rule at priority -100 and an auto-merged rule at 100 match one failure: the human one answers; red under the old ORDER BY) |
| 2 | never a `replace` over a defect a human linked | no target on the wire (refused by presence); the row is standalone by the writers, by the hand-written path's adoption and by the cross-column CHECK | `internal/plugin`: `TestRulesRefuseTargetField` (an entry with `targetDefectId` refuses the answer, the audit row names the field); `internal/triage`: `TestPluginRuleAutoMergeIsStandalone` (the merged row has a NULL target, `supplement`, flag 0; red if the writer copies any input field); `TestPluginRuleMergeRepointAdopts` (a human merges the defect a merged rule's pattern-born defect is: the row reads `accepted`, `created_by` the actor, the re-point lands, the merge commits; red if the adoption is dropped: the CHECK refuses the write and the merge fails), `TestPluginRuleOverrideVerbsNeverReachAMergedRow` (REVIEW ROUND 2, item 2; REVIEW ROUND 3, the setups named. Leg 1: the per-defect PUT on a merged rule's pattern-born defect X (minted `computed`, `custom_patterns.go:580`) drives two pairs in turn: the merged row's own pair answers 409 through the duplicate probe (`dupActivePatternTx`), then a different pair answers 200 with a NEW human replace custom targeting X and X's gate set; the `auto_merged` row is byte-identical after each. Leg 2, run AFTER leg 1's landing so X carries the gate (`ClearPatternOverride` refuses a gate-less defect with 409 at `overrides.go:237-239`, before `defectCustomIDsTx` runs, which would make the leg vacuous): the per-defect DELETE on X deletes exactly leg 1's human custom and clears the gate; the `auto_merged` row is byte-identical. Leg 3, the chain, with a SIGNATURE-LESS survivor (a defect created by hand, so the merge's broaden skips as `target-patternless`, `defect_merge.go:193-196`; a survivor with a signature receives a NEW human replace custom from the broaden at `defect_merge.go:450-464`, which runs before the re-point at `:535`, and the PUT would answer 409 on two customs, `overrides.go:116-119`): merge X into that survivor, the re-point adopts the row, and the per-defect PUT on the survivor rewrites that `accepted` row (the new pair, `mode = replace`) whose `created_by` is the human. Red: a `defectCustomIDsTx` widened to the pattern-born standalone turns leg 1 red on both pairs (the own pair finds the merged row as X's one custom and the no-op gate, `overrides.go:129-130`, answers 200 instead of 409; the different pair's UPDATE to `replace` at `overrides.go:138` is refused by the CHECK and the PUT fails); that widening leaves leg 2 vacuous (leg 1 never lands, so X stays gate-less and the DELETE answers 409 at `overrides.go:237-239`), so leg 2's mutant is the widening at the DELETE's call alone (`overrides.go:240`, the PUT's call at `:112` left narrow): leg 1 lands, and the DELETE finds both rows and removes the merged one; an adoption that leaves `created_by` the plugin turns leg 3 red); the db surface test, which also drives the ENGINE leg: a raw UPDATE that gives an `auto_merged` row a target is refused by the CHECK |
| 3 | the confirm gate stays | the gated standalone cell: flag 0, the switch's new line | `TestPluginRuleAutoMergedSuggestsNeverAttaches` (a failure matching an auto-merged rule and a computed fingerprint: the computed match lands, ONE open suggestion names the pattern-born defect, no custom link, no match on the pattern-born defect; red if the standalone branch attaches again); `TestPluginRuleSuggestionsBoundByShape` (REVIEW ROUND 1, FIX 3; REVIEW ROUND 2, item 1; REVIEW ROUND 3, item 1: a `.*` rule merged and N distinct failure shapes ingested: N open suggestions name the pattern-born defect, shapes already attached included; the switch OFF: 0 open suggestions NAME the pattern-born defect and the N shapes' rows are still `open` with `defect_id` NULL, `proposed_by` and `confidence` empty; a later failure of a released MISS shape (no defect claims it, no suggest-tier candidate) leaves its row OPEN and candidate-less, and a human rule's confirm gate created after OFF on a released miss shape refills its candidate; a later failure of a released ATTACHED shape resolves its row (`confirmed`, `defect_id` the attached defect, `defects.go:574-581`); red under a sticky dismiss on both legs (the row reads `dismissed`)) |
| 4 | one switch disables or revokes every rule of that plugin at once | the opt-in row; OFF revokes in one transaction and releases the suggestions; not-running silences; the booking's first statement locks the opt-in row so a flip waits for it (CODE REVIEW ROUND 1, item 3) | `TestPluginRuleOptInOffRevokesEveryMergedRule` (and its CODE REVIEW ROUND 1, item 5 leg: plugin B books while only plugin A's switch is ON, B's rows stay `proposed` — red under a switch read ignoring `plugin_id`); `TestPluginRuleOffWaitsForABookingOnPostgres` (the booking waits for the held row lock, the OFF queues behind it, the merged row is revoked; red on a booking that never locks) and `TestPluginRuleOffFirstTheBookingReadsItOffOnPostgres` (CODE REVIEW ROUND 2, item 2: the OTHER order — the OFF queues first, the booking behind it, and the booking reads the switch OFF and merges nothing; red under a lock moved BELOW the switch read, the one order the first pin could not see) (three merged rows, OFF, all three `revoked` with `optin_off`, three `pattern.revoke` rows, their open suggestions RELEASED: still `open`, `defect_id` NULL, `proposed_by` and `confidence` empty, none naming the three rows' pattern-born defects, none loads; a second plugin's rows untouched); `TestPluginRuleOptInOnMergesTheWaiting` (two waiting of two keys, ON, both merged, two `pattern.auto_merge` rows); `TestPluginRuleOptInOnMergesTheNewestContentPerKey` (two waiting contents of ONE key, ON: the newest merges, the other `revoked` with `superseded`, the counts say one merged and one superseded; REVIEW ROUND 1, FIX 6); `TestPluginRuleMergeSkipsAHeldPair` (REVIEW ROUND 1, FIX 2: a proposal whose pair an active human rule holds: the booking commits for the whole project, the row stays `proposed`, the ON answer always counts the skip and the summary row counts it when the booking changed a row (the landing proposal's insert is that change; a later spawn's booking of the same answer writes nothing: REVIEW ROUND 2, item 3); the reverse: a human create of a pair an active plugin row holds answers 409); `TestPluginRuleAutoMergeNeverReactivatesAVoidedDefect` (REVIEW ROUND 1, FIX 5: the pattern hash's defect is `invalid`: the row stays `proposed`, counted in the ON answer and in the summary row when one is written, the defect still `invalid`; a later accept reactivates it); `TestPluginRuleSilentWhenPluginNotRunning` (a stub host answering false: the row does not load) |
| 5 | an audit row per auto-merge | `pattern.auto_merge` IN the merge transaction | `TestPluginRuleAutoMergeWritesItsAuditRow` (N merges, N rows, actor `plugin:<id>`, `accepted_by` the opt-in's admin; red if the insert moves after commit: a failing booking leaves merges without rows, which the test proves by aborting after the merges) |

Plus, from THE CODE REVIEW OF RECORD (round 1, FIX-FIRST; its items
land here): `TestPluginRuleEditAdoptsHonoursActive` (item 1: the
adoption honours the body's `active`), `TestPluginRuleAcceptRunsTheFinalShapeLaw`
(item 2: the held pair's 409, the edited pair's rescue, the proposed
row's untouched foreign defect), `TestPluginRuleRevokeRefusesAnAuthoredRowByCode`
(item 4), `TestPluginRuleOptInAuditReadsTheSwitchBeforeTheFlip` (item
7a), and `TestPluginRuleSupersededOnAccept`'s actor leg (item 7b).
From THE CODE REVIEW OF RECORD, round 2 (FALLBACK, FIX-FIRST on three;
its record `_work/briefs/code-review-plugin-supplied-rules.round2.md`):
`TestPluginRuleEditAndOffReleasesTheRehashedDefectsSuggestions` (item 1,
the new logic defect: the release after a same-body edit),
`TestPluginRuleAdoptAnInactiveRefdReplaceSetsNoGate` (item 3: a ref'd
replace adopted inactive sets no gate and narrows nothing; red under a
gate block that ignores `active`), and the advisory
`TestPluginRuleAcceptWithEditRehashesAnOwnedDefect` (A-R2-2: the rehash
law's other half — an `auto_merged` row's own defect follows an
accept-with-edit; red under no rehash at all);
`TestPluginRuleReproposalIsIdempotent` (the same event booked
twice writes one row set and one summary row, and the second booking writes nothing over a persistent skip either: REVIEW ROUND 2, item 3), `TestPluginRuleSupersededOnAccept`
(accepting content B of key K revokes content A),
`TestPluginRuleMergeSupersedesTheKeysOtherContents` (REVIEW ROUND 1,
FIX 6: with the switch ON, booking content B of a key whose content A
is `auto_merged` merges B and revokes A as `superseded`, A's
suggestions released, still open and candidate-less; a key missing
from a later answer changes
nothing), `TestPluginRuleTombstoneStaysRevoked`
(a human-revoked content re-proposed stays revoked: the booking
changes nothing and writes no row, REVIEW ROUND 2, item 3), and the
end-to-end `internal/server/it_plugin_rules_test.go`: the test plugin
proposes through the real host, the booking lands per project, the
section's verbs answer the codes above, the RBAC battery's ORG columns
hold for the PUT (owner granted, viewer, developer, maintainer and the
org admin refused), and its PROJECT-role leg holds (REVIEW ROUND 1,
FIX 8: an org developer with a project `admin` override 200 and the row
written; the same developer with a project `maintainer` override 403
before any handler runs). From THE CODE REVIEW OF RECORD, round 3
(APPROVED — the change lands; its record
`_work/briefs/code-review-plugin-supplied-rules.round3.md`), advisory
A-R3-1's fold and pin: `TestPluginRuleEditAndOffOntoAnOwnedHashReleasesItsOwnDefect`
(an edit switched off onto a pair whose hash ALREADY owns a
pattern-born defect — a deleted human rule's survivor — releases the
rule's OWN defect, resolved BEFORE the rehash; red on the unfixed tree,
where the release named the mint's answer, the survivor, and one open
suggestion stayed on the rule's defect).

## 4. The migration and the sqlc queries

### 4.1 Migration `00060_plugin_rules.sql` (NEW, portable, one file)

```sql
-- +goose Up
ALTER TABLE custom_patterns ADD COLUMN proposed_by  TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN rule_key     TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN content_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN lifecycle    TEXT NOT NULL DEFAULT 'authored'
    CHECK (lifecycle IN ('authored', 'proposed', 'accepted', 'auto_merged', 'revoked')
           -- the fence's cross-column law (R-R3, Q-R2 RULED): an auto_merged
           -- row is standalone, supplement, flag off, by the engine too
           AND (lifecycle <> 'auto_merged'
                OR (target_defect_id IS NULL AND mode = 'supplement' AND auto_merge = 0)));
ALTER TABLE custom_patterns ADD COLUMN accepted_by  TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN accepted_at  BIGINT;
ALTER TABLE custom_patterns ADD COLUMN revoked_by   TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN revoked_at   BIGINT;
ALTER TABLE custom_patterns ADD COLUMN revoked_kind TEXT NOT NULL DEFAULT ''
    CHECK (revoked_kind IN ('', 'optin_off', 'superseded', 'human'));
-- PARTIAL (REVIEW ROUND 1, FIX 1): every pre-existing row reads ('', '', '')
-- on the identity columns; unpartial, this index would refuse a project's
-- second rule at migration time (proven on SQLite 3.37).
CREATE UNIQUE INDEX uq_custom_patterns_plugin_identity
    ON custom_patterns(project_id, proposed_by, rule_key, content_hash)
    WHERE proposed_by <> '';
CREATE INDEX ix_custom_patterns_plugin_live
    ON custom_patterns(project_id, proposed_by, lifecycle);
CREATE TABLE plugin_rule_optins (
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001' REFERENCES orgs(id),
    plugin_id  TEXT NOT NULL,
    auto_merge INTEGER NOT NULL DEFAULT 0 CHECK (auto_merge IN (0, 1)),
    set_by     TEXT NOT NULL DEFAULT '',
    set_at     BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (project_id, plugin_id)
);
-- +goose Down
DROP TABLE plugin_rule_optins;
DROP INDEX IF EXISTS ix_custom_patterns_plugin_live;
DROP INDEX IF EXISTS uq_custom_patterns_plugin_identity;
-- the added columns follow 00056's Down form and its note
```

Every existing row reads `authored` with '' provenance by the DEFAULTs;
no data is rewritten. THE IDENTITY INDEX IS PARTIAL (REVIEW ROUND 1,
FIX 1): `WHERE proposed_by <> ''`, because every row that exists
today reads `('', '', '')` on the identity columns and an unpartial
unique index would fail `CREATE UNIQUE INDEX` on any project that holds
two rules (proven by a SQLite probe: "UNIQUE constraint failed"),
and a human's second create after the migration would fail it too;
the partial predicate keeps the law where it belongs, among a plugin's
proposals, and the human rows keep their '' provenance. THE UP/DOWN
TEST SEEDS TWO ROWS IN ONE PROJECT FIRST (two `authored` rules with the
same '' identity), so the probe's failure is the test's red. The column
CHECKs are the two vocabularies (single-column, certain on both
engines) plus the fence's cross-column law on `lifecycle` (Q-R2,
RULED, REVIEW ROUND 1): SQLite 3.37 accepts and enforces a CHECK on
`ADD COLUMN` that names other columns and `DROP COLUMN` still works
under it (probed); Postgres is the up/down cycle test's to prove (task
2); no trigger. The Down drops the new table and indexes and the
columns in `00056`'s form (its SQLite note verbatim: the base files'
`DownTo(0)` chain rebuilds the table whole). Oracles: the up/down cycle
on both dialects with the two seeded rows, `migrations_complete_test.go`,
and the new `TestPluginRulesSurface` (the db package), whose ENGINE
leg drives a raw UPDATE that breaks the fence and expects the CHECK's
refusal.

### 4.2 `internal/db/queries/plugin_rules.sql` (NEW; ASCII-only comments; every statement carries `project_id`)

The `js_detectors.sql` shape: reads and inserts plus the lifecycle
transitions, each a compare-and-set (`:execrows`; 1 = moved, 0 = the
state had moved on), naming ONLY lifecycle columns beyond the from-state.

- opt-ins: `CreatePluginRuleOptin :exec`, `GetPluginRuleOptin :one`,
  `ListPluginRuleOptins :many`, `SetPluginRuleOptin :execrows`,
  `LockPluginRuleOptin :execrows` (CODE REVIEW ROUND 1, item 3: a
  portable no-op UPDATE of the project's opt-in row, the booking's
  FIRST statement — on Postgres it takes the row lock the flip's upsert
  then waits on, so no row merged under ON survives an OFF that
  commits; SQLite's single writer serializes the two anyway).
- proposals: `InsertPluginRuleProposal :exec` (`active` literal 0,
  `lifecycle` literal `proposed`), `GetPluginRuleByIdentity :one`,
  `ListPluginRuleSiblings :many` (same `proposed_by` and `rule_key`,
  another `content_hash`, `proposed` or `auto_merged`),
  `CountPluginRuleLiveRows :one` (the cap).
- transitions: `MergePluginRule :execrows` (`proposed` to
  `auto_merged`: `active 1`, `auto_merge 0`, `target_defect_id NULL`,
  `mode 'supplement'`, `accepted_by`, `accepted_at`; run only after
  the pair probe and the void probe passed, R-R8's gates),
  `RemergeRevokedPluginRule :execrows` (`revoked` with `revoked_kind =
  'optin_off'` to `auto_merged`, the same literals, the `revoked_*`
  cleared; the same two gates), `AcceptPluginRule :execrows`
  (`proposed` or `auto_merged` to `accepted`: `created_by`,
  `accepted_by`, `accepted_at`, `active 1`; the hand-written path's
  adoption, R-R10 — the re-point's), `AcceptPluginRuleShaped
  :execrows` (CODE REVIEW ROUND 1, items 1 and 2: the verbs' accept and
  the edit's adoption — the same compare-and-set carrying the WHOLE
  final shape in ONE statement, `active` the body's, the pair, the
  target, the priority, the mode and the flag the resolved shape's;
  A8's one statement, so no reader sees an accepted row on the
  proposal's pair and the CHECK passes on the result row. The NOTE FOR
  THE IMPLEMENTER (REVIEW ROUND 2, A8) stands for the re-point's bare
  compare-and-set: the lifecycle leaves `auto_merged` before the
  re-point's target write),
  `RevokePluginRule :execrows` (any plugin-origin live-or-waiting
  lifecycle to `revoked`, `active 0`, `revoked_by`, `revoked_at`,
  `revoked_kind`), `RevokeMergedPluginRulesByPlugin :execrows` (the
  switch OFF: every `auto_merged` row of `(project_id, proposed_by)`),
  `SupersedePluginRuleSiblings :execrows` (`proposed` or `auto_merged`
  siblings of a key to `revoked` with `superseded`; run after EVERY
  merge and re-merge as after an accept, REVIEW ROUND 1, FIX 6),
  `ReleasePluginRuleSuggestions :execrows` (REVIEW ROUND 1, FIX 3;
  REVIEW ROUND 2, item 1 renames it from the dismiss and changes its
  SET: R-R6's release law. Every OPEN `fingerprint` suggestion of the
  project with `proposed_by = 'custom'` whose `defect_id` is among the
  given defects STAYS `open` and loses its candidate: `defect_id NULL`,
  `proposed_by ''`, `confidence ''`; a `dismissed` row is never
  matched. Called by the switch's OFF, the human revoke and the
  supersede).

The hand-written SQL that stays hand-written: the pass's ORDER BY
(`custom_matcher.go`, the customs pass is hand SQL today), the
pattern-born mint (existing, extracted as `mintPatternBornTx` with the
reactivate flag: the human create passes true, the auto-merge false,
R-R8's gate b), the pair probe (`dupActivePatternTx`, existing: the
merge's gate a), the release passes (existing), and the projects
walk in the server (`SELECT id, org_id FROM projects WHERE kind <>
'virtual' ORDER BY id`, the `pluginEnablingOrgs` precedent's shape).
The generated `models.go` and `plugin_rules.sql.go` are regenerated with
the installed sqlc (v1.30.0) and committed.

## 5. The zones (one owner per file while this change is in flight)

THE ORDER: P (the host exposes the method, the capability, the hook and
`IsPluginRunning`), then D (the migration and the queries, so T
compiles against them), then T (the rules model), then S (the wiring,
the routes, the booking), then A (the route table) beside W (the web);
X (docs) with P. A zone never edits another zone's file; a seam a zone
needs from an earlier zone is the earlier zone's to expose.

- Zone P, the plugin host: `internal/plugin/protocol.go`
  (`PluginAPI`, `MethodDetectorRules`, the shapes), `resources.go`
  (the capability, its `importFormats.list` sentence at `:101`),
  `manifest.go` (the exported `ValidPluginID`, the `Formats` comment at
  `:132`), `host.go` (`registerRules`, the hook, `IsPluginRunning`, the
  adapter's removal), `protodoc.go`, `audit.go` (`AuditRulesRejected`),
  `errors.go` if a typed refusal is needed, `testplugin/main.go` (the
  double's default answer moved to the current version, R-R2: REVIEW
  ROUND 1, FIX 7), `internal/plugin/gendocs/main.go:76` (the
  deprecation sentence), `examples/plugins/hello/main.go` (`:14`,
  `:131`: the dead `importFormats.list` case), the package's tests
  (`host_test.go`, `detector_adversary_test.go`, `compat_test.go`, a new
  `rules_test.go`), the generated
  `schemas/plugin-protocol.v1.json` and
  `docs-site/docs/reference/plugins.md` (`go generate`). THE VALIDATOR
  SEAM (REVIEW ROUND 1, FIX 9a): `idPattern` (`manifest.go:156`) is
  unexported and the PUT handler (zone S, task 4) needs it; zone P
  exports `plugin.ValidPluginID(id string) bool`, the ONE validator,
  and the manifest loader and the handler share it.
- Zone X, the docs the host's drift test and the author guide read:
  `docs-site/docs/how-to/write-a-plugin.md` (the method's section),
  `docs/explanation/plugins.md` (the lifecycle comment's twin).
- Zone D, the DB: `internal/db/migrations/00060_plugin_rules.sql`,
  `internal/db/queries/plugin_rules.sql`, the regenerated
  `internal/db/queries/plugin_rules.sql.go` and `models.go`, and the db
  package's tests.
- Zone T, the triage rules: `internal/triage/custom_matcher.go`,
  `custom_patterns.go` (the mint extracted as `mintPatternBornTx`), the
  NEW `plugin_rules.go`, `defect_merge.go` (the hand-written path's
  adoption, R-R10 and R-R14: REVIEW ROUND 1, FIX 4;
  `overrides.go` is NOT in the zone: REVIEW ROUND 2, item 2),
  `plugindetector.go` (the interface line), and the tests (the NEW
  `plugin_rules_test.go`, `custom_patterns_test.go`, and
  `plugindetector_test.go`, whose `fakePluginHost` at `:735-746` is the
  interface's only other implementer: REVIEW ROUND 1, FIX 9b).
- Zone S, the server: `internal/server/routes_plugin.go` (the rules
  channel, its drainer, `bookDetectorRules`, the projects walk),
  `routes_custom.go` (the four handlers; the PUT reads its plugin id
  from the `{id}` segment and validates it through
  `plugin.ValidPluginID`, zone P's seam; its answer carries merged,
  superseded and skipped), `openapi.go` (the table) and its golden,
  `it_plugin_rules_test.go` (NEW; the PROJECT-role leg of the PUT's
  oracle, R-R6: REVIEW ROUND 1, FIX 8).
- Zone A, the auth route table: `internal/auth/routes.go` (four lines)
  and the RBAC battery's body table for the PUT
  (`internal/server/it_rbac_test.go`, one entry). `internal/auth/audit.go`
  is READ-ONLY. THE TOKENS (REVIEW ROUND 1, FIX 9c): `ResolveRoute`
  (`routes.go:852-862`) treats only its LISTED tokens as params and
  `{pluginId}` is not one, so the PUT's plugin-id segment is `pID`
  (`{id}`): `proj("custom-patterns", "plugin-opt-ins", pID)`; and the
  literal `GET .../custom-patterns/plugin-opt-ins` is listed BEFORE
  `GET .../custom-patterns/{id}`, the `defects/timeline` precedent
  (`:239-243`: both would fall through to `{id}` with the same scope,
  the literal keeps the table honest).
- Zone W, the web: `web/src/components/defects/CustomPatternsSection.vue`,
  `customPatterns.ts`, `CustomPatternEditor.vue`, `CustomRuleControls.vue`
  (the activity labels), `web/src/api/types.ts`, the specs
  (`defectsCustomPatterns.spec.ts`, a NEW `pluginRuleOptIn.spec.ts`)
  and one journey.

Zones P and S both touch the plugin plane's event plumbing: P exposes
the hook type; S consumes it. Zones T and S share no file. Zones A and
S share no file (`it_rbac_test.go` is A's for this change).

THE OPENING CONDITION (AGENTS.md rule 3; REVIEW ROUND 1, FIX 9d): zones
S, T and W open only when the lanes holding their files have landed.
Today `internal/server/routes_plugin.go` is held by fix-env-planes-close,
add-full-server-close and fix-lint-context; `internal/triage/` by the
lint lane's zone Z5 (fix-lint-context); `web/src/components/defects/**`
by add-ui-page-anatomy lane B. The master does not open S, T or W
before those land, whatever zone P, X and D's state. At opening, this
design's `routes_plugin.go:1537`, `:1580`, `:1621` and `:1928` citations
(`auditInsertTx`, `describeObserved`, `runGenerationDrainer`,
`bookPluginGeneration`) are RE-READ against the landed file before a
line is written, and so are `custom_matcher.go:201` and `:290-296`,
`custom_patterns.go:313` and `:382`, `defect_merge.go:323-383`,
`overrides.go:109-196` and `:226-278` (ADVISORY A10: every
`overrides.go` citation was one line low since 30c9c974, which also
shifted `custom_matcher.go` by one line and `defect_merge.go` by two to
four; RE-READ AT ZONE T'S OPENING, 2026-12-03, every citation above
corrected in the commit that uses it), and `host.go:779-807` (the block now `:822-839`); a shifted
citation is corrected in the design in the same commit as the code that
uses it.

## 6. What stays out, and why

- The customs kind file and the archived order-law and allow-list tests
  (R-R14): untouched.
- `matcher.go`, `retriage.go`, `custom_backfill.go`: untouched; the
  gated cell is reached through the existing `default` branch.
  `defect_merge.go` is edited ONLY for the hand-written path's adoption
  (R-R14; REVIEW ROUND 1, FIX 4); `overrides.go` is untouched, its two
  verbs cannot reach a plugin row (REVIEW ROUND 2, item 2).
- A plugin PREVIEW of its rules (how many failures each would match):
  the exact preview is the human's at accept; a per-proposal preview at
  booking is the breadth question (Q-R4, ruled) in another coat.
- A withdrawal inferred from a key missing a later answer (R-R8 rules
  silence is none; Q-R10).
- A manifest `rules:` key (R-R2), a priority on the wire (R-R9), a
  target on the wire (R-R3).
- The detection policy's enabling planes as the project set (R-R8).
- MCP verbs, a boot key, a first-party rules pack (R-R12).
- The `importFormats.list` removal's own compat-fixture rewrite is IN
  (zone P), RULED (Q-R1, REVIEW ROUND 1); a change of its own was the
  alternative.

## 7. Risks and trade-offs

- The first sight of a rules plugin writes up to P x 100 rows across
  P transactions on the drainer; a server with thousands of projects
  sees a longer first booking (the retry discipline absorbs a missed
  attempt; the booking is idempotent). Bounded by `pluginRulesCap` per
  plugin per project.
- The gated cell changes what a standalone with the flag OFF means in
  the pass (today impossible; from now on the fence's cell). The human
  API never writes it, and the standalone human create still forces the
  flag on (`custom_patterns.go:313`), which a pin re-asserts.
- A plugin rule's suggestion outranks the message-only tier's hint when
  the computed ladder misses (every tier-0 suggester's law). A human
  decides either way; the suggestion's candidate names the pattern-born
  defect, whose provenance (`proposed_by`) the section shows.
- `plugins:write` at the project plane is a new combination (an admin
  resource on a project lane). The RBAC battery (the org columns) and
  the end-to-end project-role leg (REVIEW ROUND 1, FIX 8) and the
  monotonicity property are its oracles; if the property test needs the
  new lane's class, zone A extends it, and a failure there re-opens
  Q-R3.
- The API bump to 1.3.0 removes the last 1.0.x format adapter: a 1.0.x
  format plugin is refused at spawn from now on, named. Alpha law; the
  first-party plugins are unaffected (R-R2). The test double answered
  1.0.0 by default, so every test declaring the capability over it
  would have been refused with the plugin; the double's default moves
  and the three foreign packages stay green unedited (REVIEW ROUND 1,
  FIX 7).
- The switch ON merges every waiting proposal at once, newest content
  per key (R-R6, R-R8). The UI says how many before the flip; each
  merge is fenced and audited; a held pair or a voided pattern-born
  defect skips its proposal and is counted, never failing the
  project's booking (REVIEW ROUND 1, FIX 2 and FIX 5).
- A hostile or careless rules plugin with the switch on opens one
  medium-confidence suggestion per failure shape the project sees
  (R-R4's honest bound; REVIEW ROUND 1, FIX 3 and Q-R4). OFF RELEASES
  them in its transaction: none names the rule's pattern-born defect
  afterward, and the shapes' rows stay open, candidate-less, so no
  triage question is silenced for good (REVIEW ROUND 2, item 1). The
  owner reads that number before the
  first opt-in.
- The hand-written path adopts a plugin row before a human's write
  (R-R10, FIX 4): without the adoption the cross-column CHECK would
  fail the whole merge; the adoption is what keeps the merge atomic.
  `overrides.go`'s verbs are untouched and are pinned never to reach a
  merged row (REVIEW ROUND 2, item 2): if `defectCustomIDsTx` ever
  learns another reach, `TestPluginRuleOverrideVerbsNeverReachAMergedRow`
  goes red before the fence does.
- A summary audit row needs a change (R-R7; REVIEW ROUND 2, item 3): a
  plugin that sits at the cap, or whose proposals are all held, voided
  or tombstoned, writes no `pattern.propose` row at its later spawns,
  so its steady-state refusals are read in the row of the next booking
  that changes something, never in a row per spawn.
- The cross-column CHECK rides `ADD COLUMN` on SQLite (probed) and is
  Postgres's to prove in the up/down cycle (Q-R2); a refusal there
  re-opens the trigger alternative, not the fence.

## 8. Questions: the ruled ones and the owner's

RULED (the opus review of record, round 1, ruled Q-R1 to Q-R8; none
BLOCKED; REVIEW ROUND 1); the owner's contrary word re-opens the named
ruling:

| Q | Ruling | Decided by |
|---|---|---|
| Q-R1 | The removal of `importFormats.list` rides 1.3.0 in this change (R-R2), PROVIDED FIX 7 (the test double's default answer) is done. | House law (`MethodDeprecationsRemovedIn = "1.3.0"`, `protocol.go:84`) plus the owner's ruling 3 of 2026-12-02 ("We are in alpha without customer, just add breaking api changes") |
| Q-R2 | The cross-column CHECK is TAKEN as well as the writers' law (R-R3, 4.1): FIX 4 showed the writers' law alone does not hold. SQLite accepts and enforces the CHECK on `ADD COLUMN`, and `DROP COLUMN` still works (probed); Postgres is left to the up/down cycle test. No trigger needed. | Reviewer |
| Q-R3 | `plugins:write` at the project plane, admin only (R-R6), PROVIDED FIX 8 (the project-role leg) is done. | Advice: "a project admin has opted" |
| Q-R4 | No breadth check at auto-merge (R-R11; the advice lists five fences, not six), but the cost is stated honestly per FIX 3 (R-R4: one suggestion per shape). The owner may reopen it after reading the real number. | Advice |
| Q-R5 | No MCP verbs (R-R12). | House posture (the JS authoring ruling) |
| Q-R6 | No first-party rules pack (R-R12). | Scope; the advice names none |
| Q-R7 | Turning ON merges the waiting proposals, newest content per key (R-R6, R-R8). | Advice: "opted that one plugin into auto-merge"; see A1 (the count is the last read's, the answer's is true) |
| Q-R8 | "The confirm gate stays" means the auto_merge-off cell: the rule never attaches (R-R4). If the owner meant that an auto-merged standalone may attach to its own pattern-born defect, the cell, its pin and the DoS reading change; the priority cap and the no-target law stand. | Advice's letter |

NON-GATING, the owner's to contrary (both found sound in REVIEW ROUND
2): Q-R9 (REVIEW ROUND 1, A5): the PUT
accepts the project admin's API key as the actor; a key an operator
hands a plugin as its credential would let that plugin flip its own
switch (a plugin's own `torp_` token cannot call the API); requiring a
human session for the PUT is the owner's call. Q-R10 (REVIEW ROUND 1,
FIX 6): a key missing from a later answer changes nothing (R-R8); the
alternative is a `withdrawn` revoke kind mirroring the describe's
snapshot replacement, which adds a fourth transition (a re-proposed
withdrawn row back to `proposed` with the switch off) and is not taken.

THE OWNER'S, BLOCKED: none. Every question above is a confirmation of
the advice's letter, not a gap in it; the advice's own "what would
change my mind" (plugins fully trusted) was answered by the ruling
("Do all this").

## 9. Rulings of the UI fix rounds, with the reason

THE OPUS UI REVIEW OF RECORD, ROUND 3 (`_work/briefs/ui-review-plugin-supplied-rules.round3.md`,
FIX-FIRST on four P1 and five P2), is folded here by FIX ROUND 4 (the
owner's "5. Do all this", 2026-12-02; the master's dispatch named this
section "design 10" by the house habit: this design ended at section 8,
so its rulings take the next number).

1. **Proposals are grouped by plugin in the section** (THE MASTER'S
   RULING, 2026-12-04, on P1-1). One sub-row per plugin carries the
   plugin's id ONCE and its count in the switch block's own words
   ("3 waiting · 1 merged"); the rows under it carry the KEY alone as
   their badge. A plugin id is not a ULID (STYLEGUIDE.md, the plugin
   state chips: the short-id law does not recast it), so the display law
   (AGENTS.md rule 7) keeps it WHOLE: it ellipsizes only past the pane,
   the same whole id on its title, the way the switch block shows it; the
   row's CPT- id keeps the prefix plus the last seven, the full id in the
   title (`groupProposals`, `proposalTitle` in `customPatterns.ts`).
   - WHY: a per-row badge had to hold "plugin <id> · <key>" on a 350px
     line beside a state chip, an author line, a count and two verbs. At
     1440 the id shrank to one glyph ("ı · rule-2"), and two plugins
     sharing the keys `rule-1`/`rule-2` read as identical rows: the
     provenance the delta asks for (the plugin id, the key, the author)
     was on the wire and not on the screen. Per-row trimming cannot fix
     it (the review's prototype hid the author line and still read
     "plugin a… · rule-1"): the id needs a line of its own, and once it
     has one, repeating it per row is noise.
   - WHAT LEFT THE ROW, AND WHERE IT WENT: the author line (the sub-row
     names the author; for an auto-merged rule the admin whose switch
     allowed it rides the row's `title` with the plugin and the key) and
     the lifecycle fact (the group's note states both sentences, and the
     state chip's `title` carries each row's fact, `lifecycleFact`). Task
     6's "a provenance badge naming the plugin id and the key, the author
     line" and its zone ruling (e) ("the provenance giving way in the
     order fact, author, badge, each ellipsizing on its own") stand
     amended by this ruling and the next; the main list's plugin-origin
     rows keep their badge and their author line (they have the room).
   - THE ACCEPTANCE (the review's own): two plugins with ids over 25
     characters that share keys, at 1440, 820 and 390 in both themes:
     every proposal's plugin is readable and its key is whole, and no
     member of line 2 paints a fragment. Pinned by the unit spec (the
     grouping, the badge, the absent author line) and by the journey in
     a real browser (`expectLine2Whole` at 1440).

2. **Line 2 wraps; it never clips** (P1-2). The proposals' second line
   holds whole members only (the state chip, the key, the match count:
   `flex: none`, no ellipsis) and the meta line wraps (`flex-wrap`): a
   member that does not fit takes its own meta line beside the verbs. At
   the 350px pane an auto-merged row reads `[auto-merged] [rule-2]` over
   `Matched 0`; at 820 and 390 it reads on one line.
   - WHY: round 1's law shrank the members in a give-way order under one
     `overflow: hidden`; the micro change's 7ch floor on the author line
     (fix-micro-2026-12-04, item 6) then stopped the line from giving
     way, and the count overflowed by 8px ("Matched" without its number).
     A status, a key and a count are read whole or not at all, and
     wrapping is the one law that holds at every pane width without a
     container query (unruled) or a magic number.

3. **The focus law of the section** (P1-3, P1-4, P2-8). The switch is
   never `disabled` while its flip is in flight (`aria-disabled` and
   `aria-busy` read busy; the flip refuses the re-entry itself), because
   a disabled button drops keyboard focus to the body; and a re-read
   never swaps the body for the loading paragraph after the first read
   (over an empty list that unmounted the switch block and its focus
   with it: found by P1-3's own pin). Accept opens with focus on the
   editor's message field; Cancel or Escape returns to the row's Accept
   (Escape in the ACCEPT editor alone: the create and edit editors keep
   the stack's Esc); a landed accept, a confirmed revoke or a row that
   moved on lands on the Accept of the proposal that followed it, else
   the accepted rule's Edit in the main list, else the section's toggle:
   never the body.
   - WHY: the v-if swaps removed the focused control each time (the
     editor replaced the verbs; a tombstone has no verb), and the
     review's keyboard walk landed on the body after each. jsdom never
     blurs a control by itself, so the unit pins state the cause and the
     journey observes the effect in a real browser. The human Edit
     verb's own focus loss is the micro change's (routed by the master),
     not this law's.

4. **The smaller folds** (P2-5 to P2-7, P2-9), each the review's own
   wording: the collapsed byline counts before it explains ("3 patterns ·
   6 plugin proposals · they match before generated signatures"; task
   6's zone ruling (f) stands amended to this order, collapsed); the
   breadth confirm says Accept in accept mode ("Accept the broad
   pattern"); a disabled switch's title is its reason and
   `aria-describedby` links the consequence and the reason lines; and
   tombstones follow the live rows in the main list (a revoked rule never
   leads the human's live ones).

5. **A switched-off adoption never resurrects a human-voided defect** (THE
   OWNER'S RULING, 2026-12-04, on the master's suggestion he approved with
   "Do the 3 points as u suggested"; the code review of record, round 3,
   A-R3-2). In the owner's words: "A switched-off adoption must NOT
   resurrect a human-voided pattern-born defect: REACTIVATE ONLY WHEN THE
   ADOPTED RULE IS ACTIVE IN ITS FINAL SHAPE". The master's suggestion he
   approved adds: a later activation leaves the rule quiet over the voided
   defect, exactly as any human rule behaves over a voided defect today.
   - THE CODE: `acceptPluginRuleTx` passes the accept's `active` (the
     body's, default on) as the mint's `reactivate` flag, so the one
     reactivation of the accept law runs only for an active final shape;
     an off shape over a voided defect leaves it `invalid` (the mint
     answers voided, which is not a refusal there). Nothing else moved:
     the edit's activation never mints (it never did), so a later
     activation of the adopted rule leaves the defect void with no further
     change.
   - WHY: the accept law's "a voided one comes back by a human's hand"
     read the hand as the accept's alone. A hand that switches the rule
     off is not asking for the defect back: the review's scratch showed a
     voided defect reading `new` under a rule adopted `{"active": false}`.
     Reactivating there undid a human's void by the act that declined the
     rule.
   - THE ORACLES: `TestPluginRuleSwitchedOffAdoptionLeavesAVoidedDefectVoid`
     (the edit's adoption and the accept verb, red on the base),
     `TestPluginRuleLaterActivationLeavesTheVoidVoid`,
     `TestPluginRuleActiveAdoptionStillReactivatesAVoidedDefect` (the accept
     law unchanged) and the Postgres twin of the three,
     `TestPluginRuleVoidedDefectAdoptionRulingOnPostgres`. Mutant: the mint
     back to `reactivate` always on reds the first, second and twin.

6. **The editor's strips, the human Edit verb and the byline** (the opus UI
   reviews of record, round 3's note and round 5, A and B, routed by the
   master into FIX ROUND 5). Escape or Cancel on the accept, save and
   breadth confirms returns focus to the commit verb that armed them (the
   delete confirm to Delete): the actions row is `v-if`'d away while a
   strip is armed, so the verb is re-mounted and takes focus on the next
   tick (`cancelStrip`); a landed save never calls it. The human Edit verb
   follows the accept's law: the editor opens with focus on its message
   field, Cancel and a landed save return focus to the row's Edit, a delete
   to the section's toggle. The byline counts LIVE rows only (a revoked
   row is a tombstone that matches nothing, so it is no pattern: after a
   switch-off it no longer reads "7 patterns" over 3 live rules).
   - WHY: the same v-if swap as item 3 dropped focus to the body in every
     keyboard accept that passes through a confirm; the byline's count
     predates this change and counted `humanRows`, tombstones included.

