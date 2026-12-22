# ci-release Specification (delta)

## ADDED Requirements

### Requirement: The release step is written where the release is cut from
The hand-bumped `appVersion` SHALL be stated in the handbook's release
recipe and in the lane-master skill's release checklist — the two places a
cut is read from — in its place in the order: BEFORE the cut. (The step is
the Helm chart requirement's, "The Helm chart is one library-free chart
whose defaults are the Kubernetes page": the tag set by hand in the commit
ahead of the cut, verified by `tag-guard`.) `DEVELOPMENT.md`'s "Cutting a
release" section SHALL say that `deploy/helm/testorama/Chart.yaml`'s
`appVersion` names the tag, bumped by hand in the commit ahead of the cut,
and that the release guard (`tag-guard`) refuses the tag otherwise, before
any other job spends a minute; `.agents/skills/lane-master/SKILL.md` SHALL
carry a short release checklist section with the same line. Both SHALL be
prose: no recipe, no workflow and no lane law changes with them.

#### Scenario: A cut is read from the handbook or the skill
- **WHEN** a maintainer reads `DEVELOPMENT.md`'s "Cutting a release"
  section, or the master reads the lane-master skill's release checklist
- **THEN** both name the step — the chart's `appVersion` names the tag,
  bumped by hand in the commit ahead of the cut, and `tag-guard` refuses
  the tag otherwise before any other job spends a minute — and the step
  stands before the cut in each; the handbook's step, or the skill's
  section, removed fails the pin
