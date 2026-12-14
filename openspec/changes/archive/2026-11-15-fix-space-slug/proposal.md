# Fix the space-slug view bug (Block 1b P1)

## Why

The Block 1b digest's first probe found a MUST: the slug form of a space
URL — the form the server 301s to as CANONICAL — renders "No projects in
this space" while the id form shows both members. SpaceView.vue compares
the raw URL segment to project spaceIds with no slug resolution, though
spaceNav.ts declares the segment OPAQUE (id or slug interchangeable; the
server heals either form to the canonical slug on reload, so a post-F5
URL carries the slug).

## What Changes

The space landing resolves the segment: a slug segment maps to its space
(through the visibility-scoped projects listing, which carries spaceId
and spaceName), then the member filter compares ids. The opaque-segment
law in spaceNav.ts is upheld everywhere the segment is consumed.

## Capabilities

### ui-shell

- Both canonical URL forms (id and slug) of a space render its members.
