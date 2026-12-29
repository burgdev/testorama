# Design: fix-micro-2026-12-29-docs-and-gates

## Gates that answer the same every run

- Vocabulary: `git ls-files --cached --others --exclude-standard`. The
  no-git walk is unchanged.
- The own-server wait: eight more reads at 0.25 s, only while no `pid=`
  shows. A named pid decides at once.
- A pipe into `grep -q` under `pipefail` can read a match as a miss: the
  three scripts ask with here-strings.

## Docs workflows

Path filters, no job conditions: GitHub then starts no run at all.
`docs-screenshots` excludes its refresh directory. The release workflow's
own docs job is untouched.

## Kubernetes

The grace is written in the template, not as a value: no new knob, so the
chart takes a patch version.

## Pins

| Cell | Named mutant |
|---|---|
| `TestVocabularyGateWalksUntrackedFiles` | no `--others`; no `--exclude-standard` |
| `TestWaitOwnServerReadsAPidlessListenerAgain` | no bound; a named stranger read again |
| `TestDocsShotsWorkflowPaths` | the old triggers |
| `TestHelmChartLetter` | no grace line |
| `TestOrgScopeLintReadsAStatementLargerThanAPipe` | a pipe back |
| `TestGateScriptsPipeNothingIntoQuietGrep` | a pipe back |
| `TestWebWorkspaceNeverInstallsBeforeARun` | the line gone |

The visual block has no cell: run with a dead base URL, the serial block
ran one view and skipped 17; now all 18 run.
