## ADDED Requirements

### Requirement: Registered sidecar plugins
Plugins SHALL register via manifest and receive events as at-least-once webhooks with
retries and a dead-letter queue with redelivery.

#### Scenario: Plugin down during event
- **WHEN** a registered plugin is unreachable when an event fires
- **THEN** delivery retries with backoff and lands in the DLQ; the test run flow is unaffected

### Requirement: Sync transforms with backpressure
Transform hooks SHALL run inline under a shared per-batch budget; exceeding it moves the
batch to the async worker; fail policy is per plugin.

#### Scenario: Slow transform
- **WHEN** transforms exceed the batch budget
- **THEN** ingest returns 202 and the batch completes via the worker without data loss
