# Case descriptions, label promotion, and tagged revisions

## Why (the owner, 2026-11-21, verbatim)

"We should also add description to the test cases, not sure how to
handle it, just from the last run? Should we have test case versions?
How to handle this? Is there a version for this somewhere in the
allure report? Or just each change increases the version
automatically? Or based on a label (defined in property?) Some
property should also be added to the test case (labels), defined in
the settings as well, does not make sense to take everything since
because some change all the time .. I like the version idea based on
a label, and if not version label is defined use each edit, or even
combine it, version label adds just a 'tag' to the edit .."

## The format facts (verified)

The Allure result JSON carries description/descriptionHtml PER
RESULT; there is NO version concept in the report format. Versions
are ours to define.

## What Changes

1. THE DESCRIPTION: cases.description TEXT, auto-synced from the
   last result's description while UNEDITED; a manual edit pins it
   (later results stop overwriting; "reset to latest" un-pins).
   Stored as markdown (the fix-case-view renderer owns display).
2. THE REVISIONS: case_revisions (id crev_ per the ULID law, case_id,
   author, at, kind: description|labels|pin, the new value, the
   version tag) — every edit appends; plain auto-increment by
   default; the timeline surface rides the case view's Activity.
3. THE VERSION TAG (the owner's combine rule): settings
   cases.version_label (a property key; default empty). When set,
   each edit captures the case's CURRENT value of that label as the
   revision's tag (v7 - 2.4.1); the tag NEVER replaces the increment.
4. THE LABEL PROMOTION: settings cases.label_keys (the curated
   property keys promoting to case-level labels; defaults the stable
   Allure set: severity, epic, feature, story, owner); everything
   else stays result-level — the churny keys never touch the case.
   Both settings resolve on the planes (project > global).
5. THE GO SEAM: the columns + the revision table + the sync rule
   (last-result description while unedited) in the case layer; the
   settings; the OpenAPI.

## Capabilities

web-ui-shell: cases carry a markdown description synced-from-last-
result-until-edited, curated labels, and tagged revision history.
