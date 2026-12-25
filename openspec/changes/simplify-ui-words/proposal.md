# Say what the reader needs, not how it works inside

## Why

The owner's order of Dec 25, verbatim: "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern." The review's findings UX26
to UX31 are about words. People who came for test results read about "distinct
blobs", "page_count*page_size", a "Bearer credential", milestones that ingest
"auto-materializes", and settings by their stored key.

Each sentence was read again in its source, and what it claims was checked in
the code. That check changed four of the cures (`design.md`, section 1):

- Two of the three Metrics hints are false today. Strict does not limit which
  keys are accepted.
- The storage total holds more than test attachments, so "Attachments" needs
  its tooltip to stay true.
- Naming a session from the browser and renaming it later does not exist. That
  is a feature, not a word.
- The key hint shown while the server is down needs a new branch in the code
  and thirteen spec files. It goes back to the queue with its words settled.

## What Changes

1. **Storage**: four plain figures (Attachments, Pinned, Database, Test
   results). The exact bytes and the method move to the tooltip.
2. **Sign in**: the sentence on tokens and keys is gone; a refused sign-in says
   "Login or password is wrong" and what else it can be.
3. **Keyboard help** lists only keys that do something.
4. **Test run cards** no longer say "explicit".
5. **Settings**: one line of help per setting on the General page; the stored
   key moves to the tooltip everywhere; the Metrics hints become true.
6. **Milestones**: how a milestone appears by itself, in one sentence; "no case
   data" once per row.
7. **Keep forever**: the toast, the tooltips and the confirmation say "cleanup",
   not "retention sweep" or "ladder".
8. **Test case**: "User id", "Comment", "Attach" in sentence case.

No new control, token, route or dependency. No API, server or CLI change.

## Capabilities

- `storage`: MODIFIED "Usage snapshots and the storage analytics read" (how the
  access grace reads on the page).
- `web-ui-shell`: five ADDED requirements.
- `web-ui-settings`: one ADDED requirement.
- `web-ui-reports`: MODIFIED "Keep forever in the report's actions menu" (its
  dialog and toast name the cleanup, not the ladder); one ADDED requirement.

## Impact

The table needs 28 files counting tests, more than the ten the brief allows, so
the change is implemented in three lots by surface, each at most ten files and
each with its own review: 8, 10 and 10 (`design.md`, section 5). Lot 3 waits for
`improve-run-view`, which owns `TestRunReportView.vue` now. The deltas are
applied when the last lot has landed.

## Not in this change

`design.md`, section 6, lists what goes back to the queue and why.
