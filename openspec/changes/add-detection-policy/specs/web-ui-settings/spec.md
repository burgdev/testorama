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

#### Scenario: The chain resolves innermost-wins with
list-replaces

- **WHEN** a project's org plane spells a policy and its space
  and project planes spell others
- **THEN** scalar fields inherit field-wise innermost-wins while
  an inner plane's suggest/enabled list (and detectors map)
  REPLACES the outer plane's — never unions

#### Scenario: The active set defaults to top + bottom

- **WHEN** no plane spells enabled[] and the deploy config is unset
- **THEN** the active set is [top, bottom] (every registered type
  stays available; the case windows are opt-in entries of the same
  enabled[] list; an EMPTY list spells the default, never "all";
  the message identity is the suggest tier's always-on backbone
  and seeds outside the list)

#### Scenario: The coherence law guards the flip

- **WHEN** a resolved primary's own windows fall outside the
  spelled active set (across planes), or an async primary is
  never gated on
- **THEN** the selector's own windows re-enter the active set
  (facts seed; a knob flip can never silently over-split by
  seeding policy) and the ungated async primary reads as
  unavailable with the declared fallback or the derivation
  answering

#### Scenario: The deploy plane carries the default

- **WHEN** triage.yaml fingerprint.active (or the env spelling)
  lists active types
- **THEN** the boot config carries them as the chain's base plane
  (validated: the windows + async families, no duplicates, message
  refused — always-on is not a deploy knob)

#### Scenario: Per-detector config validates against the schema

- **WHEN** a policy layer carries detectors{<id>: config}
- **THEN** the id must name a registered detector and the value
  must satisfy its ConfigSchema (nil schema accepts only null/{})
  — and a write changing an x-identity-annotated knob bumps the
  detector's generation marker (the recompute precedent)

#### Scenario: The ordered suggest records its proposer

- **WHEN** a primary miss walks the policy's suggest list
- **THEN** the first suggest type whose shape a defect claims sets
  the suggestion's candidate + declared confidence, and proposed_by
  records the proposer (an explicitly empty list turns the tier
  off)

#### Scenario: The bounded seed job

- **WHEN** a type joins the active/enabled set or a detector
  generation activates
- **THEN** the seed job seeds that type's facts over the project's
  last 30 days or 10k failures (whichever smaller), in 500-row
  chunks, idempotently, resumably, below consumer priority (the
  sweep cadence, never the poll path), without touching the other
  types' stored facts
