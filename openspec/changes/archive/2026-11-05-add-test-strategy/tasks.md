## 1. Journey tests

- [x] 1.1 Seeded-server harness (rides the demo recipe) + the 15 user journeys with zero-failed-fetches assertion on every page
  — `just journey` (scratch port 8891 + .journey/ DB, never 8670): 18
  journeys green in web/tests/journey/*.e2e.ts. BLOCKED remainder,
  ledgered in hiding.e2e.ts: the in-report UNHIDE leg — the server
  plane 404s the tree/report mounts/search-index for hidden runs even
  with ?show=hidden (results LIST honors it; RunVisible/TreeOpts do
  not). UI forwarding already shipped (showParams + sidebar prop).

## 2. Standing gates

- [x] 2.1 Catchup battery as a just recipe (git archive HEAD → full suite) wired into the orchestrator commit gate + lane skill
  — `just check committed-full` (build + vet + lint + race suite + web
  gates + token lint on a clean archive); wired into the dispatcher,
  and .agents/skills/testorama-lane/SKILL.md commit-gate text.
- [x] 2.2 Token lint (every var(--tor-*) defined) in the just web gates
  — scripts/token-lint.sh in `just web test`. Found and fixed 3 real
  drifts on its first run: --tor-mono-font (wrong name in
  SpacesSection), --tor-motion (undefined, animations silently dropped
  in 2 components), --tor-text-md (referenced 3×, never defined —
  added 15px to the type scale).
- [x] 2.3 Build badge (hash + timestamp) visible in the UI
  — scripts/gen-web-buildinfo.sh → web/src/generated/buildInfo.ts →
  BuildBadge in the sidenav footer (data-testid build-badge) + the
  Settings → About "UI build" row; baked into the dist by
  `just web build`.

## 3. Screenshot pairs

- [x] 3.1 Ours-vs-awesome pair automation for the canonical views (allure-parity skill) + board-keeper chore after demo rebuilds
  — `just parity-capture` → web/tests/journey/parity-capture.mjs →
  .parity/pairs/<stamp>/{tree,awesome}-{light,dark}[-selected].png on
  the same seeded run. First capture + vision-critic round done
  (findings handed to the report owners).

## 4. Ship

- [x] 4.1 Review (claude-sonnet-5-5): FIX-FIRST 6 items → all closed (this commit), fix round, commit, push, archive
  — fix round done in-lane (4 product bugs found by the battery and
    fixed: attachment-prefetch stale-set 404s, api() 204 explosion,
    echarts modal branch missing + x-vue-echarts display:block,
    show=hidden UI forwarding); review/commit/archive is the
    orchestrator's.
