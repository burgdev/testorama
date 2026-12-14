# The policy picker: the authoring loop's missing half

## Why

The owner, 2026-11-26, verbatim: "1. Add it".

The JS detector GUI's final UX review ruled: "A detector does nothing
until a policy names its type, and `fingerprint_policy` has no GUI. So
a user can author and activate a detector in the browser and then needs
the API to make it do anything." The authoring loop has a hole: the
last step, telling a project which detectors run, lives only in the
settings API and the YAML. This change closes the loop.

The inherited rulings this change builds on — the owner's active-set
ruling of 2026-11-21, "empty means the default, never all", "a list
REPLACES the outer, never unions" — are quoted verbatim with their
sources in `design.md` §1, and each names where the editor satisfies
it.

## What Changes

1. THE DETECTION POLICY EDITOR, at the project scope of the settings
   shell (a new topic, `detection-policy`, "Detection policy"): the
   project's `fingerprint_policy` edited as a form, never raw JSON.
   - Four fields, each an inherit-or-set-here row: **Active types**
     (`enabled`: the five built-in windows, every JS detector the
     project may name, typed `plugin:<id>` entries), **Matching type**
     (`primary`: `auto`, a window, an async type; never `message`),
     **Fallback** (the four windows only) and **Suggestions** (the one
     ORDERED list: `message` and plugin types, in probe order; never a
     window, never `js:*`). A live sentence says what the policy does.
   - The round-trip is defined field by field: the `detectors` map is
     carried unchanged; a layer in the older spelling is read-only
     until an explicit, server-computed rewrite; unset fields are
     omitted, never sent as null; the form blocks what the server
     would refuse, naming the entry.
   - The states the runtime already has are shown, not hidden: the
     kill switch off (saved, not running), a detector with no active
     version (keys nothing until activated), a stored entry no live
     detector answers any more (the user removes it; never silently
     dropped).
2. TWO SERVER READS (the change is no longer web-only): the effective
   policy with per-field provenance,
   `GET /api/v1/projects/{project}/detection-policy` (the
   `defects/resolution-policy` precedent), and the candidates a plane
   may name,
   `GET /api/v1/projects/{project}/detection-policy/candidates?plane=project`
   (`GET /detectors` lists what the CALLER may author, not what the
   PLANE may name). Both ride `project-settings:read`.
3. THE SAVE: through the existing `PUT /settings` — the save-time hook
   stays the one validator (the cross-org 400, the plane grammar, the
   kill switch never consulted); a refusal surfaces inline naming the
   entry. "Stop overriding" is the existing `DELETE` of the key.
4. THE ACTIVATION HANDOFF: the detector GUI's activate result links
   into the editor with the detector's row focused
   (`?focus=<type>`), replacing the docs-only stopgap; the guide's
   "Add the detector to a policy" section becomes the editor's own
   help, its heading and anchor unchanged.
5. THE LAWS: the settings shell's shape, the `ui/` primitives, the
   copy laws, the ghost language; `InheritableSetting` is reused (one
   row per field, the pinned mode never offered) with two additive
   edits; no new `ui/` primitive. The plane mapping is ruled: the
   project plane ships; global (the instance plane), space and org are
   BLOCKED with the shell's one empty state and their wording. MCP is
   ruled out for this change, the runtime's reason carried.

The decisions, the wire contracts, the row states and this change's
own zone map are in `design.md`; the server reads are specified in
`specs/plugins/spec.md`, the editor in `specs/web-ui-settings/spec.md`.

## The oracle

The loop closes end-to-end in the browser: a project maintainer opens
Settings → Project → Detection policy, ticks a detector's type, sets
the matching type and saves; the stored row is what the form composed
(no nulls, the `detectors` map intact), the effective read reports the
project as the source, and the landed end-to-end tests
(`TestJSRowIDIsTheIdentityEndToEnd`) already proves the next failure's
fact stores under the type. The hook's refusals surface inline (the
cross-org 400, an entry that died after the read). The inherited state
reads honestly from the server's own walk — proven equal to
`fpCfgFor` over the plane matrix. The 12px floor, both themes, 390 and
1440 — the opus UX review live.
