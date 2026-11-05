## ADDED Requirements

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
maintainer; base==current refuses.

#### Scenario: the dual modes
- **WHEN** /projects/:p/testruns/:run/compare?base=X opens
- **THEN** Diff mode (default) shows the change list + the result diff; Side by side shows two report panes with caseId-linked selection (chain toggle), counterpart empty states, and Base/Current tabs below 1280px; the old /projects/:p/compare?left&right redirects in

### Requirement: Attachment comparison by kind
Images: Allure's ImageDiff reused (side-by-side default via wrapper,
overlay=slider, canvas-diff util feeds the diff mode) + custom
OnionSkin; text: CodeViewer×2 synced default + TextCompare (jsdiff,
unified/side-by-side, chars/words/lines); other kinds side-by-side via
the per-kind renderers; the mode persists per kind.
