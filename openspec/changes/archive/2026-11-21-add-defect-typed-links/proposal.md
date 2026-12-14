# Defect links with types (the Issues -> Links generalization)

## Why (the owner, 2026-11-21, verbatim)

"I am also thinking if we should not use Issues, but Links. Issue is
very specific, but maybe it is what we want? But we might also use
Link and the add links with categories, and one category is Issue. In
the settings I might add Link types (per default Issue, Requirement,
Other, ...) Each category has an icon. Include a good fitting icon
lib with common icons? What do you think?"

And the lifecycle ask: "When I manually add an issue I don't want
just to remove it, there should be a closed button as well (maybe I
have multiple issues to a defect, and some might be already closed,
but the issue is not resolved yet)."

## The ruling (the advisor: GO, with the shape)

The UI says Links; the internal noun is EXTLINK — and per the
owner's refinement (2026-11-21, verbatim): "ExternalLink should be
generic, could also be added to e.g. test cases (e.g. requirements)
and maybe others in future .. Use a external Link ULID." — the link
is a GENERIC entity, not defect-owned:

- external_links (lnk_ — the generic external-link ULID; displayed
  LNK-XXXXXXX per the ULID law): owner_kind ('defect' | 'testcase' |
  ...), owner_id, type_key, url, tracker, ref, title, state
  ('' | open | closed, gated by the type's has_state), state_at/by,
  added_by/at, UNIQUE(owner_kind, owner_id, url). Replaces
  defect_issues (its rows become owner_kind='defect',
  type_key='issue'); the v1 owners are defect + testcase (a case's
  requirement-type external URL reference beside the real
  requirement_links records).
- link_types (org-wide v1): key, label, icon, has_state, builtin,
  position. Seeded: issue (bug, has_state, builtin — the tracker
  plane depends on it, relabelable, not deletable), requirement
  (clipboard-check), other (link). In-use delete => 409 with count.
  In the settings export beside link_templates.
- Tracker sync UNTOUCHED: tracker_issues stays the sync mapping;
  tracker rows render as type issue with read-only state (v2: the
  close button queues the tracker_jobs close op).
- The state column carries the owner's closed-button ask (moved from
  fix-defect-list-ux task 6 — built once, here).
- UI: the Issues tab becomes LINKS; grouped by type in registry
  order (issue first; closed stay visible, dimmed); the add bar's
  type picker as buttons when room (the group-by rule); counts count
  OPEN issue-type links only; the tracker glyph beside the type icon.
- Icons: NO new library — a curated ~24-glyph LINK_ICONS palette in
  TorIcon (the registry law); links store the icon NAME, unknown
  falls back to link; the same palette serves link_templates.icon.
- Requirement-type links are external URL references in v1
  (resolving to requirement records is v2 — requirement_links is the
  real requirement mechanism and stays untouched).

## Not in v1

Per-project/space overrides; record-resolving requirements; tracker
close-from-button; typed links on RUNS (cases ARE in v1 — the
proposal's owner list stands); result-level link icons; icon
uploads.

## Surface decisions

The owner asked 'Include a good fitting icon lib?' — the ruling is
NO new library (the curated TorIcon palette); this DECISION AGAINST
the suggestion is surfaced to the owner in the lane report.
