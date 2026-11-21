# web-ui-settings Specification

## ADDED Requirements

### Requirement: Detection policy resolves across the planes

The detection policy (primary, fallback, ordered suggest, per-
detector settings) SHALL resolve project > space > org > instance
> boot with inner-plane lists replacing outer ones, parse the
legacy spellings, validate against the detectors' schemas, and
trigger the bounded seed-facts job on type enables and generation
activations.

#### Scenario: The legacy spellings parse

- **WHEN** a stored policy carries match_type/plugin_types only
- **THEN** it parses into the detection_policy shape 1:1 (and
  mixing legacy and new keys in one layer is a 400)
