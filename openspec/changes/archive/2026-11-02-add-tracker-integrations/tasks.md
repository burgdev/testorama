# Tasks

## 1. Definitions & layering

- [x] 1.1 Tracker definitions: trackers.yaml locked layer + API-managed
      rows, layered like links.yaml (origin:file wins; 409 on PUT/DELETE
      of locked names); strict validation (types, templates, state maps,
      knob caps)
- [x] 1.2 Secrets server-held only: token / webhook_secret in the file
      layer or TESTORAMA_TRACKER_<NAME>_TOKEN / _WEBHOOK_SECRET (env
      wins); API PUT refuses secret fields (400); listings show has-flags

## 2. Outbound (defect → tracker)

- [x] 2.1 GitHub Issues + Jira REST clients via net/http: create /
      comment / close (Jira transitions matched by name), per-call
      timeout + per-tracker rate pacing, bounded responses, visible
      CallError status
- [x] 2.2 Issue bodies rendered through the shared template engine
      ({defect.*}/{testrun.*}/{var.*}, text mode), defect marker appended
      when absent; title/body/comment templates per tracker + defaults;
      preview endpoint
- [x] 2.3 Create-on-transition (defect → open state, default known) and
      comment/close on transition, driven by an event_outbox tailer with
      its own cursor; async queue, idempotent create, event-id-deduped
      comment/close, retry with backoff, stale-running requeue
- [x] 2.4 Link-back: issue URL + key + state on the defect's issues
      endpoint; manual file-on-demand (202 + job)

## 3. Inbound (tracker → defect)

- [x] 3.1 Webhook mount POST /api/v1/trackers/{name}/webhook: HMAC-SHA256
      (X-Hub-Signature-256) verified in constant time; 401 without/invalid
      secret; replay dedupe on (tracker, event id)
- [x] 3.2 GitHub issues/issue_comment + Jira issue_updated/comment
      payloads; mapping table + marker adoption for human-filed issues;
      comment → defect note (triage row + defect.updated event), issue
      state → defect state via state_map (machine-respecting, illegal
      hops noted)

## 4. Surface, state, docs

- [x] 4.1 Scopes: tracker:read | tracker:write (project plane; read:*
      covers reads), config:read/write (definition plane), webhook public
      to the key middleware (signature is the auth)
- [x] 4.2 Audit rows: trackers.set / trackers.delete /
      tracker.issue.create / tracker.job.failed / webhook transitions
- [x] 4.3 State snapshots: trackers + tracker_issues sections (serialize,
      cheap fingerprint, import with referent skips)
- [x] 4.4 OpenAPI routes + schemas (golden regenerated); auth route-table
      parity; docs/how-to/trackers.md + nav

## 5. Tests & review

- [x] 5.1 Unit: def parsing/layering/redaction, clients against stub
      GitHub/Jira (auth, pacing, timeout, error status), webhook
      signature/parsing/marker, plane round-trip (create → comment →
      close → replay → failure visibility → recovery)
- [x] 5.2 E2E (httptest stub trackers): failure → suggestion → confirm →
      issue created with marker + templates → link-back visible → webhook
      comment/close → replay refusal → locked-name 409s → scope
      enforcement → outage never breaks triage; snapshot section
      round-trip
- [x] 5.3 Dual review, fix, commit (pending — lane boundary: no commit
      per orchestrator instruction)
