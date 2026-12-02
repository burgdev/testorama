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
  (`internal/auth/routes.go:281` to `:293`), the developer's triage
  bundle (`internal/auth/scope.go`, `ProjectRoleScopes`).
- The pass (`internal/triage/custom_matcher.go`): `loadCustomCandidatesTx`
  (`:179`) loads the ACTIVE rows `ORDER BY priority DESC, created_at, id`
  (`:185`) once per project per batch (the `overrideBatchCache`);
  `customPassTx` (`:215`) answers the FIRST matching candidate, and its
  switch (`:247` to `:253`) is the 2x2: standalone or replace+on
  ATTACHES and suppresses the computed ladder; replace+off SUGGESTS on
  the target and suppresses; supplement+on writes a custom-kind link
  beside the computed match; supplement+off lets the computed match land
  and suggests on the target. `resolveMatchTx` (`:341`) is the one
  resolution engine; `matchResultTx` (`internal/triage/matcher.go:143`)
  mints the confirm gate's suggestion (`:180`, `:189`) with
  `proposed_by = 'custom'`, one OPEN suggestion per (project, fp_type,
  fingerprint) by `uq_suggestions_live_fp` (migration 00006).
- A standalone create forces the routing flag ON
  (`custom_patterns.go:256`, "standalone attaches directly") and mints
  its pattern-born defect in the same transaction (fix 9, `:204`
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
  `initialized` (`host.go:791` to `:808`, gated by the negotiated
  version at `:800`; `registerDetectors` `:2043`), validated against the
  manifest under a text law (`cleanDetectorText`: byte caps, no control, line
  separator, zero-width or bidirectional character), and stored on the
  plugin state; a refusal is a protocol error that follows the
  restarting-then-disabled arc and writes
  `plugin.detector_describe_rejected` (`internal/plugin/audit.go`).
- The hook `Options.OnDetectorDescribe` (`host.go:115`) fires on the
  supervise goroutine after the state transition (`:2077`); the server
  hands it to the generation drainer (`routes_plugin.go:1553`,
  `runGenerationDrainer` `:1593`), which books it with retries
  (`bookPluginGeneration` `:1725`) and writes its audit row IN the
  booking transaction (`auditInsertTx`, `:1510`).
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
- The plugin API: `PluginAPI = "1.2.0"` (`protocol.go:47`),
  `PluginAPIRange = ">=1.0.0 <2.0.0"`; `MethodDeprecationsRemovedIn =
  "1.3.0"` (`:78`) and the one deprecated method, `importFormats.list`,
  is served to 1.0.x plugins by the adapter at `host.go:779` to `:787`
  ("removed at 1.3.0"). `TestDetectorCapabilityInProtocolReference`
  pins the current version (`detector_adversary_test.go:340`);
  `TestPreviousMinorPluginAgainstCurrentHost` drives the 1.0.0 fixture
  through that adapter (`compat_test.go:150`, the send at `:303`).

### 1.3 The audit plane and the transactional row

- `internal/auth/audit.go`: `AuditWriter.Record` is best-effort, bounds
  the before and after JSON to 4 KiB with a marker, and stamps the
  tenant org from the context. Actions are strings; the metric counts
  each action. The triage service's hook is wired in
  `internal/server/server.go:504`; triage writes AFTER commit because
  the write pool is one serialized connection and an in-tx write through
  the hook would self-deadlock (`internal/triage/defects.go:826`). The
  server's generation booking writes its row IN its transaction through
  `auditInsertTx` (`routes_plugin.go:1510`, the JS Activate precedent).
  The sqlc `InsertAudit` (`internal/db/queries/settings.sql:36`) takes
  any `DBTX`, so a transaction can carry it.

### 1.4 The RBAC ladder and the project admin

- Project roles `viewer < developer < maintainer < admin` plus
  `service` (`scope.go`). The developer carries `defects:write`; the
  maintainer adds `project-settings:write`; the admin is the flat `*`
  that "covers PROJECT routes only". `adminResources` (`scope.go:87`)
  names the resources `read:*` never unlocks: `plugins` is one, and
  today every `plugins:read|write` route is an instance-plane lane
  (`routes.go:786` to `:795`). The org owner carries the content `*`;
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
advice's letter made concrete in this tree.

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
  switch, R-R6), `superseded` (a newer content of the same key was
  accepted or merged, R-R10), `human` (a human's revoke). `active = 0`.

The identity of a plugin's proposal is `(project_id, proposed_by,
rule_key, content_hash)` (a unique index). A plugin that changes a
rule's regex proposes a NEW content: a new row, `proposed` again, never
a silent edit of a live one. The content hash covers the regex pair
only (a renamed rule with the same regex is the same proposal; its
stored name is the one first proposed).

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
  current version, so none of them changes. (Q-R1, non-gating, carries
  the alternative: the removal as a change of its own before this one.)
- The call: once per process spawn, after `initialized` and after the
  detector describe when the plugin declares both, under the call
  budget (`DefaultCallTimeout`, 5 s), params `{}`. The host sends NO
  identity: no project, org, case, result or defect id crosses in
  either direction; a rules plugin needs none (it supplies its static
  set).
- The result: `{"rules": [{"key", "name", "description?",
  "messageRe", "traceRe"}]}`. At most 100 entries; the answer at most
  `DetectorMaxResponseBytes` (4 MiB). `key` matches
  `^[a-z0-9][a-z0-9-]{0,63}$` (the detector id shape, `manifest.go:277`)
  and is unique within the answer; `name` is required, at most 80 bytes
  (`DetectorNameCap`), `description` at most 400 (`DetectorDescriptionCap`),
  both under `cleanDetectorText`'s law; each regex at most 2 KiB, the
  pair never both empty (the human path's `validatePatternPair`), each
  compiling under the host's engine (Go RE2: no backtracking, so a
  regex cannot stall the host; the cap bounds the compile and the
  stored text).
- CLASSIFIED, NOT TRUSTED (the detect law): STRUCTURAL garbage refuses
  the WHOLE answer (the result over the cap or not an object, `rules`
  absent, null or not a list, more than 100 entries, a duplicate key, a
  malformed key, a missing or empty `name`, or a REFUSED FIELD, below)
  and writes `plugin.rules_rejected`, one row per refused spawn, naming
  the field; CONTENT garbage drops the ENTRY and counts it in a
  rate-limited log line (a non-compiling regex, an over-long regex, an
  empty pair, an unclean or over-long `name` or `description`). A
  plugin whose every entry is dropped is a refused answer.
- REFUSED BY PRESENCE (the describe's `refines` precedent): an entry
  carrying `targetDefectId`, `target`, `defectId`, `mode`, `autoMerge`
  or `priority` refuses the whole answer. These are exactly the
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
  transition like the describe's, never on the supervise goroutine's
  critical path. A plugin that declared the capability but negotiated
  below 1.3.0 is never asked (a warning, the detector block's shape).
- The test double gains `TESTPLUGIN_RULES` (`ok` with N rules,
  `garbage-structural`, `garbage-content`, `target-field`, `hang`), the
  `TESTPLUGIN_DETECTOR_MODE` precedent.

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
the WRITERS': every lifecycle write is one of the sqlc compare-and-set
statements (section 4), which spell the fenced columns literally and
name the from-state in their WHERE; a db surface test drives each
unlawful transition through the generated code and reads 0 rows (the
`js_detectors` surface precedent, `db.TestJSDetectorGenerationsSurfaceIsImmutable`,
minus its trigger). If the up/down cycle test on both dialects proves
SQLite accepts an `ADD COLUMN` CHECK that names another column, the lane
adds the three as column CHECKs too; the writers' law holds either way
(Q-R2, non-gating).

WHY: "it can never be a `replace` over a defect a human linked" is
strongest when the thing it forbids cannot be said on the wire at all.
A human who accepts a proposal may give it a target and a mode in the
accept body (R-R10): that is the human's authorship, not the plugin's.

### R-R4 The gated standalone cell: the confirm gate stays (guard 3)

An `auto_merged` row is stored `target_defect_id NULL`, `mode =
supplement`, `auto_merge = 0`. Today no row has that shape (a
standalone create forces the flag on, `custom_patterns.go:256`), and
the pass's switch (`custom_matcher.go:247`) attaches ANY standalone. So
the switch gains one line: the standalone branch attaches only when
the flag is ON; a standalone with the flag OFF falls through to the
`default` branch (`:253`), which is the supplement+off cell: the
computed ladder proceeds UNTOUCHED and the rule's contribution is ONE
confirm-gate suggestion on its pattern-born defect. THE CONSEQUENCE,
stated: an auto-merged rule never attaches a failure, never suppresses
the computed ladder, never writes a link, and never touches a defect it
did not bear; the most it does is put a shape in the queue for a human
(one OPEN suggestion per fingerprint, `uq_suggestions_live_fp`), and,
as every tier-0 suggester, its suggestion outranks the message-only
tier's hint when the computed ladder misses. A hostile `.*` rule
auto-merged by an opt-in therefore queues ONE suggestion, not a flood,
and attaches nothing. The human API keeps its law: a HUMAN cannot
create a gated standalone (the existing 400 "auto_merge needs a
signature reference"), the cell is reached only by the auto-merge
writer; the accept body may choose it only through a ref'd
supplement+off shape, as today.

WHY: "the confirm gate stays" read as the advice wrote it: the 2x2's
gate (matches arrive as suggestions) is not removed by auto-merge; and
the DoS reading of tier-0 (suppress the ladder for any failure a regex
matches) is closed by never suppressing.

### R-R5 The priority fence (guard 1)

`loadCustomCandidatesTx`'s ORDER BY (`custom_matcher.go:185`) becomes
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
  cannot flip it. `TestRBACRouteTableRoleColumns` is the boundary's
  oracle (Q-R3, non-gating: the alternative is `project-settings:write`,
  the maintainer's rung, if the owner reads "project admin" loosely).
- ON: one transaction sets the row (`set_by`, `set_at`) and
  auto-merges EVERY `proposed` row of that plugin in that project
  (R-R8), one audit row per merge (R-R7) and one `pattern.opt_in` row
  naming how many merged. WHAT YOU SEE IS WHAT MERGES: the switch shows
  "N proposals waiting will be merged" before it is flipped.
- OFF: one transaction clears the flag and REVOKES every `auto_merged`
  row of that plugin in that project (`revoked_kind = optin_off`),
  running each row through the existing release pass
  (`releaseCustomTx`: a standalone's occurrences keep their links by
  the standalone-clear ruling, so there is nothing to release but the
  row's liveness; the pattern-born defects live on), one audit row per
  revocation and one `pattern.opt_in` row naming how many. `accepted`
  rows are NOT touched: a human ratified each. `proposed` rows stay
  proposed (inert). Turning the switch off and on again is a cycle an
  admin can reason about: every rule the plugin merged is gone at once,
  and nothing comes back without the plugin proposing it again.
- RE-PROPOSAL: at a later `detector.rules` booking with the switch ON,
  an `optin_off`-revoked row the plugin still proposes is merged again
  (a new audit row); a `superseded` or `human`-revoked row is a
  TOMBSTONE: never merged again, counted in the booking's summary row.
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
| `pattern.propose` | `plugin:<id>` | `plugin-rules:<pluginId>@project:<id>` | a booking that changed something (new proposals, merges, tombstones skipped) | IN the booking transaction |
| `pattern.auto_merge` | `plugin:<id>` | `pattern:<id>` | EVERY auto-merge and re-merge | IN the same transaction as the merge |
| `pattern.opt_in` | the admin (`user:<id>`, or the key) | `plugin-opt-in:<pluginId>@project:<id>` | the switch flips, either way | after commit (the human path's law) |
| `pattern.accept` | the human | `pattern:<id>` | an accept | after commit |
| `pattern.revoke` | the human, or `system` | `pattern:<id>` | a human revoke; one per row the switch revokes | the human's after commit; the switch's IN its transaction |

The in-transaction rows go through the sqlc `InsertAudit` on the
booking's own `*sql.Tx` (any `DBTX`), with the project's org as the
tenant stamp and the before/after bounded to 4 KiB with the writer's
marker (a triage-local bound, the server's `auditInsertTx` precedent;
`internal/auth/audit.go` is not edited). The reason for the split is
the reason the house audits after commit everywhere else
(`defects.go:826`): the shared writer is one serialized connection.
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
no-op. BOUNDS: at most 100 rules per call (R-R2) and at most 100
live-or-waiting rows (`proposed`, `auto_merged`, `accepted`) per
plugin per project (`pluginRulesCap`); a rule beyond the cap is counted
in the summary row and not written. The first sight of a plugin writes
at most P x M rows (P projects, M rules); every later spawn is P
point-read transactions that write nothing. A project created after a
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
  The accept runs the create path's whole law on the final shape: the
  2x2 (a ref needs a visible target, the honest 404; a standalone
  rejects an explicit flag and a supplement mode), the pair dedup 409,
  the EXACT breadth preview with its 409 `pattern-breadth-confirm`, the
  pattern-born defect minted in the same transaction for a standalone
  (the existing reuse probe), and the narrowing pass for a ref'd
  replace. It then sets `lifecycle = accepted`, `created_by =
  accepted_by = the actor`, `accepted_at`, `active = 1`, and supersedes
  the key's OTHER contents (every other `proposed` or `auto_merged` row
  of the same `(proposed_by, rule_key)` becomes `revoked`,
  `revoked_kind = superseded`). Refusals: 404 (unknown or foreign id),
  409 `pattern-not-a-proposal` (an `authored` or `revoked` row).
- AN EDIT ADOPTS: `PATCH` on an `auto_merged` row is the accept with the
  edits (the human becomes the author; the row leaves the fence).
  `PATCH` on a `proposed` row answers 409 `pattern-not-a-proposal`
  ("accept it; the accept body carries the edits"); on a `revoked` row
  the same 409. `PATCH` on `authored` and `accepted` rows is unchanged.
- `POST .../{id}/revoke`, body `{note?}`, scope `defects:write`, on any
  plugin-origin row (`proposed`, `accepted`, `auto_merged`): the row
  becomes `revoked` with `revoked_kind = human`, `revoked_by` the
  actor; a live row runs the release pass first. 400 on an `authored`
  row (`pattern-not-plugin-authored`); a second revoke is a 200 no-op.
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
costs (one suggestion, R-R4). Q-R4 carries the question whether a broad
proposal should wait for a human instead of merging.

### R-R12 No MCP verb, no boot key, no first-party rules pack

- The MCP surface gains no verb for accept, revoke or the opt-in: the
  JS authoring ruling's posture ("authoring executable content stays on
  the human-in-the-loop GUI/HTTP lanes") applies to a trust switch and
  to the act that makes a plugin's regex a routing rule (Q-R5,
  non-gating).
- No boot key: the caps are constants (`pluginRulesCap = 100`,
  `pluginRulesPerCall = 100`, `pluginRulesRegexCap = 2 KiB`), the
  switch is a row.
- The first-party and example plugins declare no rules capability in
  this change (Q-R6, non-gating).

### R-R13 No dated API version cut

The custom-patterns list gains fields and the route table gains four
routes; nothing existing is renamed or removed. The fixture gate's
scenario does not cover the custom-patterns routes, and the house's
precedent for additive fields is "NO version cut, additive-within-major
per the API law" (`it_version_test.go`, 2026-11-06). The OpenAPI golden
is regenerated.

### R-R14 The archived customs files are edited here, by ruling

The plugins spec's "The customs kind is the platform's view of the
existing pass" allows an edit to `custom_matcher.go`, `custom_patterns.go`
and their siblings only when "a master ruling recorded in the design
names the edit". THIS IS THAT RULING: this change edits
`internal/triage/custom_matcher.go` (the ORDER BY of `:185`, the
standalone branch of the switch at `:247`, the candidates' running
filter after the load) and `internal/triage/custom_patterns.go` (the
API view's new fields and column list, the lifecycle guards on `PATCH`
and the accept and revoke verbs), adds `internal/triage/plugin_rules.go`
and one line to the `PluginHost` interface (`plugindetector.go:103`).
It does NOT edit `customs_kind.go`, `matcher.go`, `overrides.go`,
`retriage.go` or `custom_backfill.go`; the allow-list test and the
order-law test stand untouched.

## 3. The five guards, each with its oracle

| # | guard (the advice) | mechanism | oracle (the test, the mutant that must turn it red) |
|---|---|---|---|
| 0 | a proposed rule is inactive, `proposed_by = plugin:<id>` | the load predicate names the acting lifecycles; every `proposed` writer writes `active = 0` | `internal/triage`: `TestPluginRuleProposedMatchesNothing` (a failure matching a proposed rule attaches by the computed ladder and mints no suggestion; red if the load predicate drops the lifecycle arm); `internal/db`: the surface test reads `active = 0` and `proposed_by` on every `proposed` row it writes |
| 0b | accepting records the human as its author | the accept's compare-and-set writes `created_by = accepted_by = actor` | `TestPluginRuleAcceptRecordsTheAuthor` (red if the statement keeps the plugin as `created_by`) |
| 1 | priority capped below every human-authored rule | the ORDER BY's leading CASE key | `TestPluginRuleFenceHumanFirst` (a human rule at priority -100 and an auto-merged rule at 100 match one failure: the human one answers; red under the old ORDER BY) |
| 2 | never a `replace` over a defect a human linked | no target on the wire (refused by presence); the row is standalone by the writers | `internal/plugin`: `TestRulesRefuseTargetField` (an entry with `targetDefectId` refuses the answer, the audit row names the field); `internal/triage`: `TestPluginRuleAutoMergeIsStandalone` (the merged row has a NULL target, `supplement`, flag 0; red if the writer copies any input field); the db surface test |
| 3 | the confirm gate stays | the gated standalone cell: flag 0, the switch's new line | `TestPluginRuleAutoMergedSuggestsNeverAttaches` (a failure matching an auto-merged rule and a computed fingerprint: the computed match lands, ONE open suggestion names the pattern-born defect, no custom link, no match on the pattern-born defect; red if the standalone branch attaches again) |
| 4 | one switch disables or revokes every rule of that plugin at once | the opt-in row; OFF revokes in one transaction; not-running silences | `TestPluginRuleOptInOffRevokesEveryMergedRule` (three merged rows, OFF, all three `revoked` with `optin_off`, three `pattern.revoke` rows, none loads; a second plugin's rows untouched); `TestPluginRuleOptInOnMergesTheWaiting` (two waiting, ON, both merged, two `pattern.auto_merge` rows); `TestPluginRuleSilentWhenPluginNotRunning` (a stub host answering false: the row does not load) |
| 5 | an audit row per auto-merge | `pattern.auto_merge` IN the merge transaction | `TestPluginRuleAutoMergeWritesItsAuditRow` (N merges, N rows, actor `plugin:<id>`, `accepted_by` the opt-in's admin; red if the insert moves after commit: a failing booking leaves merges without rows, which the test proves by aborting after the merges) |

Plus `TestPluginRuleReproposalIsIdempotent` (the same event booked
twice writes one row set and one summary row), `TestPluginRuleSupersededOnAccept`
(accepting content B of key K revokes content A), `TestPluginRuleTombstoneStaysRevoked`
(a human-revoked content re-proposed stays revoked), and the
end-to-end `internal/server/it_plugin_rules_test.go`: the test plugin
proposes through the real host, the booking lands per project, the
section's verbs answer the codes above, and the RBAC battery's columns
hold for the PUT (owner granted, viewer, developer, maintainer and the
org admin refused).

## 4. The migration and the sqlc queries

### 4.1 Migration `00060_plugin_rules.sql` (NEW, portable, one file)

```sql
-- +goose Up
ALTER TABLE custom_patterns ADD COLUMN proposed_by  TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN rule_key     TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN content_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN lifecycle    TEXT NOT NULL DEFAULT 'authored'
    CHECK (lifecycle IN ('authored', 'proposed', 'accepted', 'auto_merged', 'revoked'));
ALTER TABLE custom_patterns ADD COLUMN accepted_by  TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN accepted_at  BIGINT;
ALTER TABLE custom_patterns ADD COLUMN revoked_by   TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN revoked_at   BIGINT;
ALTER TABLE custom_patterns ADD COLUMN revoked_kind TEXT NOT NULL DEFAULT ''
    CHECK (revoked_kind IN ('', 'optin_off', 'superseded', 'human'));
CREATE UNIQUE INDEX uq_custom_patterns_plugin_identity
    ON custom_patterns(project_id, proposed_by, rule_key, content_hash);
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
no data is rewritten. The column CHECKs are the two vocabularies
(single-column, certain on both engines). The cross-column laws are the
writers' (R-R3). The Down drops the new table and indexes and the
columns in `00056`'s form (its SQLite note verbatim: the base files'
`DownTo(0)` chain rebuilds the table whole). Oracles: the up/down cycle
on both dialects, `migrations_complete_test.go`, and the new
`TestPluginRulesSurface` (the db package).

### 4.2 `internal/db/queries/plugin_rules.sql` (NEW; ASCII-only comments; every statement carries `project_id`)

The `js_detectors.sql` shape: reads and inserts plus the lifecycle
transitions, each a compare-and-set (`:execrows`; 1 = moved, 0 = the
state had moved on), naming ONLY lifecycle columns beyond the from-state.

- opt-ins: `CreatePluginRuleOptin :exec`, `GetPluginRuleOptin :one`,
  `ListPluginRuleOptins :many`, `SetPluginRuleOptin :execrows`.
- proposals: `InsertPluginRuleProposal :exec` (`active` literal 0,
  `lifecycle` literal `proposed`), `GetPluginRuleByIdentity :one`,
  `ListPluginRuleSiblings :many` (same `proposed_by` and `rule_key`,
  another `content_hash`, `proposed` or `auto_merged`),
  `CountPluginRuleLiveRows :one` (the cap).
- transitions: `MergePluginRule :execrows` (`proposed` to
  `auto_merged`: `active 1`, `auto_merge 0`, `target_defect_id NULL`,
  `mode 'supplement'`, `accepted_by`, `accepted_at`),
  `RemergeRevokedPluginRule :execrows` (`revoked` with `revoked_kind =
  'optin_off'` to `auto_merged`, the same literals, the `revoked_*`
  cleared), `AcceptPluginRule :execrows` (`proposed` or `auto_merged`
  to `accepted`: `created_by`, `accepted_by`, `accepted_at`, `active
  1`), `RevokePluginRule :execrows` (any plugin-origin live-or-waiting
  lifecycle to `revoked`, `active 0`, `revoked_by`, `revoked_at`,
  `revoked_kind`), `RevokeMergedPluginRulesByPlugin :execrows` (the
  switch OFF: every `auto_merged` row of `(project_id, proposed_by)`),
  `SupersedePluginRuleSiblings :execrows` (`proposed` or `auto_merged`
  siblings of a key to `revoked` with `superseded`).

The hand-written SQL that stays hand-written: the pass's ORDER BY
(`custom_matcher.go`, the customs pass is hand SQL today), the
pattern-born mint and the release passes (existing), and the projects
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
  (the capability), `host.go` (`registerRules`, the hook,
  `IsPluginRunning`, the adapter's removal), `protodoc.go`, `audit.go`
  (`AuditRulesRejected`), `errors.go` if a typed refusal is needed,
  `testplugin/main.go`, the package's tests (`host_test.go`,
  `detector_adversary_test.go`, `compat_test.go`, a new
  `rules_test.go`), the generated
  `schemas/plugin-protocol.v1.json` and
  `docs-site/docs/reference/plugins.md` (`go generate`).
- Zone X, the docs the host's drift test and the author guide read:
  `docs-site/docs/how-to/write-a-plugin.md` (the method's section),
  `docs/explanation/plugins.md` (the lifecycle comment's twin).
- Zone D, the DB: `internal/db/migrations/00060_plugin_rules.sql`,
  `internal/db/queries/plugin_rules.sql`, the regenerated
  `internal/db/queries/plugin_rules.sql.go` and `models.go`, and the db
  package's tests.
- Zone T, the triage rules: `internal/triage/custom_matcher.go`,
  `custom_patterns.go`, the NEW `plugin_rules.go`,
  `plugindetector.go` (the interface line), and the tests (the NEW
  `plugin_rules_test.go`, `custom_patterns_test.go`).
- Zone S, the server: `internal/server/routes_plugin.go` (the rules
  channel, its drainer, `bookDetectorRules`, the projects walk),
  `routes_custom.go` (the four handlers), `openapi.go` (the table) and
  its golden, `it_plugin_rules_test.go` (NEW).
- Zone A, the auth route table: `internal/auth/routes.go` (four lines)
  and the RBAC battery's body table for the PUT
  (`internal/server/it_rbac_test.go`, one entry). `internal/auth/audit.go`
  is READ-ONLY.
- Zone W, the web: `web/src/components/defects/CustomPatternsSection.vue`,
  `customPatterns.ts`, `CustomPatternEditor.vue`, `CustomRuleControls.vue`
  (the activity labels), `web/src/api/types.ts`, the specs
  (`defectsCustomPatterns.spec.ts`, a NEW `pluginRuleOptIn.spec.ts`)
  and one journey.

Zones P and S both touch the plugin plane's event plumbing: P exposes
the hook type; S consumes it. Zones T and S share no file. Zones A and
S share no file (`it_rbac_test.go` is A's for this change).

## 6. What stays out, and why

- The customs kind file and the archived order-law and allow-list tests
  (R-R14): untouched.
- `matcher.go`, `overrides.go`, `retriage.go`, `custom_backfill.go`:
  untouched; the gated cell is reached through the existing
  `default` branch.
- A plugin PREVIEW of its rules (how many failures each would match):
  the exact preview is the human's at accept; a per-proposal preview at
  booking is the breadth question (Q-R4) in another coat.
- A manifest `rules:` key (R-R2), a priority on the wire (R-R9), a
  target on the wire (R-R3).
- The detection policy's enabling planes as the project set (R-R8).
- MCP verbs, a boot key, a first-party rules pack (R-R12).
- The `importFormats.list` removal's own compat-fixture rewrite is IN
  (zone P); a change of its own is the alternative (Q-R1).

## 7. Risks and trade-offs

- The first sight of a rules plugin writes up to P x 100 rows across
  P transactions on the drainer; a server with thousands of projects
  sees a longer first booking (the retry discipline absorbs a missed
  attempt; the booking is idempotent). Bounded by `pluginRulesCap` per
  plugin per project.
- The gated cell changes what a standalone with the flag OFF means in
  the pass (today impossible; from now on the fence's cell). The human
  API never writes it, and the standalone human create still forces the
  flag on (`custom_patterns.go:256`), which a pin re-asserts.
- A plugin rule's suggestion outranks the message-only tier's hint when
  the computed ladder misses (every tier-0 suggester's law). A human
  decides either way; the suggestion's candidate names the pattern-born
  defect, whose provenance (`proposed_by`) the section shows.
- `plugins:write` at the project plane is a new combination (an admin
  resource on a project lane). The RBAC battery and the monotonicity
  property are its oracles; if the property test needs the new lane's
  class, zone A extends it, and a failure there re-opens Q-R3.
- The API bump to 1.3.0 removes the last 1.0.x format adapter: a 1.0.x
  format plugin is refused at spawn from now on, named. Alpha law; the
  first-party plugins are unaffected (R-R2).
- The switch ON merges every waiting proposal at once (R-R6). The UI
  says how many before the flip; each merge is fenced and audited.

## 8. Questions: the ruled ones and the owner's

RULED here (the advice's letter or the house's law), none gating; the
owner's contrary word re-opens the named ruling:

- Q-R1: the 1.3.0 bump carries the `importFormats.list` removal in
  this change (R-R2). Alternative: a change of its own first.
- Q-R2: the cross-column laws are the writers', pinned by a db surface
  test; column CHECKs are added if SQLite's `ADD COLUMN` accepts them
  on both dialects (R-R3). Alternative: a trigger pair (00059's shape).
- Q-R3: the opt-in is the project ADMIN's (`plugins:write` at the
  project plane). Alternative: the maintainer's rung
  (`project-settings:write`), if "project admin" was meant loosely.
- Q-R4: no breadth guard at auto-merge (R-R11). Alternative: a broad
  proposal (the exact preview over 10%) waits for a human; costs the
  booking its bounded attempt unless sampled.
- Q-R5: no MCP verbs (R-R12).
- Q-R6: no first-party rules pack in this change (R-R12).
- Q-R7: the switch ON merges the waiting proposals (R-R6). Alternative:
  only proposals that arrive while it is on.
- Q-R8: "the confirm gate stays" is read as "an auto-merged rule never
  attaches; its matches are suggestions" (R-R4). If the owner meant that
  an auto-merged standalone may attach to its own pattern-born defect,
  the cell, its pin and the DoS reading change; the priority cap and
  the no-target law stand.

THE OWNER'S, BLOCKED: none. Every question above is a confirmation of
the advice's letter, not a gap in it; the advice's own "what would
change my mind" (plugins fully trusted) was answered by the ruling
("Do all this").
