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
      collapse); validation tests (no reply-to-reply, same case
      only, deleted parent keeps replies under a placeholder); the
      redesign per DESIGN.md
- [ ] 3. THE VIEW SHAPE: the left list with the shared grouping
      engine + the case filters; the right detail panel; the tab set
      (Runs/Metrics/Comments/Activity/Links/Requirements)
- [ ] 3b. THE AUTOLINK RESOLVER: a batch resolve endpoint,
      project-scoped, backed by a portable suffix-expression index
      (substr(id, length(id)-6, 7)) on runs/defects/cases/suggestions;
      ambiguous tokens render an ambiguous chip; the autolink set is
      RUN|DFC|SUG|CASE (LNK dropped until a route is named)
- [ ] 3c. THE IMAGE RULES: the editor holds pasted files client-side
      inserting ![name](attachment:name); submit uploads WITH the
      comment (no staging blobs; the 5x4MiB cap applies; PATCH-edit
      cannot add attachments); the renderer resolves attachment: via
      apiBlob; EXTERNAL images render as LINKS (the CSP img-src
      'self' data: blob: forbids them — adversarial test)
- [ ] 4. THE TABS: Test Runs (verdict dots history), Metrics,
      Activity, Links (the typed-links surface), Requirements (the
      records) — each wired to its existing data path
- [ ] 4b. THE PURGE TEST: purge a case with a commented image ->
      reconcile + sweep -> the blob reaped (the lifecycle holds via
      the cascade + ledger; pinned by test)
- [ ] 5. Gates: the case list at the MILLIONS bar (server-paged or
      virtualized — all cases ever, not one run); the renderer rule
      (report-surface result descriptions stay on MarkdownPreview
      [rule 8 parity]; every Testorama-authored surface uses the new
      foundation); the markdown dependency flagged for the
      web/package.json owner; vitest + typecheck + lint; the ULID law (autolinks
      use short ids, titles carry full); the copy laws; DOM evidence
