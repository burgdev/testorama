# Add compare structure (the Opus follow-up slice)

## Why

The Opus UX review (filed at openspec/changes/add-compare-refinements/
opus-review.md) split its findings: the concrete asks fold into
add-compare-refinements; the STRUCTURAL items land here - each changes
filtering models, diff semantics, tokens, or zones beyond that change.

## What changes

1. **S1 - one filter row**: merge the delta strip's class buttons with
   the list tabs (Added/Removed exist as BOTH a strip button and a
   tab today). The strip becomes the single filter: "Changed" (union
   of the four transitions) pressed by default, "All" the reset.
   Changes the deep-link landing (rows outside Changed switch to All)
   and the tab-count specs.
2. **D4 - one breadcrumb**: hide the app-shell breadcrumb on the
   compare route (the page crumb is the richer one; needs a shell
   hook - app-shell zone).
3. **Fuzzy step pairing**: same-parent, same-index fallback that
   normalizes volatile hex/number runs in step names - one "renamed"
   row with an inline name diff instead of removed+added pairs
   (demo: sess-10c6 -> sess-1edf).
4. **Step-parameter truth gap** (KNOWN INCONSISTENCY, recorded by the
review): comparePage.stepSignature includes step parameters but
the steps diff ignores them - a pair can be flagged "Content
changed" while every section shows "identical". Decide: show
parameter changes per step (a "params differ" marker, expandable)
or drop parameters from the signature. Same-vs-different must
match the server's verdict.
   DECIDED (implementation round): show them - a per-step "params
   differ" marker, expandable to the per-parameter values, compared
   order-sensitively so the verdict matches the server's body digest
   exactly. Dropping parameters from the signature would be a
   server-side change (internal/query compare.go, outside this
   lane's zone) and would HIDE real information the digest rightly
   counts.
5. **Diff hue token**: a dedicated --tor-diff-* amber (changed chips
   currently use the broken status color - confusing next to real
   broken tests). DESIGN.md token change first.
6. **Readable deep links**: accept #stableKey as an alias in
   resolveKey so hand-written/copied links survive; "show all pairs"
   action on the stale-link miss.
7. **Legacy CompareResultsView**: the third compare surface still
reachable via same-run links - unify or retire.
   DECIDED (implementation round): unify, not retire - the direct
   view is the ONLY home for same-run pairs (the pairing API refuses
   base==current server-side), so retiring would orphan the matrix
   tab's siblings and the results-list two-row pick. Its divergent
   chrome is gone: attachments render through the shared
   AttachmentsSection (the collapsed disclosure the compare page
   mounts), retiring the direct view's static header and its green
   identical check.

## Zone

web/src compare surface + app shell (D4) + DESIGN.md (5). Sequenced
AFTER add-compare-refinements lands (its S3/S4 reshape this surface's
substrate).

## Depends on

add-compare-refinements landed + reviewed.

## Tasks
