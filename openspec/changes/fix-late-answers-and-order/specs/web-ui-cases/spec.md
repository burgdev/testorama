## ADDED Requirements

### Requirement: The case page names a run's latest attempt by one rule
The case page SHALL pick a run's latest attempt by the start-time rule,
the rule its strip already uses: the attempt with the greatest start time,
ties by the greater sequence; the wire's order SHALL never decide it. The
header's status fallback, its title and identity fallbacks, and the defect
line's target (the case's newest failed or broken attempt by the same
rule, the newest testrun first) SHALL all follow it, so the header, the
defect line and the rows cannot disagree about a run.

#### Scenario: The wire answers the older attempt first
- **WHEN** a run's two attempts both failed, a defect sits on the newer
  one, and the history arrives with the older attempt first
- **THEN** the header's chip is the newer attempt's status, the defect
  line names the newer attempt's defect and its testrun, and its verb
  targets the newer attempt's result, never "No defect linked yet"; any
  of the readers taking the wire's first row reds the pin

#### Scenario: The case's own read failed
- **WHEN** the case's read fails and the history arrives with the older
  attempt first
- **THEN** the title and the identity fall back to the newer attempt's
  name; the first row taken reds the pin
