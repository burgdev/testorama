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

## Impact

Docs, comments and one config; no behaviour. One lane, one GLM review,
one landing.
