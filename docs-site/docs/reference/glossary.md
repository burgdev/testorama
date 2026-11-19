# Glossary

The Testorama vocabulary in one place, alphabetically. Each term
links to the page that covers it in depth; the shape of the whole
model is [Concepts](../concepts.md).

## The core model

| Term | Meaning |
| --- | --- |
| [Test run](../concepts.md#test-run) | One execution of a suite: tonight's nightly, PR #42's job, your local `testo run`. Identified by the project plus its external ref. |
| [Result](../concepts.md#result) | One attempt of one test in one run: status, timings, steps, attachments. |
| [Test case](../concepts.md#test-case) | The stable entity across runs ("login works", not "login works tonight"). Results attach to it; history, flaky rates and case pages live here. |
| [Defect](../concepts.md#defect) | The triage entity: a known failure linked to test cases, with a state machine and tracker links. |
| [Signature](../concepts.md#signature) | The fingerprint that recognizes a failure (message and trace, normalized), so the same failure triages once. |

## Runs and their states

| Term | Meaning |
| --- | --- |
| External ref | The run's name from the outside world: `(job, build)` from CI by default, like `ci-tests#42`. Keys idempotency: same ref, same run. |
| Lifecycle | `live` while results stream in, `finished` when the run ends, `closed` once late uploads are refused. |
| Verdict | The run's overall outcome: `passed`, `unstable` (every failure links to an open defect), or `failed`. |
| Flaky | A case whose attempts within one run disagreed (a fail and a pass): the attempts collapse into one case flagged flaky. |
| Retry | A repeated attempt of the same case in the same run; attempts chain in order. |
| Milestone | A named checkpoint runs group into (a sprint, a release), with a readiness census of its cases. See [Test runs](../guides/testruns.md#milestones). |
| Quality gate | A per-project rule list evaluated when a run finishes; can fail a run that passed its tests. See [Quality gates](../guides/quality-gates.md). |

## Triage

| Term | Meaning |
| --- | --- |
| [Suggestion](../guides/defects.md#the-triage-queue) | An unreviewed failure group the signature engine could not fully match; confirm it to create (or extend) a defect, or dismiss it. |
| [Mute](../guides/defects.md#mutes) | A case's failures stopped counting as new failures, with a reason and optional expiry. Defect-driven mutes lift when the defect resolves. |
| Known failure | A failure linked to an open defect. Runs whose failures are all known report `unstable`, not `failed`. |
| Resolution policy | How a fixed defect becomes verified: N green runs (default), a quiet window, or a human. See [Defects](../guides/defects.md#resolution-how-a-defect-closes). |

## Organization and access

| Term | Meaning |
| --- | --- |
| [Organization](../concepts.md#organization) | The tenancy unit: every user, group and project belongs to one. |
| [Project](../concepts.md#project) | The namespace for test results, usually one repo or product. The first upload creates it. |
| [Space](../concepts.md#space) | A single-level container grouping projects for navigation and shared defaults. |
| [Virtual project](../concepts.md#virtual-project) | A read-only combined view over several projects. |
| API key | A named credential for machines (CI, agents) with explicit scopes, minted by an admin. See [Set up for your team](../self-hosting/set-up-for-your-team.md). |
| Scope | One `resource:action` grant a key or token carries, like `results:write`. |
| Personal access token | A per-user key a user mints for themselves, capped at their own permissions. |

## Ingest

| Term | Meaning |
| --- | --- |
| Allure results | The directory format the Allure adapters emit (`*-result.json` plus attachments); the main thing Testorama reads. See [Result formats](formats.md). |
| Attachment | A file riding a result or run (screenshot, log, trace), stored once per content. |
| Batch | One upload request: a zip, multipart, or JSON; the unit of idempotent ingest. |
| Quarantine | Where unparsable or rejected files go, with a receipt; nothing is silently dropped. |
| [Live upload](../send-results/index.md#live-runs-and-finish) | Results streaming up while the suite runs (`testo run`, `watch`, `?live=1`). |
