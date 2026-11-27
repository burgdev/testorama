# Design — add-policy-picker (the opus review's twelve items, folded)

The implementable fold of the review: every item answered with a
ruling, a contract, a zone and an oracle. Every `file:line` below was
read at HEAD 72bcbaeb and re-verified unchanged at 5f6a6fe0 (the
commit that followed while this fold was written added only
`openspec/changes/fix-icon-consistency/`); where this file and the
proposal disagree, this file is the correction. The delta that gets archived is
`specs/web-ui-settings/spec.md` (the editor) plus
`specs/plugins/spec.md` (the two server reads this change adds): the
review's items 5 and 6 widen the change past web-only, and the delta
says so instead of leaving it in prose.

## 1. The owner's requirements table (verbatim, with sources)

| # | The words | Source | Where this change satisfies them |
|---|---|---|---|
| R1 | "1. Add it" | The owner, 2026-11-26, as recorded in this change's proposal at HEAD 72bcbaeb | The whole change: the editor exists; a detector's type can be ticked on THIS project and saved from the browser |
| R2 | "A detector does nothing until a policy names its type, and `fingerprint_policy` has no GUI. So a user can author and activate a detector in the browser and then needs the API to make it do anything." | The JS detector GUI's final UX review, carried verbatim by the proposal at HEAD | §4 (the form), §6 (the handoff): the loop closes without the API |
| R3 | "All 4 should be available, but per default only top and bottom should be active. If someone wants he can change that (as deploy config, or in the global/space/project config. But we dont need all fours if not needed usually. To add them is good, we might even add more. But maybe need feedback first what people need .." | THE OWNER'S ACTIVATION RULING (2026-11-21, verbatim), `openspec/changes/add-detector-platform/proposal.md:541-548`; restated at `internal/triage/fpolicy.go:301-304` and `internal/query/settings.go:458-470` | The Active types row lists all five windows (`top`, `bottom`, `case_top`, `case_bottom`, `assertion_strict`); the inherited default reads `top, bottom`; `case_*` and `assertion_strict` are opt-in ticks (§4.3) |
| R4 | "empty means the default, never "all"" | THE LAW of the active-set ruling — the implementers' wording derived from R3, not the owner's own sentence — `openspec/changes/archive/2026-11-22-add-detection-policy/proposal.md:21-22`; carried at `internal/triage/fpolicy.go:138-140` and `:655-659` | A Manual Active types row with nothing ticked SAYS what `[]` means (the default windows, no async types) and never reads as "no types" (§4.2, §4.4) |
| R5 | "an inner-plane list REPLACES the outer (never unions)" | The resolution chain's law (S2's contract), `openspec/changes/archive/2026-11-22-add-detection-policy/proposal.md:43` and `openspec/changes/add-detector-platform/proposal.md:195-200`; carried at `internal/triage/fpolicy.go:22-25` | Switching a list to Manual starts from the EFFECTIVE list (a visible copy of what is being replaced); the row's hint states "replaces, never adds" (§4.2) |
| R6 | "opt-in happens at the project or space plane, never implicitly by authoring" | `openspec/changes/add-detector-platform/proposal.md:197-198` | Activation never ticks anything: the handoff lands on the row, the user ticks and saves (§6) |
| R7 | "activate → the types appear in the primary/suggest pickers; selection is the detection_policy" | `openspec/changes/add-detector-platform/proposal.md:193-194` | Fulfilled here with the correction the runtime already ruled: a js type is PRIMARY-role (`internal/triage/jsdetector.go:174-184`), so it appears in the Matching type picker and never in Suggestions (§4.3) |

## 2. The decision records (the twelve items, ruled)

### D1 — There is no per-type ordering

No ordering field exists in the policy: `FingerprintPolicy`
(`internal/triage/fpolicy.go:84-151`) has exactly one ordered field,
`Suggest []string` (`:131`: "the ORDERED suggest list probed on a
primary miss"). The proposal's "per-type ordering" bullet is removed;
the only order the editor owns is the suggest list's probe order
(§4.3).

### D2 — The round-trip: what the form does with each stored field

The save is `PUT /api/v1/projects/{project}/settings` with
`{"values": {"fingerprint_policy": <layer>}}`
(`internal/server/routes_settings.go:125-162`); the layer is composed
by the form, never echoed from a server struct.

**The `detectors` map is carried unchanged.** A non-nil map REPLACES
the outer plane's whole map (`fpolicy.go:145-150`, `:674-688`), so a
form that drops it wipes the per-detector config inherited from above.
THE RULE: this change's form does not edit the map (no shipped detector
declares a `ConfigSchema`: `fingerprint`, `message` and
`assertion-strict` return nil — `internal/triage/detector.go:242`,
`:276`, `:319`; the js family's is nil BY DESIGN, `jsdetector.go:160-165`;
the plugin protocol that would give it content is the platform's
slice 4). The map rides the save through unchanged (the raw JSON value
of the stored layer, deep-copied) and is shown as one read-only line
("Per-detector settings: N entries, carried unchanged"). The editor
for it is a follow-up (§9).

**The legacy dialect is read-only until rewritten.** A stored layer
speaks ONE dialect; mixing is the 400 on BOTH planes
(`fpolicy.go:218-224`, `internal/query/settings.go:274-276`), and an
unknown key is a 400 too (`fpolicy.go:213-217`) — so the server does
NOT accept a "preserved legacy sub-object" beside detection fields.
RULE: a legacy project layer renders as a read-only "Older spelling"
panel (each legacy field in product words) with ONE explicit action,
"Rewrite to the current spelling", behind a `TorDialog` confirmation.
The rewrite maps `match_type → primary`; it spells `enabled` only when
the minimal rewrite must (§3.1, §3.3 item 1), and DROPS `case_scoped` / `signature_anchor`
from this project; the confirmation states, per dropped knob, what this
project sets today and what answers after (value + plane), and says new
results may match under a different type. The recipe is SERVER-computed
and offered only when it would save (§3.1 `rewrite`): the coherence law
lives in the resolver, and a client-side recipe could produce the very
400 the form exists to prevent. A legacy layer with only formula knobs
offers no rewrite (nothing maps); "Stop overriding" remains.

**The three-way list states get an explicit control per list.**
`absent` = inherit; `[]` = the opt-out for `suggest`, and for `enabled`
"empty means the default, never all" (`fpolicy.go:132-143`,
`:655-659`): the default windows with no async types. Each of the two
lists is an `InheritableSetting` row (D7): Inherit = the key is absent
on this plane; Manual = the list is set here, and the empty list SAYS
what it means.

**`primary`'s two non-type values are first-class.** `""` is inherit
and cannot be stored (`internal/query/settings.go:421-431` refuses an
empty `primary`), so switching the row to Manual starts EMPTY and Save
is blocked until a value is chosen; `auto` is a storable rule over
stored types (`fpolicy.go:111-117`), offered as the first option, and
is never treated as "a type from the enabled set".

**The same-layer bounds are prevented before the save.** The form
mirrors what the two planes enforce, and blocks with the entry named:
the primary's own windows must be in this layer's enabled list
(`fpolicy.go:282-292`), at most 16 entries (`fpolicy.go:279-281`,
`settings.go:476`), no duplicates (`fpolicy.go:275-277`,
`settings.go:501`), at most `limits.asyncMax` async entries (the
detector cap, `settings.go:482-493`, default 8), and the 4096-byte
value cap (`settings.go:50`).

**Nulls are never sent.** The query plane counts a key toward its
dialect and validates its value even when the value is `null`
(`settings.go:255-262` → `validateDetectionPolicyField`, `:419`): a
`"suggest": null` is the 400 "must be an array" (`settings.go:450`).
Go's canonical re-marshal of the struct emits exactly those nulls (the
three fields without omitempty: `fpolicy.go:131`, `:144`, `:150`),
which is lawful on the instance plane and refused on the project
plane. RULE: an unset field is OMITTED from the body; the form never
round-trips a server-canonical struct.

### D3 — The chain, per role

| Role | What the editor offers | The server law (cited) |
|---|---|---|
| Matching type (`primary`) | A select: `auto`, the five windows (`top`, `bottom`, `case_top`, `case_bottom`, `assertion_strict`), every nameable js candidate, every typed `plugin:<id>` on the list. NEVER `message`. | `ValidFingerprintType` (`internal/triage/fingerprint_types.go:66-86`): "FPTypeMessage is deliberately NOT selector vocabulary" |
| Fallback (`fallback`) | A select: ONLY `top`, `bottom`, `case_top`, `case_bottom`. Never `auto`, `assertion_strict`, an async name, `message`. | `validBuiltinFallback` (`fpolicy.go:328-343`): "auto is a rule over types, not a type … assertion_strict has HOLES" |
| Suggestions (`suggest`) | An ORDERED list, not a select: `message` plus `plugin:<id>` entries, moved up/down, removed; the first hit by list order wins. NEVER a builtin window, NEVER `js:*`. | `fpolicy.go:264-269` (entries must be message or async); `CheckJSPolicy` refuses a js name in suggest (`fpolicy.go:933-936`: "the suggest list is routing hints only") |
| Active types (`enabled`) | Checkboxes: the five windows, every nameable js candidate, typed `plugin:<id>` entries. NEVER `message` ("the suggest backbone is always on"). | `fpolicy.go:270-274` |

Each suggest row shows the type's declared confidence from the
vocabulary the server sends (§3.1): `message` declares `medium`
(`internal/triage/detector.go:271`); the js family declares
`primary` / `high` (`jsdetector.go:174-184`) and never reaches the
list.

### D4 — Custom patterns are not policy types; `plugin:<id>` is

Custom patterns are tier-0 routing rules matched before any
fingerprint type (`internal/triage/custom_matcher.go`); they are not
members of `enabled[]`, and a layer naming one is the 400 "enabled entry
must be an active type" (`fpolicy.go:270-274`). The checklist drops
them. The `plugin:<id>` family is a real enabled member
(`IsAsyncTypeName`, `internal/triage/detector.go:633-643`) and joins
the checklist as a TYPED entry ("Add a plugin type", shape
`plugin:<id>`, id `[a-z0-9][a-z0-9-]{0,63}` — the mirror of
`pluginTypeShapeRe`, `fingerprint_types.go:64`), because no HTTP
surface lists registered plugin types today and the production registry
holds only the three builtins and the js family
(`internal/triage/service.go:163-172`). A typed plugin type renders
with the honest note that no plugin registers it on this server yet
(matching falls back to the built-in rule until one does —
`fingerprint_types.go:66-86`).

### D5 — `GET /detectors` cannot feed the editor; a new candidates read

`List` filters `caps.Has(r.Tier)`
(`internal/triage/jsdetector_service.go:425-472`, the filter at
`:443`): it lists the tiers the CALLER may author, never the tiers the
PLANE may name, and resolves the space only when the caller holds the
space tier (`:437-440`). All detector routes hang off the vantage
project (`internal/server/routes_detectors.go:89-98`); no space or org
plane endpoint exists. RULE: a NEW server read,
`GET /api/v1/projects/{project}/detection-policy/candidates?plane=project`
(§3.2), behind `project-settings:read` (the scope `GET /settings`
rides, `internal/auth/routes.go:394`): every live row in the plane's
vantage, each with `nameable` + `reason` + its generation handles, plus
the kill switch as the read saw it. `plane` accepts `project` only in
this change; `space` and `org` answer the honest 400 `bad-plane` (D7).
RULING, recorded: this is the ONE detector read outside the authorship
filter — a project maintainer who is not a space admin sees the names
of the space's and the org's detectors, because the project plane may
NAME them; it is metadata only (id, display id, type, slug, name,
description, tier, owner, generation ids), never the code, never the
config schema text, and the save-time hook is already an existence
oracle for every writer (`fpolicy.go:962-964`).

### D6 — No effective-policy read existed; one is added

`GET /settings` answers the raw row; `GET /settings/effective`
resolves only the UI keys by whole-value replace
(`internal/query/settings.go:65`, `:818-906`) — a whole-value replace
would lie for a policy that merges FIELD BY FIELD with lists replacing
over five planes (`fpolicy.go:599-697`), and `fingerprint_policy` is
NOT added to `overlappingKeys`. Client-side resolution would duplicate
the triage resolver (the role-law skips, the detectors sanitize, the
boot mapping). RULE: a NEW server read on the
`handleResolutionPolicyGet` precedent
(`internal/server/routes_triage.go:700-721`; the provenance shape
`EffectiveResolution`, `internal/triage/policy.go:161-175`):
`GET /api/v1/projects/{project}/detection-policy` (§3.1), behind
`project-settings:read`.

**"An override clears it", per field:** for the two lists and the
`detectors` map, setting the field here means this plane OWNS the whole
value — it replaces the plane above's, never unions it; moving the row
back to Inherit removes this plane's spelling and the plane above's
whole value applies again. For the scalars, set here = this plane's
value; Inherit = the next plane's.
`DELETE /api/v1/projects/{project}/settings/fingerprint_policy`
(`routes_settings.go:164-175`) clears the plane: every field reverts at
once.

### D7 — The plane/scope mapping; InheritableSetting is reused

The settings shell has `global | space | project`
(`web/src/views/SettingsView.vue:58-64`); the policy resolves
project > space > org > instance > boot (`fpolicy.go:8-14`). The
shell's "global" IS the instance plane: at that scope `General` edits
the `settings` table through the generic, unvalidated instance
settings editor (`web/src/components/settings/GlobalSettingsSection.vue:35`,
`internal/server/routes_admin.go:222-298`; `SetGlobalFingerprintPolicy`
has no route). The instance plane rejects every `js:*`
(`fpolicy.go:825-836`). No web client exists for the org or space
settings endpoints (`/api/v1/admin/orgs/{org}/settings` stores plain
STRING values; `/api/v1/admin/spaces/{id}/settings`).

RULE: the editor ships at the PROJECT plane only (the owner's loop:
"add it to THIS project"). Global, space and org are BLOCKED for this
change with the shell's one empty state (`ScopeEmptyState`), wording
in §7; an instance-plane form must write through a validated route and
is its own change (§9).

**InheritableSetting is REUSED — one row per policy FIELD, never one
per key.** Each field of a partial layer is "a setting that can
inherit" on its own (`fpolicy.go:20-22`: "absent fields inherit the
next plane, so a project may pin the primary without restating the
suggest list"); the review's per-list control falls out of the same
row. The pinned mode has no fingerprint counterpart (the chain is
fixed; there is no `/source` write for this key): `pinnable` is NEVER
passed and stays `false` by default
(`web/src/components/settings/InheritableSetting.vue:46-48`). Two
additive edits to the primitive are in the zone map: the plane union
gains `'org'` (`web/src/components/settings/inheritable.ts:18`;
`PLANE_WORD`, `InheritableSetting.vue:53-58`), and the Inherit title's
`via` clause enumerates the layers actually present instead of the
hardcoded "the space, then global, then" (`InheritableSetting.vue:106-110`).
The instance plane is spelled `'global'` (the shell's own word); the
boot plane rides the `'default'` layer with a display name
("Deployment defaults (triage.yaml)") through `InheritLayer.name`.
Persistence follows the `ResolutionPolicyForm` precedent
(`web/src/components/settings/ResolutionPolicyForm.vue:48-53`,
`:130`, `:151`): Manual drafts, Inherit marks the field unset in the
draft, and the explicit Save writes; flipping a row never writes by
itself. REJECTED: a new `ui/` primitive (the extraction threshold is
three uses, `web/STYLEGUIDE.md` "The extraction threshold"; this is
one surface, so the styleguide's L9 entry is not triggered).

### D8 — The handoff route

The section key is a NEW topic entry,
`{ key: 'detection-policy', label: 'Detection policy' }`, inserted
after `detectors` in the `TOPICS` array (`SettingsView.vue:75-87`,
`detectors` at `:78`; there is no `settingsIndex.ts`). The deep link is
`?scope=project&project=<id>&section=detection-policy&focus=<type>`,
keyed on the TYPE (`js:p.<slug>`), because the policy stores types,
never `DET-` ids. The param is read-only page state (no URL rewrite on
arrival). A well-formed `focus` that names no row on this project
(deleted, another project's, another space's) shows the honest note
(§5, F2) and the editor works; a malformed `focus` is dropped from the
URL by a `router.replace` (the shell's junk-scope law,
`SettingsView.vue:162-203`) and no note is shown. REJECTED: a sub-anchor
inside the `detectors` topic — the policy names built-in windows and
plugin types too, topics are the IA unit that "stays identical at
every scope", and the detector GUI stays single-purpose.

### D9 — The zone citations, corrected

`settingsIndex.ts` does not exist (the archived map lists it, the tree
does not): the topic list is `TOPICS` in `SettingsView.vue:75-87`.
`zones.md` is the archived design-system's
(`openspec/changes/archive/2026-11-24-add-design-system/zones.md`) and
its `SETTINGS` bucket already owns `web/src/components/settings/**` and
`web/src/views/SettingsView.vue` (lines 419-437). This change carries
its OWN zone map (§8). FACT, verified: `just check-design-zones` at
HEAD exits 1 with 7 orphans, the whole `web/src/components/detectors/`
directory (the js-detector-runtime GUI was never placed in a bucket).
RULE: the editor's files live under `web/src/components/settings/`
(already zoned — no new orphan, no second bucket), and this change
places `web/src/components/detectors/**` in the `JS-DETECTORS` bucket (the
name the design-law test's `bucketOf` already assigns it —
`web/tests/designSystemLaw.spec.ts:223`, `known/JS-DETECTORS.json`;
never a second name for one zone) of the
archived map — the orphan rule's own prescribed fix ("a spec update to
the map"; precedent: `fix-followup-misc`'s placement of
`useScrollFold.ts`, zones.md:403). No styleguide L9 entry: no `ui/`
primitive is added (D7).

### D10 — The missing states

| State | What the editor does | The law |
|---|---|---|
| Kill switch off | js rows stay TICKABLE; the list carries one note: "JS detectors are off on this server (triage.js_detectors). Ticked types are saved, but nothing runs until an operator turns them on." | The hook is table-based and never consults the switch (`routes_settings.go:87-96`, `fpolicy.go:791-792`); disabling the rows would contradict it. At matching the entry classifies `kill_switch_off` and falls back at once (`internal/triage/park.go:39-42`, `:119-129`) |
| Draft-only detector (live row, no active generation) | Tickable; the row notes "Not activated yet. Saved, but it keys nothing until a version is activated." | `jsLiveRow` checks `deleted_at IS NULL` only (`fpolicy.go:985-997`); the resolver classifies `no_active` (`internal/triage/jsdetector.go:199-207`) |
| Suggest confidence | Each suggest row shows its declared confidence | `DeclaredConfidence` (`internal/triage/detector.go:584-593`); carried in the vocabulary (§3.1) |
| MCP | Ruled OUT for this change | The runtime's decision record 6 (`openspec/changes/archive/2026-11-26-add-js-detector-runtime/design.md:51-58`): authoring stays on the human-in-the-loop GUI/HTTP lanes, the MCP lane is agent-credential-shaped, and the authorship ACL's point is a deliberate human author — the policy edit IS that authorship act. Read-only listing may join with the plugin protocol's MCP exposure (S4b) |
| Docs | The guide's "Add the detector to a policy" section (`docs-site/docs/guides/js-detectors.md:371`) becomes the editor's help link; the heading is byte-unchanged so the anchor `add-the-detector-to-a-policy` survives (`web/src/components/detectors/detectorCopy.ts:183`; pinned by `web/tests/jsDetectorsCopy.spec.ts`) | Hard rule 5 |
| Space reparenting | A project storing `js:s.<slug>` that moved to another space: the entry is shown as a stored-but-forbidden row (§5, F1) the user must remove; if it is still sent, the hook's 400 surfaces inline naming the entry | `CheckJSPolicy` resolves `js:s.*` against the project's CURRENT space (`fpolicy.go:941-947`); at matching the entry is `gated_off` (`park.go:45`, `:131-146`) |

### D11 — The spec delta behind the proposal

`specs/web-ui-settings/spec.md` grows from 2 scenarios to four
requirements: the editor (the loop; the inherited read; the legacy
layer; the per-role vocabularies; the detectors-map round-trip; the
kill-switch state; the mechanism below), the topic and the handoff,
the plane mapping, and the honest states. `specs/plugins/spec.md`
gains the two reads.

**The "save never reaches the hook" mechanism:** (1) the form does not
send disabled rows — a row that is not nameable cannot be ticked, so
it never enters the draft and never enters the body; (2) an entry that
is ALREADY stored and is now forbidden (it is in the stored layer but
not among the candidates — deleted, another project's, another
space's after a move) renders as a stored-but-forbidden row: ticked,
disabled, marked, with a Remove action; Save is BLOCKED while it is in
the draft, the guard naming the entry. It is never silently dropped,
and the hook is never asked to re-refuse what the form already knows.
If a row dies between the read and the save, the hook's 400 is
surfaced inline, naming the entry (the belt behind the guard).

### D12 — The owner's words are a table

§1. Each inherited ruling is quoted verbatim with its source, and the
last column names where this change satisfies it. The attributions are
exact: R3 is the owner's; R4 and R5 are the LAW's wording derived from
the owner's ruling (the archived proposals' phrasing), not the owner's
own sentences.

## 3. The wire contracts

### 3.1 `GET /api/v1/projects/{project}/detection-policy`

Scope `project-settings:read`. Unknown project → 404
`project-not-found` (the sibling settings surfaces' shape). Hand-built
servers without a triage service → 503 (the unwired posture of the
detector reads).

```json
{ "data": {
  "plane": "project",
  "stored": { "dialect": "detection", "layer": { "enabled": ["top", "bottom", "js:p.checkout-shapes"] } },
  "fields": {
    "case_scoped":      { "effective": false, "source": "default", "inherited": false, "inheritedSource": "default" },
    "signature_anchor": { "effective": "top",  "source": "default", "inherited": "top",  "inheritedSource": "default" },
    "primary":          { "effective": "",     "source": "default", "inherited": "",     "inheritedSource": "default" },
    "fallback":         { "effective": "",     "source": "default", "inherited": "",     "inheritedSource": "default" },
    "suggest":          { "effective": ["message"], "source": "default", "inherited": ["message"], "inheritedSource": "default" },
    "enabled": {
      "effective": ["top", "bottom", "js:p.checkout-shapes"], "source": "project",
      "inherited": ["top", "bottom"], "inheritedSource": "default",
      "windows": { "effective": ["top", "bottom"], "source": "project" },
      "async":   { "effective": ["js:p.checkout-shapes"], "source": "project" }
    },
    "detectors": { "effective": {}, "source": "default", "inherited": {}, "inheritedSource": "default" }
  },
  "layers": [
    { "plane": "project", "dialect": "detection", "layer": { "enabled": ["top", "bottom", "js:p.checkout-shapes"] } }
  ],
  "ignored": [],
  "vocabulary": {
    "types": [
      { "name": "top", "role": "primary", "confidence": "high", "strictness": "window" },
      { "name": "assertion_strict", "role": "primary", "confidence": "high", "strictness": "assertion", "refines": ["top"],
        "warning": "Line numbers and literal values split groups: identical messages at different lines or with different values are different defects under assertion_strict." },
      { "name": "message", "role": "suggest", "confidence": "medium", "strictness": "message" }
    ],
    "fallbacks": ["top", "bottom", "case_top", "case_bottom"],
    "jsFamily": { "role": "primary", "confidence": "high" }
  },
  "limits": { "enabledMax": 16, "asyncMax": 8, "valueBytesMax": 4096 },
  "rewrite": null
} }
```

- `stored` is absent when the project stores no layer. `dialect` is
  `detection | legacy | invalid`; an invalid row adds `error` (the
  parse's own text) and its raw `layer`.
- `fields` covers the seven stored knobs. `primary` is ONE knob for
  both spellings (`primary` and the legacy `match_type`), `enabled`
  for `enabled` and the legacy `plugin_types`
  (`fpolicy.go:599-608`).
  `source` is the innermost plane that answered: `project | space |
  org | instance | boot | default`. `effective` for `primary` and
  `fallback` is `""` when the derivation answers (the legacy rule).
- `inherited` is what the field would answer with the project's own
  layer REMOVED — the resolver's answer, not a client walk (the
  role-law skips, the detectors sanitize and the boot mapping
  included). It is the Inherit preview of every row.
- `enabled.windows` / `enabled.async` are the halves the resolver
  splits (`fpolicy.go:655-671`); the legacy spelling moves only the
  async half (`TestLegacyPluginTypesReplacesAsyncOnly`,
  `internal/triage/dpolicy_test.go:994`), so one blended source would
  lie.
- `layers` is outermost-first, ONLY the planes whose stored layer the
  resolver applied; `ignored` lists each corrupt plane with the
  resolver's reason (a bad row "must not silently read as not set",
  `fpolicy.go:25-29`).
- `vocabulary` is the registry's own metadata (`DetectorType`,
  `internal/triage/detector.go:95-116`) — the assertion_strict warning
  is the pinned string read ONCE from the registry
  (`detector.go:140-145`: "the future policy picker's banner"), and
  the js family's declared role and confidence come from its adapter.
- `limits`: the 16-entry bound, the detector cap
  (`triage.detector_max_types`), the KV value cap.
- `rewrite`: `null` unless `stored.dialect` is `legacy` with at least
  one mappable field. Then either
  `{ "layer": {…}, "drops": [ … ], "pins": [ … ] }` — the layer PUTs
  as-is through `PUT /settings`; `drops` and `pins` are always arrays,
  empty when nothing applies — or
  `{ "blocked": "<the server's reason>", "drops": [], "pins": [] }`
  when the recipe would not save.
  - THE RECIPE IS THE MINIMAL REWRITE (ruled at the server code review,
    round 1; §3.3 item 1): it preserves today's behaviour AND the
    inheritance structure. `primary` is the legacy `match_type`.
    `enabled` is OMITTED unless the legacy layer spells a non-empty
    `plugin_types`, or a dropped `case_scoped` would change which
    windows store facts today. When it must be spelled it is ONE list
    that replaces both halves, so the resolved windows and the async
    names are pinned onto the project. A legacy
    `{ "match_type": "case_top" }` becomes `{ "primary": "case_top" }`
    and the project keeps inheriting its active types. `fallback`,
    `suggest` and `detectors` stay unset (they inherit as they did).
  - `drops` names each dropped formula knob:
    `{ "field": "case_scoped", "before": true, "after": false, "afterSource": "boot" }`.
  - `pins` names each pin the rewrite forces. One entry, because one
    list replaces both halves:
    `{ "field": "enabled", "before": [ …the inherited list… ], "after": [ …the list the layer writes… ], "beforeSource": "instance" }`.
    When it is present the confirmation says: "This project stops
    inheriting its active types."
  - Both lists are in the canonical order the save path's validator
    accepts.

### 3.2 `GET /api/v1/projects/{project}/detection-policy/candidates?plane=project`

Scope `project-settings:read`. Unknown project → 404; `plane` other
than `project` → 400 `bad-plane`.

```json
{ "data": [
    { "id": "det_01J…", "displayId": "DET-2S4RW67", "type": "js:p.checkout-shapes", "slug": "checkout-shapes",
      "name": "Checkout shapes", "description": "…", "tier": "project", "ownerId": "proj",
      "activeGenerationId": "dgn_01J…", "draftGenerationId": "",
      "nameable": true, "reason": "" }
  ],
  "plane": "project",
  "runtime": false }
```

Rows are the `List` wire shape minus `configSchema` and `generations`
(D5's metadata law), in the `List` order (outermost tier first, then
slug, `jsdetector_service.go:452-461`), with the same batched
generation handles. `nameable` is the plane grammar's answer
(`jsPlaneTiers`, `fpolicy.go:825-836`) AND vantage membership
(`jsRowInVantage`, `jsdetector_service.go:255-267`); `reason` carries
the grammar's sentence when false. At the project plane every listed
row is nameable — the flag is the generic row law for the planes that
follow. `displayId` is `DET-` + the last 7 (the display law, stamped by
the handler like every detector route). `runtime` is the kill switch as
this read saw it (`RuntimeEnabled()`, the listing's own
`capabilities.runtime`, `routes_detectors.go:506`).

### 3.3 Rulings recorded after the server code review (round 1, 2026-11-26)

The server half's fresh-context review confirmed tenancy, the `List`
refactor (behaviour-preserving: the same filter expression, `spaceOfProject`
still once, the sort and the handle stamping moved verbatim) and the
equivalence read (every value `fpCfgFor`'s own; all its reads go through
the passed querier; no escape to the pool). Its rulings are the contract:

1. **The rewrite is the minimal rewrite** (§3.1). It preserves today's
   behaviour AND the inheritance structure. `primary` is the legacy
   `match_type`. `enabled` is OMITTED unless the legacy layer spells a
   non-empty `plugin_types`, or a dropped `case_scoped` would change
   which windows store facts today. When `enabled` must be spelled it is
   ONE list that replaces both halves, so the resolved windows and async
   names are pinned onto the project. The response names each pin
   (`pins[]`) and the dialog says "This project stops inheriting its
   active types."
2. **`enabled.source`** is the innermost plane that answered either half;
   the halves state their own, and the form reads them when they differ.
3. **A role-law skip** is listed under `ignored` with `field` `primary`
   or `match_type`; the plane stays applied for its other fields.
4. **A valid layer that sets nothing** reads `dialect: detection`, is
   absent from `layers`, and `stored` is present. An invalid project row
   appears in `stored` (with `error`) and under `ignored`.
5. **The `plane` parameter**: an absent `plane` defaults to `project`;
   any other value is 400 `bad-plane`. The response always echoes
   `plane: project`.
6. **The unwired guard** (`tri == nil`, 503) stays as defence in depth;
   it is unreachable through the constructors.
7. **The transaction**: on Postgres the read runs in one REPEATABLE READ
   read-only transaction. On SQLite the driver issues a plain `begin` and
   ignores the isolation, so the two runs' consistency rests on a WAL
   read snapshot opened at the first read. The code says so, and a test
   mutates the project row between the two runs and asserts `effective`
   and `inherited` still agree.
8. **The existence probe** binds `org_id` (defence in depth behind the
   middleware's gate). Org A's token on org B's project path gets the
   same 404 bytes as an unknown project, on both routes.
9. **The seam** `fpProjectLayerRemoved` matches the key argument
   (`ProjectFingerprintKey`), never a substring.
10. **The raw per-plane layers are the policy key's own rows, and only
    those** (the master's ruling on the review's question). A
    `project-settings:read` holder sees what each plane set for
    `fingerprint_policy`, because that provenance is the feature (§4.2:
    the chain rows keep each plane's raw contribution). The read never
    touches another settings key, and the `detectors` map inside the
    policy is parameters only (no shipped detector declares any; code is
    never in a policy). A pin asserts that no other key is read.
11. **The value-size cap** (4096 bytes) is pinned behaviourally: a
    4096-byte `fingerprint_policy` saves through `PUT /settings`; 4097
    bytes is refused.
12. **Cost, not blocking**: the equivalence oracle may build one migrated
    database template per test binary and copy it per world, and may run
    its worlds in parallel, provided each world keeps its own
    environment. Worlds are never merged into one environment: the
    instance row is global.

## 4. The form

### 4.1 The draft

One working copy of the project's layer: for each of the four editable
fields, `inherit` or `{ value }`; plus the carried `detectors` value.
Manual starts from the EFFECTIVE value (`fields.<f>.effective`) so the
switch never changes behavior by itself — the visible copy of the list
being replaced (R5). Scalars whose effective value is `""` start empty.
`dirty` compares the draft with the stored layer.

The actions at the foot of the card: `Save` (the PUT; enabled when the
draft is dirty, the guard is clean and at least one field is set), `Stop
overriding` (the DELETE; shown when the draft sets nothing and a row is
stored), `Discard changes` (when dirty). Leaving the section with a
dirty draft discards it, as every sibling settings form does; the
"unsaved changes" note stays on screen (§9).

### 4.2 The card and the rows

The card's title is "Detection policy"; its intro reads "Which detectors
run on this project, what matching tries first, and what proposes a
merge when nothing attaches. Fields on Inherit take the value from the
plane above."; a quiet help link "How policies pick detectors" leads to
`DOCS_LINKS.jsDetectors` + `#add-the-detector-to-a-policy` in a new tab
(`web/src/docs-links.ts:41`; the docs-link law,
`web/tests/docsLinks.spec.ts`).

Four `InheritableSetting` rows, in this order (scope `project`,
`pinnable` never passed, `can-edit` = `canMaintainProject(profile,
project)`, `web/src/lib/collab.ts:44-63` — the web's mirror of
`project-settings:write`):

| `def.key` | Label | The editor slot (Manual) |
|---|---|---|
| `fingerprint_policy.enabled` | Active types | the checklist (§4.3) |
| `fingerprint_policy.primary` | Matching type | the select (§4.3) |
| `fingerprint_policy.fallback` | Fallback | the select (§4.3) |
| `fingerprint_policy.suggest` | Suggestions | the ordered list (§4.3) |

The `layers` prop is built per field from the read: one layer per entry
of `layers` that spells the field (either spelling), over a base
`default` layer named "Deployment defaults (triage.yaml)" when the
source is `boot`, else "the built-in default"; `display` is the value
in product words.

THE INHERIT PREVIEW IS THE SERVER'S WALK, NOT THE CLIENT'S (the r2
review's finding): `InheritableSetting` shows the nearest set layer
above the project from that layer's raw value — it never sees
`fields.<f>.inherited`. A client walk would misread the inherited
answer: the delta's own provenance scenario (the org's legacy
`plugin_types: ["plugin:x"]` is the nearest layer for Active types)
would preview `plugin:x` while the real inherited answer is
`top, bottom, case_top, plugin:x` (the windows from instance, the
async half from org); the same for a primary the role law skips. SO:
the layer that wins under Inherit takes its `display` from
`fields.<f>.inherited`, rendered in product words — for `enabled`,
naming both halves' sources when they differ ("Windows from the
deployment defaults · detectors from the org"); the per-plane chain
rows keep each plane's raw contribution (the provenance stays
honest per layer). D6 holds: the client never resolves.

Two things are stated, not edited. The carried `detectors` map is one
read-only line, "Per-detector settings: N entries, carried unchanged",
when the stored layer has one (D2). The two formula knobs are one
read-only `TorMetaLine`: "Case scoping off (from the deployment
defaults) · Signature anchor: top (from the built-in default)" — the
current spelling has no field for them ("the formula knobs stay
boot-global", `fpolicy.go:40-43`).

### 4.3 The controls

- **Active types** — a checklist of rows, each a `.tor-hit` checkbox,
  the type in `tor-mono`, its product words, and for a js row the
  detector's `DET-` id through `TorEntityId`. Rows: the five windows
  (a Manual copy starts from the effective list, so the default reads
  `top, bottom` ticked), every candidate (§5), the typed `plugin:<id>`
  entries, the stored-but-forbidden entries. "Add a plugin type" is a
  `TorInlineForm` field with the shape check and a duplicate refusal.
  Nothing ticked shows the R4 sentence: "Nothing ticked. This means the
  default: top and bottom stay active, with no JS or plugin types."
  Whenever `assertion_strict` is ticked, the registry's pinned warning
  shows verbatim above the list. `message` and custom patterns never
  appear.
- **Matching type** — a native `select`: `auto` first, then the five
  windows, the candidates (ticked or not), the typed plugin entries on
  the list. An async choice that is not ticked under Active types is
  allowed (the server allows it) and draws the non-blocking note
  "js:p.x is not active on this project. Nothing matches under it
  until it is ticked under Active types." (the `gated_off` cause).
- **Fallback** — a native `select` over the four builtin windows only.
- **Suggestions** — an ordered list: a row for `message` and one per
  `plugin:<id>` entry, each showing "confidence: <declared>", with
  Move up / Move down / Remove. "Add a suggestion" offers `message`,
  the registered suggest-role plugin types (none shipped today) and the
  typed plugin entry. The list is wrapped in `<TransitionGroup
  name="tor-move">` (the styleguide's FLIP reorder,
  `web/src/styles/base.css:477`; `.tor-move-move` at `:528`): a move is
  seen, transform only, and reduced motion re-steps it.
- **The sentence** (`aria-live="polite"`) is composed from the DRAFT,
  taking inherited values for fields on Inherit. A builtin primary
  reads "Failures match by the failing line (top)."; `auto` reads
  "Broken failures match by the raise chain, failed ones by the failing
  line."; an async primary reads "Failures try Checkout shapes
  (js:p.checkout-shapes) first. While it is unavailable, matching falls
  back to the raise chain (bottom)." (or "…to the built-in rule."); the
  suggest clause reads "When nothing attaches, the message identity
  proposes a merge." or "When nothing attaches, nothing proposes a
  merge." Every string lives in the pure module and is pinned by the
  product-words test.

### 4.4 The guard (before the save)

Each violation names its entry and blocks the Save: a primary whose
windows are not in this layer's enabled list; more than 16 entries; a
duplicate; more than `limits.asyncMax` async entries; a
stored-but-forbidden entry still in the draft; an empty scalar choice;
a malformed typed entry; a body over `valueBytesMax`.

Three notes never block, each naming its type: the not-ticked async
primary (§4.3); the inherited matching type's window that stays active
through the coherence law ("case_top is the inherited matching type. It
stays active even though it is not ticked here."); the fallback's
window ("bottom stays active because it is the fallback.").

### 4.5 The load, the save and its refusals

Loading renders `TorSkeleton`; a failed read renders `TorErrorState`
(the page-state ladder's ERROR rung) with Retry. Save sends the
composed body (D2) and reloads the read. A refusal is an inline
`role="alert"` carrying the server's message and guidance
(`errorLine(err, 'Not saved.')`, `web/src/lib/errorText.ts:109`); focus
moves to it and the row the message names is marked. The success toast
reads "Detection policy saved for this project".

## 5. The row states (a js candidate under Active types)

| # | State | Rendering |
|---|---|---|
| S1 | nameable, an active generation | a normal tickable row |
| S2 | nameable, draft-only (`activeGenerationId` empty) | tickable; the row notes "Not activated yet. Saved, but it keys nothing until a version is activated." |
| S3 | the kill switch is off (`runtime: false`) | every js row stays tickable; one note above the list (D10) |
| F1 | stored-but-forbidden: in the stored layer, not among the candidates | ticked, disabled; the note "Stored on this project, but no live detector answers this name for this project any more. It may have been deleted, or the project moved to another space. Remove it to save." and a Remove action; Save blocked while present |
| F2 | the focused type (`?focus=`) is well-formed but has no row | the note "The link points at {type}. No detector with that type can be named on this project. It may have been deleted, or it belongs to another project or space."; the editor works |
| E1 | no candidates at all | `.tor-empty-note`: "No JS detector can be named on this project yet." and the link "Author one under Detectors" (the same project) |
| E2 | the candidates read failed | the windows still work; the js section shows the error and Retry, never a blank list |
| N1 | not nameable at this plane (`nameable: false`) | disabled, the read's `reason` as the row text; cannot be ticked (no shipped plane produces it; pinned on the canned shape) |
| K1 | the focus arrival | the row scrolls into view, flashes once (`tor-flash`, `web/src/styles/base.css:421`), and its checkbox takes focus |

## 6. The handoff

`DetectorActivateDialog`'s result (the `detector-activate-result`
block, `web/src/components/detectors/DetectorActivateDialog.vue:155-179`)
replaces the docs anchor with an in-app link whose `href` comes from
`router.resolve` over `withFlags(route, { scope: 'project', project,
section: 'detection-policy', focus: row.type })`
(`web/src/lib/chromeFlags.ts:153`), opened in a NEW tab
(`target="_blank" rel="noopener noreferrer"`) for the reason the docs
link already had one: the author's editor stays open.

The link text is "Add it to this project's policy" when no project
lists the type, and "Check this project's policy" when some do; the
lead-in is `activatedFollowUp` (`detectorCopy.ts:199-202`), reworded to
"To make it key anything, add it to this project's policy:" and
"Projects whose policy lists it key recent failures again. For this
project:". The editor's own help link carries the guide's section
(§4.2). Activation itself ticks nothing (R6).

## 7. The plane mapping at the shell

| Scope | Renders |
|---|---|
| project | `DetectionPolicyForm` |
| global | `ScopeEmptyState`: title "The detection policy is edited per project"; body "The server-wide policy is an operator setting (the triage.fingerprint row under General on this scope). It never names JS detectors. Projects inherit it; set a project's policy to override."; action "Open a project" → `{ scope: 'project', section: 'detection-policy' }` |
| space | `ScopeEmptyState`: title "No space-level detection policy editor yet"; body "A space can carry a detection policy through the admin API, but this screen does not edit it yet. Projects in the space inherit it."; the same action |

## 8. The zone map (this change's own; one owner per file)

### Zone S — the two server reads

- `internal/jsdetector/port.go` — the `PolicyCandidate` wire shape and
  the `Service.Candidates` method (the interface at `:544`).
- `internal/triage/jsdetector_service.go` — `Candidates`, a sibling of
  `List` sharing its batched generation handles; its tests in
  `internal/triage/jsdetector_service_test.go`.
- `internal/triage/fpolicy_read.go` (NEW) and
  `internal/triage/fpolicy_read_test.go` (NEW) — the effective walk,
  the vocabulary snapshot, the rewrite recipe.
- `internal/server/routes_detection_policy.go` (NEW) — the two handlers.
- `internal/server/routes_detectors.go` — the unwired fallback's method.
- `internal/server/server.go` — ONE mount line in `routes()`
  (`:679-733`).
- `internal/auth/routes.go` — the two scope rows (beside `:394-406`).
- `internal/server/openapi.go` — the two table entries and the
  component schemas; `api/openapi-v1.json` (regenerated by
  `just openapi`).
- `internal/server/it_detection_policy_reads_test.go` (NEW).

`internal/triage/fpolicy.go` is NOT edited: `fpCfgFor` is frozen by its
tests, and the read is proven equal to it (task 3's oracle).

### Zone W — the web (the SETTINGS bucket of the archived map)

- `web/src/api/detectionPolicy.ts` (NEW); `web/src/api/types.ts` (the
  wire types; a named hand-over).
- `web/src/components/settings/detectionPolicy.ts` (NEW, the pure
  model), `DetectionPolicyForm.vue`, `DetectionPolicyActiveTypes.vue`
  and `DetectionPolicyChain.vue` (NEW).
- `web/src/components/settings/inheritable.ts` and
  `InheritableSetting.vue` (D7's two additive edits);
  `web/tests/inheritableSetting.spec.ts`.
- `web/src/views/SettingsView.vue` — the `TOPICS` entry, the mount, the
  `focus` passthrough.
- Tests (NEW): `web/tests/detectionPolicyApi.spec.ts`,
  `detectionPolicyModel.spec.ts`, `detectionPolicyActiveTypes.spec.ts`,
  `detectionPolicyChain.spec.ts`, `detectionPolicyForm.spec.ts`,
  `settingsDetectionPolicyMount.spec.ts`, and the journey
  `web/tests/journey/settings-detection-policy.e2e.ts`.

### Zone D — the handoff (the JS-DETECTORS files; one owner while in flight)

- `web/src/components/detectors/DetectorActivateDialog.vue` and
  `detectorCopy.ts`; `web/tests/jsDetectorsCopy.spec.ts` and
  `web/tests/jsDetectorsEditor.spec.ts` (the dialog's link case).

### Zone G — the docs and the map

- `docs-site/docs/guides/js-detectors.md` (the section at `:371`; the
  heading byte-unchanged) and
  `docs-site/docs/guides/projects-settings.md` (the topic bullet).
- `openspec/changes/archive/2026-11-24-add-design-system/zones.md` —
  the `JS-DETECTORS` bucket (D9).

## 9. Deferred, with the reason (BLOCKED until its own change)

- **The space, org and instance planes' editors.** No web client exists
  for the org/space settings endpoints; the instance plane is an
  operator plane whose only write today is the generic unvalidated
  settings row — a form there must write through a validated route
  (`SetGlobalFingerprintPolicy` has none). The candidates read already
  takes the plane as a parameter (`?plane=`).
- **The `detectors` map's editor.** No shipped detector declares a
  `ConfigSchema`; it lands with the first one that does.
- **A dirty-draft route guard across settings.** Every sibling form
  discards a dirty draft on navigation; a guard for one form alone
  would be inconsistent, and a cross-settings guard is its own change.
- **`triage.detector_max_types` in the self-hosting guide.** The editor
  states the cap from `limits.asyncMax`; the guide entry is a docs
  follow-up outside this zone.

## 10. Rulings recorded after the web code review (round 1, 2026-11-26)

The web half's fresh-context review traced the save path and found it
sound: exactly the set keys, `[]` kept and `undefined` omitted, never a
null, `detectors` deep-copied, the bounds naming their entry, a 400
answered by the alert, the focus and the marked row. Its findings and
the master's rulings are the contract:

1. **A focused type arrives on Inherit honestly.** The Active types
   row is on Inherit by default, so a handoff's `focus` must not depend
   on the checklist being mounted. With a well-formed `focus` and the
   row on Inherit, the form shows a line: "<type> is not ticked. This
   project inherits its active types. Set this row to tick it." and
   moves focus to the row's control. The link never flips the row to
   Manual (R6: the user ticks and saves).
2. **A JS entry is never called deleted while the candidates are
   unknown.** Until the candidates read is `ready`, a stored `js:*`
   entry renders as "checking" (pending) or "could not be checked"
   (failed), with no Remove action. While any JS entry is unresolved,
   Save is blocked by one guard issue ("JS detectors could not be
   loaded" on failure, with Retry). The same holds for a stored JS
   matching type (item 6).
3. **The carried `detectors` map is never dropped by a field edit.**
   When the draft sets nothing but the stored layer carries a
   `detectors` map, Save PUTs `{ "detectors": <carried> }`. "Stop
   overriding" is a separate action that DELETEs the whole key, behind
   a confirmation that names what it drops: this project's
   per-detector settings.
4. **A viewer and the legacy panel.** With a recipe and no edit right,
   the panel says "A maintainer can rewrite this." It never says that
   nothing maps.
5. **The rewrite dialog names the pin fully**: what is inherited today
   and from where (`before`, `beforeSource`), and what will be set
   here (`after`).
6. **A stored JS matching type that is not a candidate is a guard
   issue**, named, once the candidates are ready. The select never
   shows a raw value.
7. **The chain's winner is the server's.** Every field of the
   effective read carries `inheritedSource`: the plane that would
   answer with this project's layer removed, attributed over the
   `inherited` run by the same law as `source` (for `enabled`, the
   innermost plane that answered either half; the halves carry their
   own). `fieldLayers` picks the winner by it. The client resolves
   nothing.
8. **`layers[]` may carry a `boot` entry** when the deployment's own
   mapping (triage.yaml) contributed. The client renders it as the
   base layer, "Deployment defaults (triage.yaml)". With no such entry
   the base layer reads "the built-in default". This widens §3.1's
   "only the planes whose stored layer was applied".
9. **`InheritableSetting`'s via clause enumerates the planes actually
   present** in the chain, for every settings row that uses it. The
   old text named "the space, then global" only when a space layer
   existed. The new text is true for every chain: D7's edit, ruled
   here as a deliberate improvement.
10. **The typed plugin entry is on the Suggestions list too** (§4.3):
    a `plugin:<id>` can be added to Suggestions directly, shaped by the
    plugin type grammar. Existence is the save-time hook's belt.
11. **Reconciled, nothing to change.** `ignored[].reason` is used and
    `.field` may be named by the client. The rewrite shape is
    `{ layer | blocked, drops, pins }`.
