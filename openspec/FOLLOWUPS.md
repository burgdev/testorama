# Follow-ups ledger — CLOSED

This side-channel is closed (2026-11-06). Every runnable item now
lives in openspec/changes/ where the spec law demands:

- **add-review-hygiene** — all server/web/data-plane findings
  (tracker leak, CSP-test mystery, isShellPath guard, launch gate,
  N3/N6/KPI bugs, archived remainders)
- **add-collapse-ui-updates** — CollapsibleSection fold-a11y +
  nav-collapse placement (lane running)

## Still blocked on the user (kept verbatim, never silently dropped)

- Em-dash placeholder sweep: ~25 sites render bare —/– as empty-value
  glyphs — decide: glyph carve-out or sweep
- add-case-collaboration 3.3b: manual authoring — user-blocked by
  design

New findings go into a change spec, never back into a ledger.

## add-design-system — the never-specced spawns + the zone checker (deferred at archive, 2026-11-24)

Bookkeeping verdict (tasks 0.3, 0.4): every phase S0–S7 landed
(commits 61f393d7 → 36208baf, the customs UI 81d494f2 killing the
last shims); these three never did.

- **audit-web-a11y (DESIGN §8.1)** — never created as a change or
  archive. Its axe-adjacent half is absorbed by add-frontend-audit's
  standing suite (the axe tier); still homeless: the keyboard-only
  journeys (report → result → defect card → defect page → merge;
  runs → compare; cases → mute), the screen-reader passes on the six
  key pages, and owner call §11.7's human NVDA/VoiceOver pass (needs
  an owner ruling: who, and on which platforms).
- **add-command-palette (DESIGN §8.3)** — never created. Carries its
  own server name index (FTS over titles, names and short ids so
  `RUN-…`/`DFC-…` resolve through kindOf), the Go handler + raw
  portable SQL through sqlc + the FTS migration pair under rule 5,
  its backfill and upgrade-path test, and the rung-4 WAI-ARIA
  combobox palette on the ui/ primitives.
- **scripts/check-design-zones.sh (task 0.4)** — never built (no
  commit in history; only spec references at 91b43174, 11218af4,
  6e7e56e0). The zone law was enforced manually through zones.md +
  lane reviews for S0–S7. Build it before the next zone-partitioned
  change, or retire the M6 ruling that promises it.

## add-custom-patterns — the case-view second-defect verb (BLOCKED, the owner's wording: "the second-defect verb in result detail + case view")

The verb is RESULT-scoped (`POST /results/{id}/defects`); the case
view has no single result to attach against. Needs an owner ruling:
which result(s) does a case-level attach target — the latest failure,
or every failure? Never a silent guess. The result-detail half is
landed (ResultDefectLinks).

## add-js-detector-runtime — the policy picker (BLOCKED, needs the owner)

The authoring loop cannot be finished in the GUI: "A detector does
nothing until a policy names its type", and `fingerprint_policy` has no
GUI. A user can author and activate a detector in the browser and then
needs the API to make it do anything. Outside this spec's scope (the
opus UX review's ruling, 2026-11-26) — a follow-up change: the policy
picker (the project/space/org settings' fingerprint_policy editor with
the js:* entries resolved against the detectors table, the cross-org
400 surfaced, the kill-switch-off state honored). Until it lands, the
activate result links to the guide's "Add the detector to a policy".

## The sheet's unsaved-changes guard (design-system follow-up)

TorSheet lacks the dirty-guard TorDialog carries; the authoring GUI
chose the dialog for that reason. The guard belongs in the sheet as a
design-system change every form inherits (the opus UX review's ruling).
