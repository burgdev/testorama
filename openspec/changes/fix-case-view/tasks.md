# Tasks

- [ ] 1. THE MARKDOWN FOUNDATION: the renderer component (markdown-
      it class + sanitizer; the ULID autolink rule with the router
      links); the editor (write/preview, the GitLab feel); unit-
      tested (autolink edge cases, XSS adversarial)
- [ ] 2. THE THREADS: parent_id on case_comments (migration); the
      wire; the threaded UI (one nesting level, reply composer,
      collapse); the redesign per DESIGN.md
- [ ] 3. THE VIEW SHAPE: the left list with the shared grouping
      engine + the case filters; the right detail panel; the tab set
      (Runs/Metrics/Comments/Activity/Links/Requirements)
- [ ] 4. THE TABS: Test Runs (verdict dots history), Metrics,
      Activity, Links (the typed-links surface), Requirements (the
      records) — each wired to its existing data path
- [ ] 5. Gates: vitest + typecheck + lint; the ULID law (autolinks
      use short ids, titles carry full); the copy laws; DOM evidence
