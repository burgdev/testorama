# Proposal: fix-micro-2026-12-07

<change type="fix-micro" scope="web, skills, specs">The daily micro of 2026-12-07</change>

## Why

THE OWNER'S WORDS (2026-12-07, verbatim): "Is docu up to date?" and "Fix
the gaps and do all the final changes needed .." THE MASTER'S ANSWER to the
first: the design docs, the styleguide and the user guides moved with every
landing; two gaps were found: the lane skills lack six lessons the day's
reviews taught, and a handful of small copy, fixture and baseline items
were queued by the full UI review (`_work/briefs/full-ui-review-2026-12-07.md`)
and by C4's code review. This change pays them in one landing (A13: one
spec-as-list, one lane, one review). DRAFTED BY THE MASTER at a time when no
provider could run a lane (Claude's window closed until 15:10, GLM's until
17:07): the micro's one review covers this list with the implementation.

## What changes

THE LANE SKILLS (`.agents/skills/lane-worker/SKILL.md`,
`lane-master/SKILL.md`, `lane-code-reviewer/SKILL.md`), six lessons as law
lines, each with the day's evidence named:

1. THE WEB GATES AT EVERY LANDING (lane-master, lane-worker, reviewer): a
   landing that touches `web/` runs `bash scripts/token-lint.sh` and the
   LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
   `reportTypeFloor.spec.ts`) in its committed-tree check, never only the
   change's own slice. Evidence: 2026-12-06, the token lint red on a
   comment for three hours after the dashboards' landing; the glyph law red
   after it until the band-row fix.
2. AN ITEM THAT OUTGROWS ITS BRIEF RETURNS (lane-worker): a lane whose item
   grows several times its brief's size, or turns from a comment, doc or
   config fix into product code, STOPS at the point of noticing and
   reports the count to the master; it never widens its scope on its own
   call. Evidence: 2026-12-07, the micro's item 14 (a handful became 75
   files inside a micro item).
3. A PRODUCT REFACTOR IS NEVER A MICRO ITEM (lane-master, lane-worker):
   A13's class is comment, doc, citation and config; a refactor opens as
   its own change with a spec reviewed before implementation and the code
   review at its tier. Evidence: the same.
4. A LANE KILLS ONLY ITS OWN (lane-worker, lane-master): a lane kills only
   processes whose `/proc/<pid>/cwd` lies under its own clone; the compile
   slot's wait is the slot's law, never a thing to free by killing; never
   a `pkill` by pattern outside its own clone, never a pid whose working
   directory it has not read. Evidence: 2026-12-07, a kill request denied:
   the pids were another lane's build.
5. THE ARCHIVE STAGES THE REMOVAL (lane-master): an archive stages with
   `git add -A openspec/changes/<name> openspec/changes/archive
   openspec/specs`, the change's directory removal included; the check:
   `ls openspec/changes | grep -v archive` names it no more. Evidence:
   2026-12-06, a change stood twice on the branch for fifteen minutes.
6. THE LENS'S STALE CLASSES (lane-worker, reviewer): a lens finding on a
   file the change did not touch, flagged before an edit that closed its
   cause, is read by a live probe (`lens_diagnostics`, `source=lsp`,
   path-scoped) and, if the server still publishes on a line whose import
   now reads a `.ts` module, retired by exact identity
   (`lens_diagnostic_mark`); a plain TypeScript server cannot see a Vue
   component's named exports, so TS 2614 on a `.vue` import is advisory
   (since the micro's item 14 no `.ts` reader of a `.vue` named export
   remains under `web/src`). Evidence: 2026-12-07, twelve lines on a spec
   file chased for an hour.

THE COPY ITEMS (the full UI review's list; each with its shot in the
review's record):

7. CPY-1 (VERBATIM-TRIVIAL, A8): `LabelKindRegistry.vue` lines 242 to 243
   show users the sentence "land when the kind-registry API carries a
   `valuePattern` field: flagged for the settings-backend lane.": cut it;
   the note keeps its first sentence. Law: notes say what to do, no
   internal process in the UI.
8. LOG-1, the sign-in page: the same instruction appears twice (a
   paragraph, then a lowercase hint): keep one; "auth mode none :" carries
   a stray space before the colon: remove it; the 503 in the console on
   load: read its source (the `/me` probe under auth none?) and either fix
   it here if one line or ROUTE it with its name.
9. STO-1's hyphen: the storage view prints "Pinned -" for an absent value
   where `EMPTY_VALUE` (`@/lib/format`) is the law: use it (the layout
   half stays in the later wave).
10. CMP-2's copy: the run-pair compare prints "load more pages" and
    "showing N of M pairs" in lowercase: sentence case ("Load more pages",
    "Showing N of M pairs"); the h1's size rides C1's Q1, not here.
11. Item 44: the styleguide's TorEntityIdCard note uses em dashes in its
    prose: rewrite the sentence without them.
12. Item 45: `/preferences/tokens` silently shows Appearance under auth
    none: a one-line note "Sign in to change the appearance." (or the
    page's own voice) where the section renders.

THE BASELINES (the master's hand, on the final tree):

13. The 12 desktop styleguide baselines from 2026-11-22 that drift under
    the pixel threshold (C4's code review, Q3: the drift is the tree's
    own, not the fit's): re-taken ONCE by the recipe (`journey-clean`, a
    fresh seed, update for the styleguide spec only), each read by eye
    against its section; any change the drift does not explain stops that
    image and goes to the ledger.

THE FIXTURE:

14. The styleguide's TorEntityId "Inside a navigating row" example renders
    nothing at any size: its router link throws "Missing required param
    spaceId" (the full UI review's N1): give the example's row a resolved
    route (a `to` object with the params it names, or a route without
    params), so the section renders; its 390 and desktop baselines move
    once with it (by the same re-take as item 13, or their own).

ROUTED, NOT HERE: PRODUCT.md's paragraph on the web dashboards (C2's docs
wave: that change owns the dashboards' docs); the shell spec's stale "Modal
containment" sentence (C3's delta on the same capability); TorMetaLine's
orphan separator at 390 (C1's design reverses that law); the h1 sizes (C1).

## Impact

Affected: `web/src/components/settings/LabelKindRegistry.vue`,
`web/src/views/LoginView.vue`, the storage view, `TestRunCompareView.vue`,
`web/src/views/styleguide/sections/TorEntityId.vue` and `TorEntityIdCard`
(the note), `PreferencesView.vue`, their spec files, the styleguide
baselines named, the three lane skills' law lines. Specs: `web-ui-settings`
(one scenario for item 12 on the preferences requirement that covers the
tokens section, ADDED or MODIFIED as the base reads; item 7's note under
the label-kind registry requirement: MODIFIED only if its text quotes the
sentence), `web-ui-shell` (the sign-in page's copy: MODIFIED if a
requirement quotes the doubled instruction), none for the skills (they are
not a capability).
