# Design

## Ruling

The fixture changes, not the gate. The token keeps its prefix and its 44
characters, so the reveal dialog lays it out in the same room.

## What the gate reads

CI checks out one commit, so gitleaks reads the tree at the pushed head
("1 commits scanned" in the red run). The old literal stays in `0f74883e`:
a scan of a full clone's history still reports it there.

## Acceptance

The tree as one commit: 1 finding at the base, 0 with the change. The cells
that mint the token pass unchanged.
