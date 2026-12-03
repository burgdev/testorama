# Proposal: fix-micro-2026-12-04

## Why

The owner's ruling A13 (2026-12-03): comment, doc, citation and config
fixes queue into one daily micro-change: one spec as a list, one lane,
one GLM review, one landing. These items were found today and routed
here.

## What changes (the list)

1. `docs-site/docusaurus.config.js`: `onBrokenMarkdownLinks` is
   deprecated for Docusaurus v4; move it to
   `markdown.hooks.onBrokenMarkdownLinks` (the owner's own build output,
   2026-12-03).
2. `internal/server/openapi.go` (the description at about `:1352`) and
   the regenerated `api/openapi-v1.json`: "shape changes cut a new dated
   version" is the old law; the alpha ruling's wording (the
   fix-api-version-gate review's N1; regenerate through the devtool's
   `openapi`, never by hand).
3. `internal/db/sqlc_pins_test.go`: the version is named in three
   places on a bump; one comment "bump with `sqlc_version`" beside the
   constant (the sqlc review's note 1).
4. The R9b spec's `design.md` and `tasks.md`: any citation the landing
   of zones P to W leaves one line off (the opening re-read's list).
5. THE RAIL'S TAIL GAINS PREFERENCES (the owner, 2026-12-03, verbatim:
   "on desktop it is not on the left nav bar .. (where settings is
   as well)"): `web/src/App.vue`'s `tailNavItems` carries
   `TAIL_PREFERENCES` above `TAIL_SETTINGS` on the wide rail too, every
   auth state, reversing the earlier ruling quoted in the comment at
   `App.vue:455-463` ("the wide rail keeps its shape; desktop discovers
   Preferences through the identity menu"): that menu renders only for a
   signed-in user (`nav/IdentityCluster.vue:52`), so on an `auth=none`
   server and for signed-out visitors Preferences had no desktop entry.
   The comment is rewritten to the new ruling; the nav law spec pins the
   tail's two items (red first: the rail lacks the Preferences entry).
6. THE PROPOSAL BADGE'S FRAGMENT (R9b W's UI re-check, one P2): on
   auto-merged rows the badge shrinks to a fragment ("· ru" at 1440,
   "p · rule-3" at 390) and the proposed rows' author line shows "a…"
   at 390: the badge either hides whole when it cannot show the key or
   drops off merged rows (the lane's choice, one stylesheet assertion
   either way), the author line never clipping below its first word.

## Impact

Docs, comments, one config, and one nav entry (item 5). One lane, one GLM review,
one landing.
