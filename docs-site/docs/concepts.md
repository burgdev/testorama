# Concepts

The vocabulary Testorama uses everywhere: API paths, UI, CLI, docs.
One diagram, then each term in a short section.

```mermaid
flowchart LR
    subgraph tenancy[ ]
        org[Organization]
        space[Space]
        proj[Project]
        vp[Virtual project]
    end
    run[Test run]
    res[Result]
    case[Test case]
    def[Defect]
    sig[Signature]

    org --> proj
    space -. groups .-> proj
    vp -. views .-> proj
    proj --> run
    run --> res
    res --> case
    def -. links .-> case
    def -. matched by .-> sig
```

## Organization

The tenancy unit. A Testorama server hosts one or many organizations;
every user, group and project belongs to one. Multi-org servers route by
URL (subdomain, path, or a fixed single org). A single-org setup never
sees the word.

## Project

The top namespace for test results, usually one repo or product. The
first upload auto-provisions it (`-p demo` on the CLI), and every
testrun, testcase and defect is scoped to its project.

## Space

A single-level container that groups projects: navigation, bulk role
grants, and shared settings defaults. A project belongs to exactly
one space (the default `general` space holds ungrouped projects).
Admins create spaces and assign projects to them; members just see
the grouping. See [Spaces and virtual projects](guides/spaces.md).

## Virtual project

An admin-defined group of projects, for reading several repos as one
product: one run list, one case space, cross-project compare. Projects
keep their own data; a virtual project is a lens, not a move.

## Test run

One execution of a suite: tonight's nightly, PR #42's job, your local
`testo run`. Its identity is the project plus an external ref (the CI
job and build order by default). Lifecycle: `live` while results stream
in, `finished` when the run ends, `closed` once late uploads are
refused.

The **verdict** is the run's overall outcome: `passed`, `failed`, or
`unstable` (every failure links to an open defect). It is derived from
the counters and defect links at finish, and it is what quality gates
act on.

## Milestone

A named checkpoint that runs group into: a sprint, a release. Each
milestone carries its runs, a readiness census (how many of its cases
pass right now), and open/frozen state. See
[Test runs](guides/testruns.md#milestones).

## Result

One attempt of one test in one run: status `passed` / `failed` /
`broken` / `skipped` / `unknown`, timings, steps, labels, attachments
(screenshots, traces, logs; content-addressed and deduplicated).
Retries of the same case in one run chain together; when their statuses
disagree the case is flagged `flaky` for that run.

## Test case

The stable entity across runs: "login works", not "login works in
tonight's nightly". Results attach to it by a stable key chain
(the `ALLURE_ID`/`testCaseId` label, then `historyId`, then a hash of
the full name), which is what makes history, flaky rates and case pages
possible. Run counters count cases, not raw results.

## Defect

The triage entity: a known failure linked to test cases, with a state
(`new` → `known` → `fixed` → `verified`, plus `invalid`), tracker
issues, and scopes. Defects drive the verdict: a run whose failures all
link to open defects is `unstable`, not `failed`, and a defect resolves
itself when its cases go green again.

Before a failure becomes a defect it is a **suggestion**: an unreviewed
group the signature engine could not fully match. Confirming a
suggestion creates (or extends) a defect; dismissing drops it. And a
**mute** stops a case's failures from counting as new failures, with a
reason and optional expiry, until the case is unmuted or the linked
defect resolves. See [Defects](guides/defects.md).

## Signature

The fingerprint that recognizes a failure: message and trace
normalized into match rules. Signatures turn re-triage into a
suggestion queue (`this looks like defect X`), stop known failures from
polluting new-failure counts, and are editable when the fingerprint
drifts.
