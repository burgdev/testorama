# Proposal: fix-micro-2026-12-30-docs

A13's micro of Dec 30: comment, doc, citation and tick fixes, and the
process texts two owner rulings left behind, in one change. One lane, one
reading review (the spec and the code in one record), one landing. No
product logic, no migration and no file under `web/src`: the one web file
is a journey helper's comment and its message string, so no UI review is
owed (A18: the diff under `web/src` is empty).

## 1. `.gitleaks.toml`'s header names a state that is gone

Source: the brief, the queue's line of Dec 30. The header said "No
allowlist entries yet" above nine entries. It now says the initial
full-history scan was clean and the entries below were added since, and
its template takes the file's real shape: a reason line and an exact-path
line inside a `[[allowlists]]` block's `paths`. The parsed TOML is the
document it was.

## 2. `apply_seed` is not atomic

Source: the code review of `incremental-landing-type-check`, its Queue
line. Four comment lines in `scripts/web-types-seed.sh` name the window:
a stale record is removed only after the caches moved in, so a clone that
held a record and no caches and is killed between the two stands with the
new caches under the old record; the train's forced check covers it, and
the cure is to remove the record before the loop. No command moves.

## 3. `enterProject`'s comment: done on `main`

Source: the code review of `refine-shell-and-tables` lot 1, Q1. The
comment in `web/tests/journey/helpers.ts` named `settingsProject`;
`365427f9` (the Dec 29 docs-and-gates micro) carried the exact patch
before this lane opened. Nothing is owed here.

## 4. `filterAtRest`: the comment and the message, re-reasoned together

Source: the queue's line of Dec 30 17:50 and C1 of the
`fix-registry-key-race` code review; a like item in a file the brief
names, batched here (A16). The helper's comment gave the product's need
as the reason for the wait; since `fix-registry-key-race` the wait is the
journey's own discipline (`journey-battery`, "A letter after a Tab walk
waits for the letters to be live"). The comment takes the requirement's
words and the message C1's exact text. The assertion does not move.

## 5. The four workflows' stale count

Source: the brief, the queue's line of Dec 30. The `paths-ignore` comment
in `ci.yaml`, `docker.yml`, `dogfood.yml` and `security.yml` said "five
main-tracking workflows"; the count is gone and the sentence names the
workflows by what they track. Each file parsed as YAML is the document it
was; actionlint answers nothing.

## 6. Three archived changes' unticked tasks

Source: the brief, the queue's line of Dec 30. In
`fix-attachment-read-failure-distinction` the tasks 7.1 to 7.6 and 8.1 to
8.3, in `fix-ci-split-release-tail` the task 3.6 and in
`fix-notice-state-keyboard-shield` the task 4.4 were unticked though
their work is in the tree, in the review's logs or in CI's runs on the
landed commits. Each tick carries an EVIDENCE line that names what stands
in (a gate the lane never ran is read from CI's job of the same recipe on
the landed commit). 8.3 stays unticked with its reason: its handoff was
never written and no document carries its whole list.

## 7. The process texts behind the owner's rulings

Source: the owner's rulings of Dec 24 (speed) and Dec 28 (one build per
lot). `lane-master`: a landing may push over a running battery and the
ledger-only push still waits; the same skill's two sentences that said
the old law (a reviewer bundles only; none cancelled) follow. `AGENTS.md`'s
A9 and the `lane-code-reviewer` skill: one build per lot, the reviewer
reads (the skill's server bullet names the granted probe). The like lines
in the other lane skills, `DEVELOPMENT.md` and `ci-release`'s type-check
requirement are the next docs micro's.

## 8. `web/STYLEGUIDE.md` and `DEVELOPMENT.md`: nothing owed

Source: the queue's lines of Dec 26 and Dec 29. Each names a line that
now reads true, a product question for the owner, or a file another
change holds; the code and test items stay out.

NOT TAKEN: the queue's N3 of Dec 30 (`docs-site/docs/developers/api.md`
on dated versions), its wording the owner's; `scripts/check-design-zones.sh`
red on `main` (13 orphaned `web/src` files, none this change's).
