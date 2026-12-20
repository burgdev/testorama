# web-ui-dashboards Specification (delta)

## ADDED Requirements

### Requirement: The metric history panel's failed load reads its failure by kind
`MetricHistoryPanel` SHALL derive its error state's copy from the failure
kind through the one shape the design-system spec states (it mounts on
the case view's Metrics tab and the case metrics route), under the
operation "Metrics unavailable": a 5xx reads "Metrics unavailable:
server error (<status>)" with the correlation id whole as sent and the
quote hint (today the panel shows the server's message with no hint at
all), a network failure and a 401 or 403 keep the reachability hint, a
4xx keeps its own message and guidance.

#### Scenario: The registry read fails
- **WHEN** the metrics registry answers 500 with the correlation
  sentence
- **THEN** the panel reads "Metrics unavailable: server error (500)",
  shows the id whole between the title and the hint, and the hint reads
  "Quote the correlation id when reporting this."; under a network
  failure the reachability hint renders, and under a 404 the server's
  own message; with the panel passing the raw message the pin fails
