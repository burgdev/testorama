# Defect pattern UI: the missing web surface

Status: Proposed (user 2026-11-07: "I also wanted to manually update the
pattern, merge defect and split defect. I thought we speced all this, but
I dont see it yet, but maybe it is just not in web ui yet?" — it was: the
backend shipped with the archived 2026-11-04 add-triage-signature-ux; the
web UI was never built).

## Why

The entire defect-signature model is live in the backend: the fingerprint
engine (fingerprint.go: SignatureParts/Signature/MessageKey/Fingerprint),
stored normalized signatures + generated regexes, SavePatternOverride /
ClearPatternOverride (overrides.go) behind PUT/DELETE
`/api/v1/projects/{p}/defects/{id}/pattern`, the no-resurrection override
rule, one-click merge on suggestion-confirm, and split-via-narrowing. ZERO
web code calls any of it. The user's workshop UI never landed.

## What changes (web only, on the existing API)

1. **The signature popover** (the spec's "fingerprint explained in plain
   sight"): per defect AND per suggestion — the normalized signature
   lines, the generated message/trace regexes, recent matching examples.
2. **The pattern editor**: the editable-regex form (message + trace,
   prefilled from the generated regexes); save = PUT the override, with
   the split/merge consequence stated in the confirm copy (narrow = split,
   the split population re-enters triage; broaden = absorbs open
   suggestions); clear = DELETE (back to the computed fingerprint).
3. **Merge affordances**: the suggestion one-click merge (attach + link,
   no fingerprint rewrite) surfaced in the defects lanes; plus a
   merge-two-defects action (maintainer: pick target defect; occurrences
   re-link, the abandoned fingerprint unclaims per the no-resurrection
   rule — via the override API or the documented merge path that already
   exists server-side; verify which endpoint the suggestion merge uses
   and reuse it).
4. **Split affordance**: from the defect detail — narrow the pattern
   (the editor) + the affected-occurrences preview (which rows will
   re-enter triage) before saving.
5. **match_source visibility**: defects whose pattern is an override
   carry a marker (match_source: override) with the popover explaining
   precedence.

## Impact

web/src/views/DefectsView.vue, NEW web/src/components/defect/**, web/tests.
No backend changes (the API is complete; if a gap is found, REPORT it,
do not edit internal/* — the rbac lane owns it).
