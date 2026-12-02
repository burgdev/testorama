# Add plugin-supplied tier-0 rules: a plugin proposes, a human activates, a project admin may opt one plugin into auto-merge

## Why

THE OWNER'S RULING (2026-12-02, verbatim: "5. Do all this"), given on
R9b, which the ledger `openspec/advice/2026-11-29-open-questions.md` held
NOT RULED ("a trust-boundary call, so it stays BLOCKED for the owner,
with this advice as the recommendation"). The ruling takes R9b AS THE
OPUS ADVISOR RECOMMENDED. The advice, verbatim (the file's section
`## R9b Plugin-supplied tier-0 rules`, line 121 onward; its punctuation
kept, it is a quote):

> - **RECOMMENDATION (the ruling):** a plugin may PROPOSE tier-0 rules
>   but never activate them. Activation needs a human, unless a project
>   admin has opted that one plugin into auto-merge: "User can decide
>   for auto merge", read as a per-project, per-plugin switch, default
>   off.
> - **THE GUARDS:**
>   - A proposed rule is inactive, with provenance `proposed_by =
>     plugin:<id>`.
>   - Accepting it records the human as its author.
>   - An auto-merged rule is fenced in five ways:
>     1. Its priority is capped below every human-authored rule.
>     2. It can never be a `replace` over a defect a human linked.
>     3. The confirm gate stays.
>     4. One switch disables or revokes every rule of that plugin at
>        once.
>     5. An audit row is written per auto-merge.
> - **WHY:** tier-0 outranks the whole chain, so an out-of-process author
>   without a human is the risk the customs model did not cover.
>   Propose-then-accept fits the existing suggestion flow.
> - **NEXT STEP:** `add-plugin-supplied-rules` (a `detector.rules` wire
>   method, the proposal states, the opt-in switch). This is a FEATURE,
>   so it queues AFTER the refactor and bugfix phase, by the standing
>   order. Opus spec review, opus code review (a security-adjacent trust
>   boundary), UI review for the switch.
> - **WHAT WOULD CHANGE MY MIND:** if the owner wants plugins to be
>   fully trusted (like the server's own code). Then auto-merge is the
>   default, and only the priority cap stays.

THE RISK, in the tree (design 1): a tier-0 custom pattern is evaluated
BEFORE every other producer (`internal/triage/custom_matcher.go:212`,
the customs pass; `:341`, the one resolution engine) and its win
suppresses the computed ladder (`:247` to `:253`). A `replace` custom
over a target sets that target's no-resurrection gate and releases its
claims (`custom_patterns.go`, `setOverrideGateTx`). The author of such
a rule is today always a human with `defects:write`
(`internal/auth/routes.go:281` to `:293`). The detector platform let a
plugin produce FACTS (Keys the host hashes, `detector.detect`), never a
routing rule: the archived `add-detector-plugin-protocol` recorded R9b
as "ALTERNATIVE CONSIDERED, NOT TAKEN (deferred BLOCKED for the
owner)", naming the hole exactly ("an out-of-process producer enter the
tier-0 priority law ... with no human author, which the owner's customs
model ... does not cover"). This change closes it under the ruling
above.

## What changes

1. THE WIRE. A new capability `provider:triage.rules` and a new
   host-to-plugin request `detector.rules` (plugin API 1.3.0), asked
   once per process spawn after `initialized`, answered with the
   plugin's proposed rules: a stable `key`, a single-line `name`, an
   optional `description` and a regex pair `messageRe`/`traceRe`, and
   nothing else. The host validates the answer under the detector
   family's law (bounded, clean text, compiled regexes; structural
   garbage refuses the answer, content garbage drops the entry) and
   REFUSES BY PRESENCE every field that would carry a target, a mode,
   the routing flag or a priority. The bump to 1.3.0 carries the
   deprecation law's due removal of `importFormats.list` (the one-cycle
   adapter for 1.0.x plugins, `host.go:779` to `:787`), in the same
   zone.
2. THE STATES. A plugin's rule lands per project as a row of the
   EXISTING `custom_patterns` table with a new `lifecycle`:
   `proposed` (inactive by the load predicate and by every `proposed`
   writer's `active = 0`;
   `proposed_by = plugin:<id>`), `accepted` (a human accepted it; the
   human is its author), `auto_merged` (the opt-in activated it; the
   plugin stays its author; fenced), `revoked` (ended: by the switch,
   by a human, or superseded by a newer content of the same key). Rows
   that exist today read `authored`. A new migration adds the columns
   and the per-project, per-plugin opt-in table; a new sqlc file holds
   the lifecycle's compare-and-set queries.
3. THE FIVE GUARDS (design 3, each with its oracle): the priority
   fence is the candidates load's leading sort key (human-authored
   rows first, plugin-authored after, whatever their priorities); a
   proposal can never name a target (the wire refuses the field, the
   writers spell the NULL, and a cross-column CHECK refuses an
   `auto_merged` row that carries one); an auto-merged rule is stored
   standalone with the routing flag OFF so its matches arrive as
   suggestions on its own pattern-born defect and never as an attach,
   and the computed ladder proceeds untouched; one switch (the opt-in,
   default off, the project admin's alone) revokes every auto-merged
   rule of that plugin in one transaction when turned off and merges
   the waiting proposals when turned on; one audit row per auto-merge,
   written in the same transaction as the merge.
4. THE SURFACE. The custom-patterns list carries the lifecycle fields;
   two verbs join it (`accept`, `revoke`, both `defects:write`); the
   opt-in is read under `defects:read` and written under `plugins:write`
   at the project plane, which the project admin's wildcard grants and
   no other project role carries. The web section lists proposals and
   auto-merged rules with their provenance, offers the verbs, and
   carries the switch with its consequence shown ("N proposals waiting
   will be merged").

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `api-platform`: ADDED, "The detector.rules wire method".
- `plugins`: ADDED, "A plugin proposes tier-0 rules and never activates
  them"; ADDED, "The auto-merge opt-in is the project admin's switch";
  ADDED, "An auto-merged rule is fenced five ways"; ADDED, "Every
  plugin rule transition is audited".
- `web-ui-defects`: MODIFIED, "Fingerprint matching on ingest" (the
  order within tier-0 and the gated standalone cell); ADDED, "The
  custom-patterns surface carries plugin proposals and the opt-in".

## Impact

- `internal/plugin/` (the host zone): `protocol.go`, `resources.go`,
  `host.go` (the registration call, the hook, the deprecation's
  removal), `protodoc.go`, `audit.go`, `testplugin/main.go`, the host
  tests, and the two generated protocol artifacts plus the author guide.
- `internal/db/migrations/00060_plugin_rules.sql` (NEW, portable),
  `internal/db/queries/plugin_rules.sql` (NEW) and the regenerated
  sqlc code; the db package's migration tests.
- `internal/triage/` (the rules zone): `custom_matcher.go` (the sort
  key, the gated cell, the running filter), `custom_patterns.go` (the
  view's fields, the verbs' lifecycle guards), a new `plugin_rules.go`
  (the propose, merge, accept, revoke and opt-in paths), one line of
  `plugindetector.go` (the host interface), `defect_merge.go` (the
  hand-written path's adoption of a plugin row, design R-R10 and
  R-R14; `overrides.go` is untouched, its verbs cannot reach a plugin
  row), and the tests.
- `internal/server/routes_plugin.go` (the rules event, its drainer, the
  per-project booking), `routes_custom.go` (the four handlers),
  `openapi.go` (the route table and its golden), one end-to-end file.
- `internal/auth/routes.go` (four route lines). `internal/auth/audit.go`
  is READ-ONLY: the actions are strings and the writer is untouched.
- `web/src/components/defects/` (the section, its editor and helper),
  `web/src/api/types.ts`, the specs and one journey.
- The first-party and example plugins propose no rule in this change.
  No boot key, no MCP verb, no dated API version cut (design 2, R-R12
  and R-R13).
