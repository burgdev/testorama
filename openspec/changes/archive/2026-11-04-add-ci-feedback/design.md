# Design — add-ci-feedback

## D1 — Plugin-first (the proposal's preferred landing)

The proposal spec'd the posters both ways: a tracker-plane lane
(client/pacing/webhooks infra) OR a first-party plugin "if the plugin
event hook (add-notifications) lands first … prefer plugin". The
plugin hook landed (the email channel + defect-automation precedents),
so the plugin path is taken. Consequences, decided:

- **ZERO core footprint.** No migration, no run-model change, no
  shared-file edits. `plugin/manifest.go`'s closed subscription set
  already contains every type the plugin needs (`testrun.finished`,
  `gate.outcome` + the wildcard-safety set) — diffed, untouched.
- **Commit association stays conventional.** The proposal's
  first-class `git_sha/git_branch/git_repo` run columns are core-plane
  work (migrations, executor parsing, CLI env derivation) that does
  not ride this lane; the plugin reads the same conventions from the
  run's PROPERTIES (`environment.properties` — today's surface):
  sha keys `git_sha/GIT_SHA/GITHUB_SHA/CI_COMMIT_SHA`, GitHub repo
  `git_repo/GIT_REPO/GITHUB_REPOSITORY` (owner/name), GitLab project
  `gitlab_project/GITLAB_PROJECT/CI_PROJECT_PATH`. The promotion to
  first-class fields is a declared follow-up for a core lane; nothing
  here blocks or anticipates its shapes.

## D2 — Which CI systems ride this change

The proposal names exactly two posters: **GitHub Checks API** (check
run w/ verdict→conclusion mapping and annotations) and **GitLab
commit status**. Both ride. Nothing else does — no generic
status-API abstraction, no Jenkins/BUILDkite/Bitbucket adapters
(the proposal's "posters" list is closed; a generic adapter surface
is a future change's decision if ever asked for).

GitHub is the annotation-bearing surface (the block-the-merge story);
GitLab commit statuses have no annotation concept, so the violation
count rides the description. Both posters arm independently by
credential (`github_token` / `gitlab_token`; at least one required).

## D3 — The mapping law (the proposal's, verbatim)

| Presented verdict | GitHub | GitLab |
| --- | --- | --- |
| passed | success | success |
| unstable | neutral (default) / success / failure — the "unstable configured" policy, global + per-project | success (description discloses known fails); failure policy → failed |
| failed | failure | failed |
| "" (defensive totality) | queued | pending |

Violated gate rules → one check-run annotation each, anchored at
`testorama/gate-policy` line = rule index + 1 (the honest anchor: a
gate violation has no source location; the "file" IS the policy).
Level: `failure` when the check conclusion failed, `warning` when the
gate was report-only. The summary carries counters + gate outcome +
deep link; every truncation (the event's 100-entry detail cap, the
Checks API's 50-annotation cap) is disclosed in the summary. A
downgraded run (core's opt-in) presents `failed` in the finish
payload and maps to `failure` — the block decision stays core's; the
plugin renders it. Pending is pinned by tests as the reserved row (no
start event rides this change; the mapping is total so a future
`testrun.started` needs no semantic change).

The plugin posts from the EVENT payload (verdict/counters/gate — the
frozen finish snapshot) and reads run DETAIL only for the properties,
finishedAt, ref and title; per the project-scope law it never consults
another project's data.

## D4 — Report-only, always: structural, not conventional

The dedicated key carries exactly `testruns:read` — the plugin has no
write scope to misuse, so "a failing CI post never mutates the run"
is enforced by the API's scope model, not by discipline. The mapping
target resolution is validate-then-settle: an unpostable target (no
repo, no sha, malformed shapes — only full 40/64-hex shas pass) is a
recorded no-op/refusal detail, never a run mutation and never a
guess. A per-project `github_repo`/`gitlab_project` override pins the
target and wins over run properties — the lock against a hostile run
property steering the token at an arbitrary repo (run props feed only
the PATH of an operator-configured API host; never the host).

## D5 — Idempotency: three layers, the probe is the law

At-least-once delivery with a short host per-call timeout (5s
default) rules out in-delivery retry loops: **the router IS the retry
engine** — one CI attempt per delivery, a transport-class failure
(5xx/429/net, plus GitHub's rate-limited 403 reclassified transport)
answers as a protocol error and the cursor holds; each redelivery is
one more attempt. Idempotency is layered: event-id ring (dedupe) →
per-(run, target) evidence (settle memory) → an EXISTENCE PROBE
against the CI API (check runs matched by
`external_id = testorama:<runId>`; GitLab statuses matched by name) —
so a replay, even across a crash between post and state save, never
double-posts. State is one atomic JSON file (0600, temp+sync+rename);
losing it only forgets the shortcut.

## D6 — The honest give-up (and terminal refusals)

`max_transport_attempts` (default 5, per run+target) bounds the retry
budget. On the delivery after the budget is spent, the target settles
`gave-up` and the delivery answers as a TERMINAL refusal — the router
audits it as failed, the cursor advances, the lane never blocks on a
dead CI. Terminal CI refusals (401/403 bad token, 404 unknown repo or
sha, 422 shape) refuse at once — no retry storm. Both land in the
notify audit plane (`notify.refused`/`notify.failed`) + the plugin's
error log; replays after any settle are no-ops. The proposal's
"manual post-now action" is deferred: it needs a core admin-plane
action (out of this lane's zone); the give-up audit row is the
operator signal until then.

## D7 — Event surface: finished only, wildcard-safe manifest

The trigger is `testrun.finished` — it carries the final verdict, the
counters and the gate block in one payload. `gate.outcome` fires for
the same finish (before it, same transaction); posting on both would
double-post every gated run, so the plugin subscribes it (and the
defect/schedule types) for wildcard-subscription safety — the
manifest covers every routable type; the router refuses routed types
a channel doesn't subscribe — and acknowledges-and-ignores them.
