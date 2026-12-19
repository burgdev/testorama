# web-ui-defects Specification (delta)

## ADDED Requirements

### Requirement: The defects surfaces' failed loads read their failure by kind
The defects surfaces' failed loads SHALL read their failure by kind: the
registry (`DefectsView`), the custom-patterns section's two states
(`CustomPatternsSection`: the list and the plugin switches) and the
result's defect-links list (`ResultDefectLinks`) SHALL derive their
error state's copy from the failure kind through the one shape the
design-system spec states, under the operations "Defects unavailable",
"Custom patterns unavailable", "Plugin switches unavailable" and
"Defect links unavailable". The registry's filter-parse 400 SHALL stay
inline in the filter bar as today (the filter's own verdict, never this
rung). The opt-in read's failure SHALL keep the thrown value through the
read's own catch (never its `.message`), so the switches' state shows
the id line under a 5xx too.

#### Scenario: A 500 on the registry
- **WHEN** a registry feed answers 500 with the correlation sentence
- **THEN** the page's error state reads "Defects unavailable: server
  error (500)" with the id line and the quote hint, no API key hint and
  no opaque sentence; under a network failure the reachability hint
  renders

#### Scenario: A 500 on the plugin switches
- **WHEN** the rules list answers rows and the opt-in read answers 500
  with the correlation sentence
- **THEN** the switches' state reads "Plugin switches unavailable:
  server error (500)" with the id line; with the read still flattening
  its error to a message the id line is missing and the pin fails

#### Scenario: A 404 on the defect links
- **WHEN** a result's defect-links read answers 404 with the server's
  message
- **THEN** the section reads "Defect links unavailable: <the server's
  message>" with the server's guidance and no reachability hint
