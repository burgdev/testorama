# Concepts

The vocabulary Testorama uses everywhere: API paths, UI, CLI, docs. Eight
terms, one diagram.

```mermaid
flowchart LR
    subgraph tenancy[ ]
        org[Organization]
        proj[Project]
        vp[Virtual project]
    end
    run[Test run]
    res[Result]
    case[Test case]
    def[Defect]
    sig[Signature]

    org --> proj
    vp -. groups .-> proj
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

## Virtual project

An admin-defined group of projects, for reading several repos as one
product: one run list, one case space, cross-project compare. Projects
keep their own data; a virtual project is a lens, not a move.

## Test run

One execution of a suite: tonight's nightly, PR #42's job, your local
`testo run`. Its identity is the project plus an external ref (the CI
job and build order by default). Lifecycle: `live` while results stream
in, `finished` when the run ends (verdict frozen), `closed` once late
uploads are refused. The verdict (`passed`, `unstable`, `failed`) is
derived from the counters and defect links.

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

## Signature

The fingerprint that recognizes a failure: message and trace
normalized into match rules. Signatures turn re-triage into a
suggestion queue (`this looks like defect X`), stop known failures from
polluting new-failure counts, and are editable when the fingerprint
drifts.
