# The test case view as a test-run-like experience; comments with threads + markdown

## Why (the owner, 2026-11-21, verbatim)

"I don't like the test case view, it should be more similar to a test
run. On the left the names (flat or by hierarchy, same as test runs).
with filters (e.g. last fails and so on, flaky and so ..). Then click
the infos on the right panel .. Test Runs, Metrics, Comments,
Activity, Links, Requirements (or this should be in the links?),
Activity ..

Also improve the comment section, does not look good, redesign, add
proper 'threads'. Use markdown editor with preview (similar to
gitlab). Auto add links if ULID (short) ids are used, e.g. to a test
run, defect and so on (add a proper markdown component and renderer
which supports this, might also be server side (like gitlab does it)?
But rendering makes probably more sense on the frontend?"

## Decisions on the owner's questions

- REQUIREMENTS: a SEPARATE tab, not folded into Links — the
  requirement_links records are structured traceability (the real
  requirement entities), while the Links tab (the typed external
  links, add-defect-typed-links) holds URL references. Both tabs,
  clearly distinct.
- MARKDOWN RENDERING: FRONTEND. The server stores raw markdown (it
  already does — case_comments.body is markdown); a client renderer
  (markdown-it class: fast, plugin-rules, sanitizer) gives the
  instant GitLab-style preview the editor wants, with no server
  render/cache pipeline to keep in sync. Server-side (GitLab's shape)
  buys email/inbox rendering we don't ship.
- THREADS: GitLab-style FLAT threads (one nesting level via
  parent_id), not deep trees.

## What Changes

1. THE VIEW SHAPE: CasesView becomes the run-like master-detail —
   left: the case names with the SAME flat/hierarchy grouping engine
   the test runs use (the runGroups machinery reused), the case-
   dimension filters (last-fails, flaky, muted/defected, ...); click
   -> the right detail panel.
2. THE DETAIL TABS: Test Runs (the case's run history with verdict
   dots), Metrics, Comments (below), Activity, Links (the typed
   external links surface), Requirements (the structured records).
3. THE COMMENTS REDESIGN: threads (parent_id, one level, GitLab
   shape); the markdown editor with live preview (write/preview
   toggle); the renderer with the ULID autolink rule.
4. THE MARKDOWN FOUNDATION: a proper component + renderer (markdown-
   it class + sanitizer); the ULID AUTOLINK: any (RUN|DFC|SUG|TSC|
   LNK)-XXXXXXX token in rendered markdown becomes a router link to
   the entity (title attribute carries the full id); reused by every
   markdown surface (comments now, defect notes after).
5. THE GO SEAM: case_comments.parent_id (the thread column); the
   comment wire gains parent_id; nothing else moves.

## Capabilities

web-ui-shell: the test cases surface mirrors the run experience;
comments thread with markdown + ULID autolinks.
