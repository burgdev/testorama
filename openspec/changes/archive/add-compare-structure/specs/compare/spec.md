# compare Specification (delta)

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
transitions, pressed by default; each class a chip; "All" the reset);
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
  transitions' union) is pressed by default, each transition class is
  a chip carrying its whole-pairing count, and "All" resets to every
  pair; the change list renders grouped rows only (no tab strip), and
  a class chip pressed again returns to Changed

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
column headers and one-sided flags. Attachment comparison is the ONE
shared AttachmentsSection on BOTH surfaces (a collapsed disclosure
over C1's AttachmentCompare — pairing by name#seq, per-kind surfaces)
— the direct view's own static header (and its green identical check)
is gone (one surface, never a fork).

STEP PAIRING (add-compare-structure 3): children pair by exact name
(duplicates in document order, name#occurrence) and then a
volatile-name fallback over the leftovers — same parent,
order-preserving, names that differ only in volatile hex (4+ chars)
or number runs (the demo's `sess-10c6` → `sess-1edf`). A volatile
pair renders ONE "renamed" row carrying an inline name diff (both
full names, the moved token highlighted), never a removed+added
pair; children under a renamed parent still pair by name (a parent's
name is not part of its children's keys). Genuinely different names
never fuzzy-pair; names with nothing stable left (an all-hex word)
stay two one-sided rows.

STEP PARAMETERS (add-compare-structure 4 — the decided truth gap):
the server's content digest counts step parameters, so the section
diff does too — a paired step whose parameters differ (compared
order-sensitively over the full arrays, matching the digest) carries
a "params differ" marker on its row and counts as changed; the
marker expands to a per-parameter panel (name, both sides' values).
Same-vs-different matches the server's verdict: a "content changed"
pair can no longer render with every section identical.

CHANGED HUE (add-compare-structure 5): every "changed" mark on the
compare surfaces (section/stage/attachment chips, one-sided and
status-changed tints, +/− gutter glyphs, renamed tokens) reads the
--tor-diff-* golden-amber token set (DESIGN.md) — never a status
hue. The identical-attachments group label reads its count honestly:
"1 identical attachment", "N identical attachments".

#### Scenario: the identical section expands

- **WHEN** a pair's Properties (or Steps/Error) content is present and
  identical on both sides
- **THEN** the section renders collapsed to one line reading
  "identical" with a working disclosure that expands to show both
  sides' values

#### Scenario: the volatile rename renders one row

- **WHEN** the two sides hold one step each under the same parent and
  the names differ only in a volatile hex/number run
- **THEN** ONE renamed row renders with both full names and the moved
  token highlighted; its children still pair by name beneath it; a
  hex-only letter run with no digit (a plain word like "added" or
  "faded") NEVER masks — volatile runs require at least one digit

#### Scenario: the diff token separates changed from broken

- **WHEN** any compare surface marks a row, chip, gutter glyph or
  rail token as CHANGED (content differs between the sides)
- **THEN** it uses the --tor-diff-* amber token (light #8a5a06 / dark
  #facc15, WCAG AA on both themes), never the broken status hue —
  a changed result is not a broken result

#### Scenario: the params-only change is visible

- **WHEN** a paired step's parameters differ while its name and status
  do not
- **THEN** the row carries the "params differ" marker (expands to the
  per-parameter values), the steps section counts it as changed, and
  a pair the API calls content-changed shows at least one loud mark;
  the client compares parsed-parameter order-sensitively (consistent
  with the server's raw-json digest for same-producer payloads —
  raw-key-order or whitespace drift can flag server-changed while
  the client shows equal, and the server digest also carries step
  timings/statuses that the client diff does not render)

#### Scenario: one attachment-compare surface

- **WHEN** either compare surface renders attachments
- **THEN** the shared AttachmentsSection renders the paired rows
  (identical / content-differs / one-sided flags) collapsed by
  default — the same disclosure on the page and the direct view,
  never a second divergent list
