# Resolution policies: design decisions

The proposal is the brief; this file records the decisions taken where
the proposal was silent or ambiguous, so review can challenge them.

## Storage shapes

- Global plane: settings-table row `triage.resolution` (JSON, never
  secret). The validated editor is the dedicated admin route pair
  (`GET|PUT /api/v1/admin/triage/resolution-policy`); the generic
  `PUT /api/v1/settings` can also write the row (admin-only) — a junk
  row there answers the default with a loud log, never a 500.
- Project plane: `project_settings` key `resolution_policy`
  (shape-validated by the query plane; export/import rides the existing
  project document automatically).
- Per-defect: `defects.verify_override` (JSON, `''` = none).
- Stored layers are PARTIAL objects (`{mode?, n?, withinDays?}`); the
  resolution merges field-wise override > project > global > built-in
  default. Writes accept partials (tighten N without restating mode);
  unknown fields refuse (config-loader posture).
- Provenance: the effective read states the source of every field plus
  a headline source (the highest contributing plane — the badge).

## Occurrence semantics (subsumes the defect-automation plugin)

- Linked set = explicit links ∪ attached occurrence cases (what the
  fingerprint attached — the sweep's existing split).
- Evidence run (linked): every case in the linked set exercised, latest
  attempt per case (max seq; retries disagree or any flaky hint →
  ambiguous), all green. Partial exercise = neutral (no increment, no
  reset); red = streak stop. Flaky = neutral (the plugin's default).
- Evidence run (scope): a run matching any scope rule with NO attached
  occurrence of the defect in it (fingerprint and override matches both
  attach, so occurrences are the conservative truth under consumer
  lag). Scope-less, link-less defects never accumulate on this path
  (absence of a scope is absence of an observational window) — the
  quietWindow rule or a human closes those.
- The streak counts TRAILING consecutive evidence runs (newest
  backwards) — an occurrence resets structurally (recurrence reopens
  the defect; the next fix restarts fixed_at) and conservatively (the
  count stops at any non-green run).
- The verify transition's triage row carries the policy snapshot
  (`occurrence policy N=3 (source: global): …`).

## The withinDays bound

- Bound reached without N → the defect STAYS fixed and mints ONE
  `kind='verify'` triage-queue row (anchor_at = fixed_at; confirm =
  manual verify, dismiss = keep waiting; a settled row never re-mints
  on the same anchor; a re-fix may surface again).
- Exempt and manual defects surface too — that IS the human decision.
- Migration 00031 rebuilds triage_suggestions (kind gains 'verify';
  case_id/result_id become NULLable — verify rows carry a defect, not a
  result; the ''-sentinel would violate the FK, the 00006 lesson).

## The human-reopen law (interpretation)

`verify_exempt` pins when a human-in-origin actor (anything but
`system` and `plugin:*`) performs fixed|verified → known. The pin
SURVIVES the next fix (the proposal: "exempt from auto-verify for its
lifetime" — a pin that died at the fixed transition would be
unobservable at verify time, since only fixed defects verify). It ends
at verified or invalid (any actor): a human closed the question, and
invalid → new starts a fresh, non-exempt lifetime (the plugin's
stance). The system's own recurrence reopen never pins.

## Legacy mapping

A CONFIGURED `verify_window_days` (file or env, any value) maps once at
boot to the global `quietWindow` policy (withinDays = the configured
window); an admin-set row always wins. Unconfigured deployments answer
the new default (occurrence, N=3) — the proposal says quietWindow "is
no longer the default", so the mapping must be conditional on explicit
configuration, else occurrence would never be anyone's default.
`Settings.VerifyWindowExplicit` tracks that.

## Scale

The sweep resolves policies per defect (two indexed reads + a settings
read, cached by SQLite's page cache); occurrence evidence walks per
defect over indexed result lookups (linked) or the project's run list
bounded at 5000 (scope) — the same shape the quietWindow path already
documented. The queue mint is idempotent by unique index.

## Surfaces

- Settings plane: new "Defects" topic (identical at every scope; space
  renders the honest ScopeEmptyState — the space plane is future).
- Defect detail: the effective-policy badge (source named), the
  per-defect override editor, the exemption note.
- OpenAPI: the five new routes are registered; `api/openapi-v1.json`
  regenerated (`just openapi`).
