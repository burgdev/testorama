# Docs & examples consistency pass (post-burst)

## Trigger

When the current wave commits: requirements traceability (fix in
flight), TUI v2 (user verification + critic round 4), web test view fix
round — plus everything already landed this burst (streaming import,
identity UP-refs, verdicts, static UI, thin client, testo.sh
consolidation, TUI, plugins 2b).

## Checklist

- [ ] README quick start: current commands (testo upload URL flagless
      ref, testo.sh, tui), current screenshots if stale
- [ ] docs/how-to: every feature page cross-linked from the nav; no
      stale references (ci-upload.sh gone; FetchURLSource-era wording;
      old route shapes /report/testorama/ vs /testruns/{id}/report/)
- [ ] Tutorials/quickstart: one happy path end-to-end against the
      current binary (init → run → watch → import URL → verdicts →
      requirements label → tui)
- [ ] Examples all RUN against the demo: examples/python fixtures,
      examples/deploy (ui-proxy + ui-split compose), scripts/testo.sh
      (upload + watch smoke)
- [ ] CLI --help text vs docs (flags added this burst: --batch-files/
      --batch-bytes/--resume/--max-files/--max-total/--job-timeout,
      upload URL flagless refs)
- [ ] OpenAPI golden vs docs/reference field lists (verdict counters,
      requirements surface, remote-import identity)
- [ ] MCP tools doc (README of the mcp command) matches tool surface
- [ ] schemas/ two-file regeneration drift check
- [ ] Vocabulary gate repo-wide (testrun/testcase) incl. docs
- [ ] The dashboards/requirements/perf specs' Impact sections don't
      promise anything docs contradict

## Method

One lane (glm) or orchestrator pass at quiescence; `just docs build`
strict is the gate; examples smoke against a fresh demo server.
