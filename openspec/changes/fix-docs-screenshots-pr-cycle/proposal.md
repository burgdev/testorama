## Why

The first live cycle of the capture workflow (`docs-screenshots.yml`, the
step "Open or update the one refresh pull request") found two defects in
the step's logic, whichever way the owner rules the repository setting
"Allow GitHub Actions to create and approve pull requests" (OFF today):

1. After a refresh merges, `gh pr view docs/screenshots-refresh` still finds
   the MERGED pull request by its branch, so the step edits it and the next
   capture's commit reaches no open pull request.
2. With none open and the setting forbidding creation, the create is
   refused (`GitHub Actions is not permitted to create or approve pull
   requests`) and the step fails the whole job after a green capture and a
   successful push.

## What changes

- The step looks for an OPEN pull request for the head only
  (`gh pr list --head docs/screenshots-refresh --state open`); one open is
  edited, none open is created.
- A create refused with the setting's message prints one grep-able line
  (`docs-shots: refresh pushed; the pull request is the master's to open (the
  setting forbids Actions to create it)`) and the step succeeds, so the
  check run follows the capture's outcome on the pushed head; any other
  create failure still fails the step.
- The verdict step's and the red annotation's head lookups read open pull
  requests only (the same defect class).
- `DEVELOPMENT.md`'s screenshot section gains one sentence on the cycle.
- The `docs` requirement "The captures are generated from the tree and
  committed as a refresh" is MODIFIED: its pull-request sentence is carried
  whole and gains the open-only rule and the refused-create branch. (The
  brief named `ci-release`; the sentence lives in `docs`.)

## Pins

Both in `cmd/devtool/docs_shots_test.go`: `TestDocsShotsPullRequestLookupsOpenOnly`
(static: `--state open` in the three steps, no `gh pr view` by branch, the
refusal match and the named line present) and
`TestDocsShotsPullRequestStepBranches` (the step's script as shipped run
under stub `gh`/`node`: open edits; merged-only creates; none + ok creates;
none + refused prints the line and exits 0; none + another failure fails).
Mutants M13–M17 are named in the test's header; each reds.
