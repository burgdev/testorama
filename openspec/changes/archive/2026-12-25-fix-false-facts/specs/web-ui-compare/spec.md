# web-ui-compare Specification (delta)

## MODIFIED Requirements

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

The page's UI laws (add-compare-structure): ONE filter row — the
delta strip IS the filter ("Changed" = the union of the four
transitions, pressed by default when it counts at least one pair; when
it counts none, "All" is the default, so the page never opens on an
empty list beside an open pair; each class a chip; "All" the reset;
the default is set once per pairing, when its first answer lands, and
no chip is pressed before; a later refresh of the same pairing never
moves the press, and a chip the reader pressed survives a change of
base);
the change list carries NO tabs of its own (Added/Removed used to be
both a strip button and a tab). The strip chips carry whole-pairing
counts from the delta (never the loaded page) and no summary hint.
The app-shell breadcrumb HIDES on this route (route meta hideCrumbs
or the route name — one richer breadcrumb, the page's own).

#### Scenario: the shell breadcrumb hides

- **WHEN** the compare route renders
- **THEN** the app-shell topbar breadcrumb is hidden (route meta
  hideCrumbs or the route-name fallback) and the page's own richer
  breadcrumb stands alone; no other route loses its crumb

#### Scenario: the single filter row

- **WHEN** the compare page opens
- **THEN** the delta strip is the one filter: "Changed" (the four
  transitions' union) is pressed by default when it counts a pair, each transition class is
  a chip carrying its whole-pairing count, and "All" resets to every
  pair; the change list renders grouped rows only (no tab strip), and
  a class chip pressed again returns to the pairing's default

#### Scenario: nothing changed between the runs

- **WHEN** a pairing counts 0 changed, 1 added and 3 removed pairs and
  the page opens without a #caseId
- **THEN** "All" is pressed, the list shows the 4 pairs and the open
  pair's row is among them; a default fixed to "Changed" reds the cell

#### Scenario: the deep-link landing

- **WHEN** a #caseId deep link names a pair outside the active filter
- **THEN** the strip switches to All when the pair sits outside the
  Changed union (to Changed when it sits inside), the pair's group
  expands, and the row lands selected with the pager bound

#### Scenario: the #stableKey alias

- **WHEN** the #hash carries a case's stable key instead of its
  caseId (a hand-written or copied link)
- **THEN** the page resolves the pair through the stableKey alias and
  NORMALIZES the URL to the canonical pairKey (caseId) through the
  router's own replace channel

#### Scenario: the stale-link miss

- **WHEN** a deep link names a case that is not in this pairing (all
  pages walked or no more pages)
- **THEN** the miss states it honestly (a cap-hit with pages
  remaining offers "load more pages") AND offers a "Show all pairs"
  action that switches the strip to All and lands the pairing's first
  pair — never a dead end

#### Scenario: the dual modes

- **WHEN** /projects/:p/testruns/:run/compare?base=X opens
- **THEN** Diff mode (default) shows the change list + the selected
  pair's content diff; ?mode=dual shows the SAME change list beside
  the two DETAIL columns (no embedded test lists, no chain toggle —
  the shared compact pair header carries the pager in both modes,
  Base/Current tabs below 1280px); the old /projects/:p/compare?left&right redirects in — CROSS-RUN links (?leftRun=A&rightRun=B, A≠B) land as current=leftRun (the viewed run — the link generator's left), base=rightRun, #caseId (one id=={rid} document lookup on the LEFT side; a failed lookup falls back to the direct view), while SAME-RUN pairs (?run= — the matrix tab's parameter siblings, the results-list two-row pick) keep the direct-compare view: base==current is refused server-side, so the run-pairing page cannot host them. The direct view STAYS (retirement would orphan same-run compares) but composes the SHARED surfaces (CompareSection, the one AttachmentsSection) — never a third chrome.

#### Scenario: the purged base

- **WHEN** ?base= names a run whose row retention purged (a run-purge tombstone exists)
- **THEN** the API answers 404 code run-purged with guidance (pick another base or pin runs long-term), and a never-existed id keeps the generic miss

## ADDED Requirements

### Requirement: A one-sided pair names the run its values come from
For a pair that has a result in one run only, the compare pane SHALL say which
run lacks the case and which run every value below comes from: "Not in the base
run. Everything below is from the current run." and "Not in the current run.
Everything below is from the base run."

#### Scenario: Added and removed
- **WHEN** a pair that exists only in the current run is open, then one that
  exists only in the base run
- **THEN** the first reads that everything is from the current run and its
  values stand under Current, the second that everything is from the base run
  and its values stand under Base; swapping the two sentences reds the cell
