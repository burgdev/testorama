# compare Specification

## Purpose
TBD - created by archiving change add-report-v3. Update Purpose after archive.
## Requirements
### Requirement: The compare page
GET /api/v1/projects/{p}/testruns/{run}/compare?base= SHALL return
paired rows {caseId, stableKey, base?, current?, transition, changed}
(transitions: newly-failing/fixed/still-failing/content-changed/
unchanged/added/removed), pairing 1:1 on the FINAL attempt by caseId
(null case_id → stableKey fallback; same-key siblings dedupe to the
final attempt), cursor-paged, default base = the previous finished run
under the history policy — resolved branch-first in SQL and paged
until the candidates are exhausted (a wall of ≥64 newer foreign-branch
priors must not hide an older same-branch prior). Envelope semantics:
page.total counts PAIRS under the current view (retries/matrix
siblings are one pair, never raw rows); delta counts every class over
the WHOLE pairing, never just the page; base.policy appears ONLY when
the base was default-resolved — its absence means the base was
explicit; links.next pins the resolved base as ?base= so a run landing
mid-walk cannot drift the pairing or strand the cursor. Cross-project
base 404s; hidden runs/results excluded unless ?show=hidden by a
maintainer; base==current refuses. A base purged by retention answers
404 with code run-purged (the pinned state name: purged — never a
generic miss that reads as never-existed; add-storage-analytics-
retention A4).

#### Scenario: the dual modes
- **WHEN** /projects/:p/testruns/:run/compare?base=X opens
- **THEN** Diff mode (default) shows the change list + the result diff; Side by side shows two report panes with caseId-linked selection (chain toggle), counterpart empty states, and Base/Current tabs below 1280px; the old /projects/:p/compare?left&right redirects in — CROSS-RUN links (?leftRun=A&rightRun=B, A≠B) land as current=leftRun (the viewed run — the link generator's left), base=rightRun, #caseId (one id=={rid} document lookup on the LEFT side; a failed lookup falls back to the direct view), while SAME-RUN pairs (?run= — the matrix tab's parameter siblings, the results-list two-row pick) keep the direct-compare view: base==current is refused server-side, so the run-pairing page cannot host them

#### Scenario: the purged base
- **WHEN** ?base= names a run whose row retention purged (a run-purge tombstone exists)
- **THEN** the API answers 404 code run-purged with guidance (pick another base or pin runs long-term), and a never-existed id keeps the generic miss

### Requirement: Attachment comparison by kind
Images: Allure's ImageDiff reused (side-by-side default via wrapper,
overlay=slider, canvas-diff util feeds the diff mode) + custom
OnionSkin; text: CodeViewer×2 synced default + TextCompare (jsdiff,
unified/side-by-side, chars/words/lines); other kinds side-by-side via
the per-kind renderers; the mode persists per kind.

### Requirement: The compare section anatomy (C2 — the item-1 restyle)
Every diffed section (Properties/Steps/Error) on EVERY compare surface
(the compare page's pair pane AND the direct-compare view) shares ONE
section grammar: a real disclosure header (chevron + title + count
chip + the changed-only filter), differing sections open per default,
identical sections collapse to the one-line state (check +
"identical") that EXPANDS to render both sides (body-first — never a
dead static line), sections empty on both sides render not at all
(non-empty-only), and the sides' display names ride the caller
(Base/Current on the page, Left/Right on the direct view) into the
column headers and one-sided flags. Attachment comparison composes C1's
AttachmentCompare on BOTH surfaces (pairing by name#seq, per-kind
surfaces) — the legacy attachment diff rows are gone (one surface,
never a fork). The pair pane's header anchors its right-edge items
(transition chip, pager) in ONE rail; the duration delta pill carries
no parentheses and stays accent-neutral (a moved duration is not a
status).

#### Scenario: the identical section expands
- **WHEN** a pair's Properties (or Steps/Error) content is present and
  identical on both sides
- **THEN** the section renders collapsed to one line reading
  "identical" with a working disclosure that expands to show both
  sides' values

#### Scenario: one attachment-compare surface
- **WHEN** either compare surface renders attachments
- **THEN** C1's AttachmentCompare renders the paired rows (identical /
  content-differs / one-sided flags) — the same primitive on the page
  and the direct view, never a second divergent list

### Requirement: Legacy compare URLs

`/projects/:p/compare?left&right&leftRun&rightRun` (cross-run, A≠B) SHALL
routes into HISTORY mode (anchor+base = left, target = right, no
probe fetch — the case resolves from the anchor's document);
same-run pairs (?run=, or leftRun==rightRun) route into MATRIX mode.
One-sided, empty and ?case= links keep the direct CompareResultsView
as the honest fallback. `/defects/:id/compare` redirects into defect
mode (query + hash preserved, defect id → ?defect=); the standalone
DefectCompareView is retired — its behavior lives in the shell's
defect mode.

#### Scenario: the legacy front door

- **WHEN** a legacy cross-run link opens
- **THEN** the shell's history mode renders with the anchor's own
  attempt list, base = the anchor, target = the linked historical
  attempt

