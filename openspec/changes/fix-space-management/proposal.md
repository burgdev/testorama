# The spaces management surface: see everything, change it in place

## Why

The owner's direct report (2026-11-15, the user law): "Where and how do I
assign projects to spaces? I can create a space in the global setting, I
can assign one, but I don't see which projects are in which spaces and I
cannot modify it."

The API is complete (assign/unassign/move at
/api/v1/admin/spaces/{space}/projects/{project}) and the space landings
show members — but the MANAGEMENT surface (settings > Spaces) shows only
counts in its list view; the member rows and the move controls hide in a
detail expansion nobody finds. There is no one place showing every space
with its projects and offering the change in place.

## What Changes

The Spaces section becomes the management table: every space row shows
its member projects inline (names, not ids), each member carries
unassign/move controls, and the assign picker is reachable per space.
The one-space-per-project law stays (assigning elsewhere MOVES — surface
that honestly: the picker says "moves the project out of <space>").

## Capabilities

### ui-shell

- The spaces settings section shows each space's member projects inline
  and offers assign, move, and unassign in place.

## Owner follow-up (2026-11-15, verbatim)

- "when I add a new or remove it again the list is not directly
  updated, I need to refresh the page" — the member list must update
  reactively after assign/unassign/move, with no manual refresh.
- "project adding might be difficult if we have a large number of
  projects, maybe add a autocomplete select" — the assign picker
  becomes a typed autocomplete select (search by name, keyboard
  navigable), not a plain dropdown.
