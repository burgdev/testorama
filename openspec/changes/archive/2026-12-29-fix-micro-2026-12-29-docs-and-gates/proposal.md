# Proposal: fix-micro-2026-12-29-docs-and-gates

A13's micro of Dec 29: comment, doc, citation and config fixes, and the
gate cures queued beside them, in one change. One spec-as-list, one lane,
one reading review, one landing. No product logic and no migration; the
only line under `web/src` is a comment, so no UI review is owed (A18).

## 1. The journey helper names a function that is gone

Source: the code review of `refine-shell-and-tables` lot 1, Q1.
`enterProject`'s comment (`web/tests/journey/helpers.ts`) names
`settingsProject`; the chain is `useShellProject`. The review's exact text.

## 2. The expanded rail is not right-anchored

Source: QUEUE, Dec 28 05:40 and 06:15. The icons stand on the left since
2026-11-10. `NavBadge.vue`'s comment and the header of
`navRailOwnerRound.spec.ts` follow. `web-ui-shell`, "The nav rail's
expanded layout", is MODIFIED with the words the shell-and-tables spec fix
round wrote, taken whole from that change's delta: its archive applies the
same block again.

## 3. A server's pid is the listening pid

Source: QUEUE, Dec 26. `lane-worker`'s sentence still said `$!`; under
`setsid` the forked pid may not be the server's.

## 4. The vocabulary gate reads a lane's new files

Source: QUEUE, Dec 27. `check-vocabulary.sh` walks the tracked files and
the untracked ones git does not ignore.

## 5. A just-bound socket is not a stranger

Source: QUEUE, Dec 28 21:10. `wait-own-server.sh` reads a listener that
names no pid again for up to two seconds; a listener that names another
pid is still refused at once.

## 6. The docs workflows run with the docs

Source: the owner, Dec 25 11:30: "you can stop docosurus, until I tell you
to start again"; Dec 26 10:30: "Demo and docu does not need to run when I
am not testing it". `docs` and `docs-screenshots` run on a push to `main`
that changes a page under `docs-site/`, and on a manual dispatch. The
capture leaves out `docs-site/static/screenshots/`, its own output, or a
landed refresh would start the next capture. `DEVELOPMENT.md`, the docs
index and the two standing requirements say so.

What it costs: a change to the CLI help or the API spec alone reaches the
site with the next docs page, and a web change alone takes no new
screenshots. Each is one dispatch away. The docs build stays checked on every
other push: the `ci` workflow's `ci checks` job runs the strict docs build
(`just _ci-checks`) on every push but the ledger alone, and a page under
`docs-site/` still starts the `docs` workflow, whose run a docs change names
as its evidence. This change touches `docs-site/`,
so its own landing starts both.

## 7. A20 is written down

Source: the owner's ruling of Dec 25 (decision 1); the law's text is the
process review's. `AGENTS.md` gains A20 and hard rule 2 names its
exception. The trial: five changes had landed under it by Dec 26
(`fix-pass-rate-rounding`, the p6 and type-check micros,
`fix-result-a11y`, `fix-umami-auto-track`), each with a SPEC VERDICT of
APPROVED-WITH-FOLDS. WHICH FIVE COUNT IS NOT CERTAIN: two are micros and
`fix-umami-auto-track` had eleven files by the master's ruling. Later
changes used the class too (`fix-report-tree-arrival`, `upgrade-vue-tsc`,
`fix-version-label-scope-view`, the fast lane's two). No ledger entry ends
or extends the trial: that ruling is the owner's.

## 8. A stop gets its 60 s on Kubernetes

Source: the owner's ruling of Dec 25 (decision 9). The upgrade page's `-t
60` landed with `fix-micro-2026-12-25`. The chart's Deployment and the
Kubernetes page's manifest set `terminationGracePeriodSeconds: 60`; the
chart's version moves to 0.1.1. No standing words change.

## 9. The older micro items

- The pipes into `grep -q` (`check-org-scope.sh`, `verify-release.sh`,
  `ci/helm-chart.sh`) become here-strings. One finding differs from the
  ruling: the view filter reads its statement while it is still one encoded
  line, so it could not skip a view. The real misses were the marker and
  predicate reads, which refused a statement that carried its answer.
- `web/pnpm-workspace.yaml` sets `verifyDepsBeforeRun: false`. Probed on
  10.28.2: with `install`, `pnpm exec` installs; with `false`, it does not.
- One words-spec find, the docs one: the retention page no longer says
  `0` keeps a tier forever. The second is DROPPED to the settings lot 1's
  fix round: `projects-settings.md` is that lot's zone and its diff
  rewrites the same bullet; the sentence lands there, under **Reports**:
  "A custom hierarchy's levels are labels: a result missing a mid-level
  key attaches to its nearest known ancestor."
- The visual gate's key views are no longer serial.

DROPPED to the queue: the account tooltip's "Bearer credential … (Settings
manages keys)". It is product copy a reader sees, so it owes a UI review
and is not A13's class.
