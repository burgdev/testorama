# Defect issues: link, create, and the copy-text composer

## Why

Owner (2026-11-08): "Defects are also the place where we want to add
issues, dont we? Either manual (just add link) or automatically
(github, gitlab) with create issue button. Also add a copy issue text.
With a dialog to select what to include and format (text, markdown).
Assertion, Traceback (collapsed), History (collapsed) .. what else?"

## What changes

### 1. Defect issue links (the manual path)
- `defect_issues` table: (defect_id, url, tracker, issue_ref, title,
  added_by, added_at); one defect ↔ many issues; adding is paste-a-URL
  (GitHub/GitLab URLs parse to tracker+ref; anything else = custom).
- API: GET/POST/DELETE `/defects/{id}/issues` (defects:read/write
  planes); the defect view's Overview tab gets an Issues section
  (chips with tracker glyphs, open-in-new, remove).

### 2. Create issue (the automatic path)
- `POST /defects/{id}/issues/create {tracker, title?, body?}` — uses
  the EXISTING tracker plane (routes_tracker.go's configured
  GitHub/GitLab providers); renders title+body server-side from the
  same composer template as the copy dialog (below); creates the issue
  via the tracker API and stores the link. No tracker configured ->
  409 with the config guidance. The button sits in the defect action
  bar/overflow: "Create issue ▾" (tracker picker when several).

### 3. The copy-issue-text composer (the dialog)
- Dialog: per-section checkboxes + format toggle (Markdown | plain
  text), live preview, Copy button.
- Sections (owner list + orchestrator additions, all optional):
  - Title + defect short id (default on)
  - Assertion / representative message (default on)
  - Traceback (collapsed by default)
  - History: recent occurrence timeline (collapsed by default)
  - Environment: branch, commit, build, run title (from properties)
  - Affected cases (list)
  - Frequency summary: N occurrences across M runs, first/last seen
  - Links to the runs in this instance (deep links, default on)
  - The pattern regexes (repro context, default off)
- Markdown renders fenced code blocks for trace, a details-collapse
  for the collapsed sections; plain text uses indentation + separators.

## Non-goals (this change)

- Bi-directional sync (status pull-back from the tracker) stays Phase B
  (the milestone tracker_ref path).
- Auto-creating issues without a human click.

## Tasks

- [ ] 1. defect_issues table + API (scope planes, cross-org 404, audit)
- [ ] 2. Create-issue via the tracker plane (template render, 409 no-
      tracker guidance, adversarial: wrong-project tracker, dead
      tracker URL)
- [ ] 3. The composer dialog (checkboxes, format toggle, live preview,
      copy) + the Issues section on the Overview tab + the action-bar
      entry
- [ ] 4. Tests: API battery, composer render snapshots per format,
      tracker create happy/409
- [ ] 5. Review (sonnet-5-5), fix round, commit
