# Tasks

- [ ] 1. Red: a space URL in slug form (the server's canonical) shows the
      space's member projects, not the empty state (the failing case:
      /spaces/testing with members present)
- [ ] 2. Fix: resolve the segment to the space id before the member
      filter (SpaceView.vue spaceScope; the projects listing carries
      spaceId + spaceName; audit every other segment consumer for the
      same opaque-law hole)
- [ ] 3. The reserved "general" segment and the honest-unknown path
      (a segment matching nothing) stay correct
- [ ] 4. Gates: the space routing tests (web/tests/spaceRouting*) + the
      affected specs green; a capture pair (slug vs id) showing both
      render the members
