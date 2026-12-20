# web-ui-settings Specification (delta)

## ADDED Requirements

### Requirement: The settings sections' failed loads read their failure by kind
The settings sections' failed loads SHALL read their failure by kind:
the detection policy form's read (`DetectionPolicyForm`) and the
detectors registry's listing (`DetectorsSection`) SHALL derive their
error state's copy from the failure kind through the one shape the
design-system spec states, under the operations "Detection policy
unavailable" and "Detectors unavailable". A 503 that carries its own
guidance SHALL read "server error (503)" in the title and keep the
guidance as the hint (the unwired resolver's answer,
`detection_policy_unavailable`, keeps its own guidance). A 401 or 403
SHALL keep the reachability hint with the scope's name in the title. The
candidates read's inline line (the checklist's "could not be loaded"
issue) is not this rung and SHALL stay as it is.

#### Scenario: The detection policy's 503
- **WHEN** the policy read answers 503 `detection_policy_unavailable`
  with its own guidance and no correlation id
- **THEN** the form's error state reads "Detection policy unavailable:
  server error (503)" and the hint is the server's guidance, verbatim;
  with the server's message kept in the title or the guidance dropped
  the pin fails

#### Scenario: The detectors registry's 403
- **WHEN** the listing answers 403 naming the missing scope
- **THEN** the section reads "Detectors unavailable: <the scope's
  message>" with the reachability hint, and a Retry that reloads; under
  a 500 the id line and the quote hint render
