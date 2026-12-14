# Tasks

- [x] 1. The red spec first: `web/tests/testrunsEmptyUploadCommand.spec.ts`
      mounts the view on a zero-run project and asserts the empty state
      renders the upload command containing THIS project's segment, the
      copy button writes the exact command through the (mocked)
      clipboard API, and the auth note appears only on a login server.
- [x] 2. The implementation in `web/src/views/TestRunsView.vue`: the
      command block in the no-filter EmptyState slot (code slab +
      `tor-btn ghost small` copy button + the one teal docs verb + the
      conditional auth note), DESIGN.md tokens, no em-dashes, 12px
      text floor.
- [x] 3. Gates: the touched spec green under vitest; eslint clean on
      both touched files; vocabulary clean (testrun, never the banned
      word).
