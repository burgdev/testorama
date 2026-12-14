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
4. THE MARKDOWN FOUNDATION: a proper component + renderer in the
   GITLAB/GITHUB FLAVOR (the owner, 2026-11-21, verbatim: "Use
   gitlab or github flavored markdown (with our custom link stuff,
   maybe others as well in future.." and "Also support attachment
   and images as well as basic html (like gitlab)"): the GFM set
   (tables, task lists, strikethrough, autolinks, fenced code),
   BASIC HTML support the GitLab way (a sanitizer ALLOWLIST of safe
   tags/attrs — never raw HTML), IMAGES + ATTACHMENTS in comments
   (paste/drop upload riding the existing attachment machinery; the
   upload inserts an attachment chip or ![](ref) the renderer
   resolves from the blob store), and the CUSTOM RULES as a plugin
   registry on the renderer: the ULID AUTOLINK first (any
   (RUN|DFC|SUG|TSC|LNK)-XXXXXXX token becomes a router link, the
   title carrying the full id); the URL SHORTENER beside it (the
   owner, 2026-11-21, verbatim: "Also detect full urls or ULID, e.g.
   http://127.0.0.1:8670/spaces/general/projects/demo/testruns/
   run_01M7XG2H46V3W4RHHX8RPCXF0G/report or ..#res_01M7XG2H52HA6C7BVD
   YRT0F4T2 and show only a short version (with hover tooltip)"):
   a full URL matching our entity route shapes (testruns/{run}[/report
   [#res_..]], defects/{dfc}, testcases/{tsc}, ..) renders as the
   SHORT badge (RUN-XXXXXXX, deep-link hashes preserved) with the
   full URL in the hover tooltip; the router-link path is preserved,
   foreign origins included (the path is the entity; the origin is
   dropped for routing); future rules slot in without touching
   callers. Reused by every markdown surface (comments now, defect
   notes after).
5. THE GO SEAM: case_comments.parent_id (the thread column); the
   comment wire gains parent_id; the ATTACHMENT LIFECYCLE (the owner,
   2026-11-21, verbatim: "Upload goes into S3/filesystem storage as
   well, deleted when test case is deleted .."): comment attachments
   ride the SAME blob store as everything else (S3/fs, the
   blobledger refcount seam claiming the reference), and a test
   case's deletion releases its comment-attachment refs — the
   existing GC/refcount reclaims the bytes; nothing ad hoc.

## Capabilities

web-ui-shell: the test cases surface mirrors the run experience;
comments thread with markdown + ULID autolinks.
