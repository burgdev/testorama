# The empty testruns page shows the exact upload command (B1A-14 / B1AR2-03)

## Why

Block 1a round 1 carried a should with its own FABLE-DECIDED weight —
B1A-14: "the simplicity bar's biggest win for a new user". The empty
testruns state told you WHAT to do ("Upload results for this project
and testruns appear here.") but not HOW: the journey's hardest step
(the first upload) had no on-ramp in the UI. The round-2 advisor found
it was **silently dropped** (B1AR2-03): hard rule 7 says deferred
items come back BLOCKED with the reason, never silently dropped. This
lane delivers it.

## What Changes

- `web/src/views/TestRunsView.vue` — the no-filter empty state (a
  project with zero testruns) gains the ready-to-run first-upload
  command in a copyable code slab:
  `testorama upload --api-url <server> --project <segment>
  --testrun-ref local#1 --results-dir allure-results`
  - the binary name is `testorama` (DESIGN.md naming law: lowercase
    testorama in every command the UI shows; the `testo` alias is a
    shell provision, never assumed);
  - `--api-url` is the server URL the web client itself talks to
    (`apiBase()` or `window.location.origin` — the MyTokens MCP-row
    precedent, split deployments included);
  - `--project` is THIS project's real URL segment (the same segment
    the page's own API calls carry; the server resolves id or slug
    interchangeably — internal/orgs/projecturl.go);
  - `--testrun-ref local#1` is the quick-start's first-run ref shape;
  - `--results-dir allure-results` is the conventional Allure results
    directory (the docs' own example flags).
- A copy button on the slab (the house pattern: `navigator.clipboard`
  with the quiet fallback, "Copy" flipping to "Copied"), carried by
  the button law's `tor-btn ghost small` classes.
- An honest auth note: when the server is not auth=none (the auth
  store's status), one line names `testorama login` / CI's
  `TESTORAMA_API_KEY` — the command alone would 401 there.
- One teal verb link to the CLI how-to page through the docs link
  registry (`DOCS_LINKS.sendResultsCli`), satisfying B1A-14's "link
  the how-to page" and DESIGN.md's one-teal-action empty-state law.
- The hint copy stands as written (the round-1 FABLE-DECIDED state
  copy); the filtered empty state (a filter that matches nothing) is
  untouched — the command belongs to the truly-empty project only.

## Impact

- Specs: `openspec/changes/fix-b1a-14/specs/ui-shell/spec.md` (ADDED
  requirement).
- Tests: `web/tests/testrunsEmptyUploadCommand.spec.ts` — the red was
  proven before the implementation landed (the command block, the
  project ref inside it, the clipboard copy, the auth note's two
  modes).
- Zones: `web/src/views/TestRunsView.vue` + the new spec file only.
  No Go files (`internal/**` belongs to a sibling lane).
