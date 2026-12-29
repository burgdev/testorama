import Shot from '@site/src/components/Shot'

# Defects

What this is for: turning a stream of failures into a short list of
known problems, each with a state, an owner trail, and tracker links.
Two surfaces drive it: the **triage queue** (unreviewed failure
groups waiting for a decision) and the **defect registry** (everything
known). A defect moves `new` → `known` → `fixed` → `verified` (or
`invalid`), and linked defects shape the run verdict: a run whose
failures all link to open defects is `unstable`, not `failed`.

<Shot name="defects-registry" alt="The defect registry: triage suggestions and known defects">
  The defect registry: triage suggestions and known defects.
</Shot>

## The state marks

Every state mark is a circle you can read at a glance: the **ring** says
where the item is in its life (dashed = a candidate suggestion, outline =
active, filled = closed), the **mark inside** says which state (plus =
newly found, dot = acknowledged, check = fixed, minus = withdrawn), and
the **color** is the lane (violet for suggestions, red for the open lane,
amber while verifying, green closed as fixed, grey closed as not a
defect). The shape carries the meaning on its own; color never travels
without it.

| State | Word | The mark |
| --- | --- | --- |
| `queue` | Suggested | dashed ring (a candidate, not yet a defect) |
| `dismissed` | Dismissed | broken ring (the quiet candidate) |
| `new` | New | outline ring with a plus |
| `known` | Open | outline ring with a dot |
| `fixed` | Fixed, verifying | outline ring with a check |
| `verified` | Closed: fixed | filled disc with a check |
| `invalid` | Closed: not a defect | filled disc with a minus |
| muted | Muted | a bell-off modifier over the row |

The same circles follow you everywhere: registry rows, the detail
header's state pill, the report's defect badges, the lifecycle track
under a defect, and the two Defects badges on the navigation (an open
defect count in red, a suggestions count in violet, each with its small
circle mark beside the number).

## The triage queue

Failures arrive as **suggestions**: groups the signature engine could
not fully match, and message-only matches (same message, different
trace) that never attach on their own. Confirm a suggestion to create
(or extend) a defect in state `known` with the case linked; a dismiss
asks what you mean (below). The queue lives in the web UI and the CLI:

```console
$ testo triage                    # the open queue
$ testo triage confirm s91 -n "INFRA-41 infra flake"
$ testo triage dismiss s91
```

Confirming is safe to repeat: the same failure never creates a second
defect, and every decision lands in the triage log. Confirming also
attaches **all** of the suggestion's failures, not just the first one:
a re-triage pass picks up the historical members in the background.

A suggestion's row carries a small chip only where confirming does
something other than creating a defect: **merge candidate** (it matches
a defect that exists), **verify** or **scope**. A row without one
creates a defect.

### Selecting several rows

Tick rows, or **All shown**, to act on many at once. Mutes and dismissed
suggestions cannot be selected: no bulk verb acts on them. When the
selection holds both suggestions and defects, the bar works by kind:
**Confirm** and **Dismiss** act on the suggestions, and **Keep only
defects** drops them from the selection so the defect verbs appear.

### Dismissing: this run or in future

A dismiss is a decision with a scope, so the web UI asks which one
you mean:

- **Dismiss for this run** hides the row from that run's pending list
  only. The suggestion stays open: the next failing run surfaces it
  again. Use it when the failure is known and only this run's noise
  matters.
- **Ignore in future** makes the row sticky. It leaves the open queue
  but stays live: later failures of the same shape bump the dismissed
  row quietly (a `dismissed` filter in the registry shows them, with
  the quiet failure count and the last-seen time) instead of opening a
  new suggestion. Optionally set a date and the row resurfaces on its
  own after it; with no date it stays quiet until someone reopens it
  from the same filter.

The CLI's `testo triage dismiss` and a plain API `POST …/dismiss`
are the second choice without a date (the back-compat default).

### Imported Allure categories

A results upload that carries a `categories.json` (or its
`categories.js` module spelling) seeds **category suggestions**: the
category name as the title and its `messageRegex`/`traceRegex` as a
pre-filled draft pattern — confirming creates the defect with that
pattern applied, and the run's other matching failures attach through
it. Importing is on by default; turn it off per project with the
`import.categories` setting (`false`, project over global).

The reader adapts Allure's semantics to the pattern engine honestly:
Allure 2 matches categories with **full-match** Java regexes, so the
seeded draft carries the anchor; catch-alls (a bare `.*` or a
status-only default category) never seed, `matchedStatuses` without
`failed`/`broken` ("Ignored tests") never seeds, and regexes Java
accepts but RE2 rejects (look-aheads) warn in the log and skip. The
`.js` variant is parsed **statically — never executed**: files with
computed exports, function matchers or side-effect code at the top
level warn and seed nothing, and the upload itself always stands.

## Mutes

`testo triage mute <case> --reason …` (or the UI) mutes a case's
failures out of new-failure counts, optionally with an expiry
(`-u 7d`). Defect-driven mutes lift automatically when the defect
resolves.

## Resolution: how a defect closes

How a `fixed` defect becomes `verified` is a **resolution policy**,
layered global → project → the defect itself (an answer lower in the
stack wins; every answer states where it came from). Set it in
Settings, Defect verification:

| Mode | Effect |
| --- | --- |
| `occurrence` (default) | N consecutive green runs verify. Linked defects need N runs whose latest attempt of every linked case is green. |
| `manual` | Never auto-verify; a human flips it. |
| `quietWindow` (legacy) | D days with no matching failure verify. |

A recurrence at any point re-attaches the failure, reopens the defect,
and resets the count. And a defect reopened by a person (a user, an
API key, a tracker acting for one) is never auto-verified afterwards:
automation does not fight the person doing triage.

## Links: typed external links

A defect carries **Links** — typed references to anything with a URL:
the bug tracker issue, the requirement it violates, the spec, the
dashboard. Each link takes a **type** from the org-wide registry
(seeded with *Issue*, *Requirement* and *Other*; every type has an
icon), and the tab groups rows by type in registry order.

- **Paste any URL.** `github.com`/`gitlab.com` issue URLs parse into a
  tracker + issue ref chip; anything else http(s) links as-is. An
  unknown type falls back to *Other* — a paste never fails on typing.
- **The open/closed lifecycle.** Issue-type links (any type the
  registry marks *open/closed*) carry a close button: a closed link
  stays visible, dimmed, and never touches the defect's own state —
  "already closed upstream, but not fixed for us" is exactly the state
  it captures. Close and reopen are manual-link actions; links a
  tracker filed stay read-only (the tracker owns their state).
- **Counts count open issues.** The tab badge and the counts report
  *open issue-type* links only — closed issues and requirement
  references never inflate them.
- **Merges carry links.** Merging two defects moves the source's links
  to the survivor; a URL both carried keeps the survivor's row.

Link **types** are managed once for the whole org: Settings, Global
scope, Link types edits the label, icon (a curated palette — no uploads),
the open/closed lifecycle flag, and the order via drag. The seeded
*Issue* type is built in — relabel it, but never remove it: the
tracker plane renders its links through it, and a type links still
use refuses deletion.

## Issue tracker sync

Defects link to GitHub Issues and Jira; issue state flows back (issue
closed → defect fixed, per the tracker's state map). See
[Issue trackers](issue-trackers.md).

The first-party **defect-automation plugin** adds event-driven rules
on top (resolve when a linked tracker issue closes, per-project
overrides). Give it a dedicated API key so its audit rows read as the
plugin; its N-consecutive-greens rule is superseded by the core
resolution policy above.

<Shot name="defect-detail" alt="A defect: the visible signature, occurrences, and tracker links">
  A defect: the visible signature, its occurrences, and tracker links.
</Shot>

## Where defects surface

Run verdicts (a run whose failures all link to open defects is
`unstable`, not `failed`), the run report's Defects tab, the case page
(linked defects), dashboards (quality-stack widgets), and the API
(`defects` endpoints in the [API reference](/api/testorama-api)).

## Advanced

### The signature, in plain sight

Every failed or broken result gets a **failure signature**: its
status, the first lines of its message, and the first distinct frames
of its stack trace (vendor and stdlib frames dropped). Identical
signatures hash to one fingerprint, and that hash attaches new
failures to an existing defect automatically. Volatile values
(numbers, UUIDs, timestamps, durations) normalize to tokens before
signing, so the same failure shape matches across runs.

The signature is visible, not magic: every defect and suggestion
shows its stored signature plus the generated match rules it
round-trips to. Match confidence has two tiers: **full** (message and
trace both match: the occurrence attaches automatically) and
**message-only** (same message, different trace: a suggestion, one
click to merge). Over-splitting beats over-merging, always.

### Custom patterns (tier 0)

They are managed on the Defects page. Once a project has a pattern, a
proposal or a plugin switch, the **Custom patterns** section stands above
the list; until then, open it from the list's menu (the three dots).

The editable pattern surface is **custom patterns**: project-level
routing rules (`/api/v1/projects/{id}/custom-patterns`) evaluated
**before** the fingerprint ladder — a matching custom wins over any
computed signature. One pattern is one regex pair (message, trace;
either side may be empty = wildcard, never both), routed to a
defect:

- **With a reference + auto-merge on** — matches attach directly to
  the target defect. The target's own computed shape is *abandoned*
  while a replace-mode pattern routes it (no resurrection).
- **With a reference + auto-merge off** — matches arrive as
  **suggestions** on the target (the confirm gate): nothing attaches
  until a human confirms.
- **Standalone (no reference)** — the pattern creates its **own
  defect** in the same transaction (a *pattern-born* defect whose
  signature is the regex itself); matches attach to it directly.
  Auto-merge needs a reference — a standalone create with it is a
  400.

Two modes apply **with a reference**: `replace` (the default — the
computed match is suppressed, today's override semantics) and
`supplement` (both: the computed match stays on the computed defect
and a *custom-kind* link lands on the target — evidence, not an
occurrence). When several patterns match one failure, the winner is
`priority` (higher first), then `created_at` (earlier first).

Saving is guarded: a **preview** (`POST …/custom-patterns/preview`)
walks the project's failures read-only, and a pattern matching more
than 10% of them asks for an explicit breadth confirm before it
saves. An identical active pair refuses 409 (dedup) — on every
engine, a lost race included: the 409 names the pattern that holds
the pair. A **narrowing**
edit still detaches the target's non-matching occurrences
synchronously and re-resolves them through the ladder; a **clear**
releases everything the pattern routed (occurrences and fingerprint
claims find their natural home). Saves never rescan the project —
**no backfill by default**; a pattern attaches only *new* incoming
results. The optional job
(`POST …/custom-patterns/{pid}/backfill`, with status and cancel)
replays the history in chunks, resumable, below consumer priority.

Every pattern save — a custom pattern's create, edit or delete, a
plugin rule's accept or revoke, a defect merge, and the deprecated
per-defect verbs alike — is **bounded**: when its transaction waits
more than 60 s for the database (another writer holding it, on SQLite
the single writer), it rolls back and the verb answers
`503 pattern-save-timeout`: nothing changed; retry the save, and if it
times out again another writer is holding the database. A merge whose
broadened pair is another defect's active custom skips the broaden with
reason `pattern-conflict` and still merges.

Each pattern carries `matchCount` / `lastMatchedAt` (the preview
surfaces the historical count too). The old per-defect endpoints
(`PUT`/`DELETE …/defects/{id}/pattern`) still work — they translate
to a custom-pattern upsert with the defect as the reference — but
are deprecated in favor of the project-level surface.

The same model answers **multiple defects on one test**: `POST
…/results/{id}/defects` attaches a **second defect by hand** (the
triage role; audited). Automatic matching keeps choosing one
*match* link per result (enforced by a partial unique index); manual
links are evidence — they survive re-triage, never count as
occurrences, and never rewrite the frozen first-match stamp. The
result detail and the case view list them beside the primary.

The signature card also shows the **root cause** (the raise chain the
trace bottoms out on), lists other open defects sharing it, and
offers a one-click **fast merge** of those twins.

Fingerprint shape is tunable per deployment (`triage.yaml`: message
and trace line counts, case scoping, the signature anchor).

### Typed fingerprints: every formula, stored per failure

Every failed or broken result stores one hash **per fingerprint
type** at ingest (`result_fingerprints`): the four builtin windows —
`top` (the failing line, the historical default), `bottom` (the raise
chain), `case_top` and `case_bottom` (the case-scoped variants) —
plus any plugin types the project gates on. The result's raw
signature stays the source of truth; the typed rows are its
point-lookup form, reclaimed with their result by the normal
retention GC.

The project's matching policy (`fingerprint_policy` in the project
settings; the global `triage.fingerprint` row beneath it) selects the
type matching runs under:

- `match_type` — `auto` (broken failures match by raise chain,
failed by failing line), a concrete builtin (`top`, `bottom`,
`case_top`, `case_bottom`), or a plugin type (`plugin:<id>`);
- `plugin_types` — the compute gate: which plugin types' hashes store
per failing result (empty by default; installing a plugin never
forces row growth).

In the web, a project's policy is edited under Settings, Detection
policy, at the project scope. The server-wide policy is the
`triage.fingerprint` row of Runtime settings, under Settings, Global
scope, Server.

**A flip changes matching only, never storage.** Because every
type is always stored AND every member a defect gains (confirm,
confirm-into, attach, merge) claims its shape in **every** stored
type, flipping the matching type keeps routing the same failures to
the same defects — no backfill, no re-run. `testorama admin
fingerprint-recompute` still exists for rows born before typed
fingerprints: it seeds the missing typed facts and the every-type
claims (idempotent; a typed-world database answers zero/zero).

A suggestion a human dismissed under one type stays dismissed under
it; the same shape under another type is a new question. The defect
detail's **related** surface uses the other anchor's stored hashes to
list defects sharing the raise chain — two top identities, one root
cause, one human merge call.

### The detection policy: plugin types and their states

The chain that uses these types is the project's **detection policy**,
the Detection policy card (Settings, Detection policy). It has four rows. A
field on Inherit takes its value from the plane above it (the space, the
org, the global settings, then the deployment defaults in `triage.yaml`):

| Row | What it holds |
| --- | --- |
| **Active types** | the types whose keys are computed and stored for every failing result. A list set here replaces the inherited one; it never adds to it |
| **Matching type** | the type matching runs under |
| **Fallback** | the built-in window that matches while the matching type cannot |
| **Suggestions** | what proposes a merge when nothing attaches, tried in list order |

**Custom patterns run first.** A read-only note above the chain says so
in these words: "Custom patterns run before this policy and outrank it.
They are managed under Defects, not here." Under it sits the count of
[custom patterns](#custom-patterns-tier-0) active on the project and,
when any is active, the highest priority among them. A custom pattern
is never a policy type: it is created and edited on the Defects page,
and a replace or standalone pattern that claims a failure wins over
any matching type, plugin or built-in.

#### Plugin types in the chain

A plugin detector's type is spelled `plugin:<slug>`. Every type a
loaded plugin declares appears in the rows its role allows (a `primary`
type as the Matching type and in Active types, a `suggest` type in
Suggestions and Active types; never as the Fallback), whatever state the
plugin is in. Each row wears a **state chip** (a bordered badge with the
word inside, so color is never the only signal) and a note that says
what the state means in that row. The plugin's own warning shows as
text wherever the type is enabled, behind the lead-in "Plugin
warning:". Writing a detector plugin is
[the author's page](../developers/write-a-plugin.md#defect-detector-providers).

| Chip | When it shows | The note, as the Matching type |
| --- | --- | --- |
| **Running** | the plugin serves the type | nothing: a running type has no note in any row |
| **Starting** | the plugin is starting | "Plugin acme.one is starting. Failures wait for it for a while; if it is still not up, they match under the built-in fallback." |
| **Down** | the plugin crashed and the host is restarting it, or the host is stopping it | "Plugin acme.one is down. Failures wait for it for a while; if it stays down, they match under the built-in fallback." |
| **Unavailable** | the plugin runs but has not answered which detectors it serves | "Plugin acme.one is running, but its detectors are not available yet. Failures wait for them for a while; if they stay unavailable, they match under the built-in fallback." |
| **Disabled** | switched off by an operator, or by the host: its breaker after three crashes or refused describes in a row, or three hung calls in a row, or a permanent error such as a changed entrypoint digest | "Plugin acme.one is disabled. Matching uses the built-in fallback until it is enabled again." |
| **Conflict** | the type's row reads Conflict, which a collision of the derived settings key causes (the owner's own detector lost its key). A type-name conflict alone leaves the owner's row in the owner's own state and shows as the note: "Plugin acme.two declares this type too. Plugin acme.one owns it: its id sorts first." If both happen at once, the chip and that note show together. | "Plugin acme.one conflicts with plugin acme.two. Matching does not use this detector until an operator resolves the conflict." |
| **Unregistered** | no loaded plugin declares the type | "No plugin registers this type on this server yet. Matching uses the built-in fallback until one does." |

The note follows the field it sits in. In the Suggestions list the same
states say "Suggestions skip it until it is back." (or "until it is
up", "until they are available again", "until it is enabled again",
"until an operator resolves the conflict", "until one does"); ticked
in Active types without being the Matching type or a suggestion, the
type says "It adds nothing until it is back." (and likewise). "For a
while" is the park window: an hour by default, during which the
failures wait and are re-asked; past it they match under the Fallback.

#### What an operator sees

The chip tells a reader what to do: Starting is wait and nothing more;
Down and Unavailable are wait, and tell an operator if they persist;
Disabled does not heal by itself (its results are already on the
Fallback), so tell an operator or change the policy; Conflict is a setup
an operator must fix. The operator's own view is
the plugin status list (`GET /api/v1/plugins`: state, restarts, last
error) and the audit log, under [Plugins
(operating)](../self-hosting/plugins.md):

- **Down** after a crash: the host restarts the plugin with backoff
  (250 ms, doubling to 2 s) and writes `plugin.crashed`, then
  `plugin.restarted` when it is up again. A plugin that ran stably for
  30 seconds before crashing starts the streak anew. Three crashes or
  refused describes in a row, or three hung calls in a row, open the
  host's breaker (`plugin.circuit_open`): the plugin reads **Disabled**
  for every org, and only an operator's enable brings it back.
- **Unavailable** that persists: the plugin runs but its
  `detector.describe` was refused, or it speaks a plugin API below
  1.2.0. A refused describe writes `plugin.detector_describe_rejected`
  with the field that was refused; the arc is three restarts, then
  Disabled.
- **Disabled** by a person: the admin API's disable, or `enabled:
  false` in `plugins.yaml`. Either way back on starts the plugin's
  per-org records clean (the outcome of its last calls per org, its
  failure counts and its open circuits), so its next failure
  classifies from its live state: the admin API's enable resets them
  before it answers, and a `plugins.yaml` edit that re-enables the
  plugin rebuilds the host on reload, which resets them for every
  plugin.
- **Two plugins, one type**: the plugin whose id sorts first owns the
  type; the other's declaration is listed in Conflict and is never
  served. The type's row is the owner's, in its own state, and its note
  names the other plugin: "Plugin acme.two declares this type too.
  Plugin acme.one owns it: its id sorts first." Remove or rename one
  of the two and reload; the hand-over writes
  `detector.plugin.owner_changed`.
- **Unregistered**: the policy names a type no loaded plugin declares
  (a removed plugin, or a misspelled id). The row stays removable and
  the form still saves; matching uses the built-in fallback at once.

The per-org breakers of the detector engine sit under that host
breaker: a plugin that fails for one org's results does not trip
another org's circuit, and that org's results classify under their own
record.

#### Inherited values

A field on Inherit shows the same: the line under it that says where
the value comes from carries the chips of the plugin types the
inherited value names, with the state's note in that field's context
and the plugin's warning, all read-only (no tick, reorder or remove
control). They resolve from the same list of plugin types as the rows
you can edit. While that list is loading the type reads "Checking
whether a plugin registers this type…"; it reads Unregistered only once
the list is in without it.

A typed entry ("Add a plugin type", an id under `plugin:`) stays for a
name no loaded plugin owns. And the note that JS detectors are off
speaks only of JS types: "JS detectors are off on this server
(triage.js_detectors). Ticked JS detector types are saved, but they do
not run until an operator turns them on." A ticked plugin type is not
affected; plugin types run whenever the plugin host runs them.

### Resolution policy details

The occurrence counter is **consecutive, never cumulative**: any
recurrence re-attaches and reopens the defect, resetting the clock. A
flaky pass counts for nothing. `withinDays` bounds the wait: past the
bound the defect stays fixed-unverified and surfaces in the queue for
a human decision. It never silently flips.

### Filtering the registry

The defect registry carries both a **search** and a structured
**filter** (the same filter bar every list surface speaks):

- **status**: `new | known | fixed | verified | invalid`
- **category**: `product | test | env | known`
- **test case**: the case id or stable key (linked or occurring)
- **test run**: only defects with occurrences in that run

The filter lives in the URL (`?filter=testrun==trn_…`), composes with
the search and the status chips, and narrows the defect feeds
server-side. While a filter is active the list shows defects only: a
suggestion or a mute is not a defect and cannot match the grammar
(the chip badges keep their whole-set counts).

The same `?filter=` grammar answers over HTTP
(`GET /api/v1/projects/{p}/defects?filter=…`).

A filter the server cannot read shows no list ("No list for this
filter") under the line that says what is wrong; edit or clear the filter
and the list returns. The counts stay those of the whole project.

A defect with no failure kept shows one **Failures** section saying so.

### The run's pending suggestions

A failing run with **zero defects is normal**: defects are confirmed
entities, and until a failure's suggestion is confirmed there is no
defect to show. The run report's Defects tab therefore lists the
run's **pending suggestions** beside the confirmed defects: the open
fingerprint suggestions whose failures occurred in this run, each
with its per-run count (`3 in this run · 7 total`) and a link to its
own surface in the registry. A single-occurrence suggestion with no
merge candidate confirms right from the tab (the defect is created,
its failures attach, both lists update live); anything more complex
routes to the registry, where the consequence strip states what
confirming does before it fires.

The queue endpoint carries the same scoping over HTTP:
`GET /api/v1/projects/{p}/triage/queue?testrun=trn_…` answers only
the suggestions claiming failures in that run (each row with a
`runOccurrences` count). Rows dismissed **for this run** stay out of
exactly that feed.

### Claimed shapes: merges that stick

Confirming a suggestion **into** an existing defect (the Signature
tab's *Merge into this defect*, or a message-tier one-click merge)
also **claims the shape**: the defect's Signature tab lists the
claimed fingerprints beside its own, and future failures of a claimed
shape route to that defect instead of re-suggesting. Merges move the
claims to the surviving defect. Removing a claim (the list's *Remove*
verb) is the split: the shape's occurrences go back through triage
and its future failures ask again. Suggestion ids read `SUG-` plus
their last characters (the full id rides the tooltip), the same
collision-safe form defect ids use.
