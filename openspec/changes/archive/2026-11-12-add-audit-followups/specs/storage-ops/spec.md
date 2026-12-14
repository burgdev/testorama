# storage-ops spec delta: job run observability rows (add-audit-followups)

## ADDED Requirements

### Requirement: Job run observability rows

Every executed jobs-registry run SHALL writes one job.finished event_outbox
row (windowed, metrics-fed); the job.run audit_log row is written for
every FAILED run and every doing-work OK run, and MAY be suppressed
for an OK run the job itself declares a quiet no-op (Job.QuietWhen —
e.g. the 30 s schedule.tick pass with due=0 and fired=0). A suppressed
row never suppresses the event. The audit-prune job (hourly, retention
default 180 d) bounds the audit_log table for everything that remains.

#### Scenario: The no-op scheduler pass is quiet

- **WHEN** schedule.tick runs with nothing due and nothing fired
- **THEN** no job.run audit row is written for the pass while its
  job.finished event still lands

#### Scenario: Failures always audit

- **WHEN** a job fails, even in the shape its QuietWhen would match
- **THEN** its job.run audit row is written with the error payload
