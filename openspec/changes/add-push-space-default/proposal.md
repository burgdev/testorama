# Pushed projects land in a space automatically

## Why (the owner, 2026-11-15, verbatim)

"Usually if a project is pushed it should go automatically into a
space, if user (or token) belongs to only one space this is the
default, if it has multiple a space needs to be defined when pushing
test results"

Today a project minted by a first push (the external_ref path) lands
ungrouped (space_id NULL) and needs manual assignment in the settings.

## What Changes

The space resolution at project-mint time, in order:
1. EXPLICIT: the push carries a space (the upload parameter — CLI
   flag, API field; slug or id, both accepted per the opaque-segment
   law)
2. TOKEN: the upload token is scoped to one space
3. USER: the pushing user (or token owner) belongs to exactly one
   space — that space is the default
4. UNGROUPED: no space resolves; today's behavior

If the user belongs to multiple spaces and no space is defined, the
push does NOT fail silently into ungrouped: it fails with a clear
error naming the spaces (the honest refusal beats the surprise
ungrouped landing) — unless the server runs auth=none (no user
identity), where ungrouped stays the default.

Existing projects keep their space (the resolution only fires at
mint).

## Capabilities

### ingest

- A pushed project's space resolves explicitly, by token, or by the
  user's single membership; ambiguous cases refuse with guidance.
