# Tasks

- [ ] 1. THE MARKDOWN FOUNDATION: the renderer component (the GFM
      flavor set; the sanitizer HTML allowlist the GitLab way; the
      plugin rule registry with the ULID autolink first); the editor
      (write/preview, paste/drop image upload inserting attachment
      refs, the renderer resolving them from the blob store);
      unit-tested (autolink edges, the URL shortener for every
      entity route shape incl. the #res_ deep links, the HTML
      allowlist, XSS adversarial, image-ref resolution)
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
