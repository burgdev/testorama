# CI feedback: post check runs / pipeline status from testrun verdicts

## Why

User-approved gap #4: close the "block the merge" loop — a run's
verdict (incl. unstable + known/new) posts back to the VCS: GitHub
check runs, GitLab pipeline statuses. The tracker plane already speaks
GitHub/Jira; this adds the VCS commit-status surface.

## What changes

- Commit association: runs carry the commit (executor.buildOrder
  pattern; env-file expansion of GIT_SHA etc. — upload already supports
  {KEY} refs; add git_sha/git_branch/git_repo as conventionally-read
  env/executor fields, stored on the run — labels/props today, promote
  to first-class run fields).
- Posters: GitHub Checks API (check run w/ verdict→conclusion mapping:
  passed→success, unstable→neutral/known-fails annotation, failed→
  failure; summary carries counters + deep link to the run view) and
  GitLab commit status; posters ride the tracker plane's client/pacing/
  webhooks infra — new lane on that plane, not a copy.
- Mapping policy per project: which verdicts block (default: failed
  blocks; unstable configured); manual "post now" action; audit.
- PLAUSIBLE AS PLUGIN LATER: posters are event-reactors — if the
  plugin event hook (add-notifications) lands first, implement as a
  first-party plugin instead of tracker-plane lane. Landing order
  decides; spec both ways, prefer plugin.

## Impact

- Zones: tracker plane + run model (commit fields, migration) or plugin
  (if notifications wave lands first). CI docs.
