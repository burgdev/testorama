# Proposal: fix-defect-runs-parity (one runs tab + pattern re-triage)

## Why (owner, verbatim)

> "The defect test run grouping is still not done as specified, toggle
> between grouped by test run and test name. it is onyl like this in a
> confirmed defect, why is it different for a suggestion? They should use
> exactly the same."
>
> "Also review it with a ux designer, it does not yet look good .."
>
> "What if I chagne the pattern later? It should add to the new defect."

## What changes

### 1. One runs surface, both states

The runs-grouping toggle (Test runs | Tests) exists in the confirmed
defect's RunsTab (`web/src/components/defects/tabs/RunsTab.vue`) but the
suggestion surface (`SuggestionOverview.vue` + its run listing) renders a
different, toggle-less layout. The law: confirmed defects and suggestions
use EXACTLY the same runs surface - one component (RunsTab or an
extracted shared core), the same grouping toggle with the same persisted
preference, the same row grammar (run identity, match-state chips, retry
law, properties). A suggestion is a defect that is not confirmed yet -
the surfaces must not fork.

### 2. UX review pass (the owner asked for a designer's eye)

The runs tab gets a UX review (opus, plan mode) against DESIGN.md/
PRODUCT.md + the allure-parity skill; its recommendations land as a
polish pass in this change (layout rhythm, hierarchy, density - not a
redesign).

**The opus review landed (2026-11-11); its MUSTs are delivered:** the
raised sticky header band vs primary rows; the props line merged into
the header block; the tree-group count anatomy (a Counter island in
failed tone + muted tabular 'of N', the full sentence in title/aria);
the fixed right cluster [match | retry | duration | vs] with the
always-rendered chevron gutter; the border on the row; the styled
skipped match variant; names in text-primary with teal+underline only
on hover; the Group-by as a real segmented control (radiogroup, arrow
keys) on its own tool-row line with the summary at the right and the
compare bar on line 2; the shared core extraction
(RunsSurface/RunsRow/RunsGroupHeader) with suggestion+mute mounting it
(subject noun as prop, 'attached' only on confirmed, mute keeps its
bell-off chip); header click proxies the toggle; the props popover on
the overlay surface with focus in/out.

**Owner rulings on the review's open questions (2026-11-11,
verbatim):**

> "(1) the Group-by toggle labels become 'By test run | By test name'
> (not 'Test runs | Tests') - update the segmented control segments,
> the aria labels, the persisted-preference key stays, and any
> spec/docs references."
>
> "(2) the 'No passed' filter chip becomes a 'Passed' TOGGLE chip: ON =
> passed rows included, OFF = passed rows hidden (default per the
> current filter behavior - i.e. it reads as an inclusion toggle, not
> a 'not passed' filter); sentence-case 'Passed', same chip grammar,
> aria-label like 'Include passed results'."

Both are delivered (the toggle labels read By test run | By test name;
the Passed chip is an inclusion toggle, ON by default, count = the
passed rows).

### 3. Pattern re-triage (the pattern-change question)

Today the matcher attaches occurrences at INGEST only; editing a
defect's pattern does not re-run existing results. The law: saving a
pattern edit triggers a re-triage pass over the project's failure
results - each replays through the updated matcher so affected
occurrences attach to (or move to) the right defect. Semantics:

- Full-confidence attachments may move (with audit); lower-confidence
  suggestions re-compute;
- The snapshot law for historical run data is preserved (a defect's
  frozen counters stay frozen; the occurrence links re-resolve);
- The pass is idempotent (the matcher's wrote-gates already make
  replays no-ops for unaffected results);
- Scope + progress surface on the pattern editor (project failures,
  done/total), runnable also as a manual action.

**Delivered shape (2026-11-11):** the save (PUT /defects/{id}/pattern)
kicks the async pass; every failure replays through resolveAttachTx
(the one resolution engine); unattached matches attach, occurrences
the override now outranks MOVE (first-match stamps stay frozen — the
snapshot law), and the counts ride the defect detail's retriage field
(the editor's progress strip + the manual re-run verb, which is the
same PUT with the current pattern). The tier-3/4 suggestion mint is
NEVER replayed (the upsert's last_result_id guard would double-count
aggregator counters); suggestions recompute through the save's own
detach/absorb paths plus the pass's result-keyed resolves.

## Impact

Defect surfaces (one component family) + the triage engine's re-match
path + the pattern editor. Regressions: suggestion-vs-confirmed DOM
parity spec (same toggle, same grammar); re-triage spec (edit pattern ->
occurrence moves to the new defect, unaffected results untouched,
idempotent re-run).

The suggestion's runs feed rides the EXISTING queue occurrences route
(?scope=runs) and the re-triage state rides the EXISTING defect detail
and pattern PUT - no new auth-scoped routes (the auth allowlist is a
neighbor lane's audited file). The mute mounts the shared surface
through the query plane's case-history route. OpenAPI entries for the
?scope=runs parameter and the detail's retriage field ride the
api-explorer lane's regenerated openapi.json (flagged, not edited -
api/openapi-v1.json is that lane's live file).
