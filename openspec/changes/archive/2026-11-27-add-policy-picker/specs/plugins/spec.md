# plugins Specification (delta)

## ADDED Requirements

### Requirement: The detection policy reads

The API SHALL expose two project-scoped reads behind
`project-settings:read` (the scope `GET /settings` rides): the
effective detection policy,
`GET /api/v1/projects/{project}/detection-policy`, answering the
project's stored layer with its dialect, the provenance of every
stored field (the effective value and the plane that answered it, and
the value and plane that would answer with the project's own layer
removed), the layers the resolver applied (outermost first), every
corrupt plane it ignored with the resolver's reason, the registry's
type vocabulary (the pinned assertion_strict warning verbatim), the
bounds the form mirrors, and — for a layer in the legacy spelling — a
rewrite recipe; and the candidates a plane may name,
`GET /api/v1/projects/{project}/detection-policy/candidates?plane=project`,
answering every live detectors row in the plane's vantage regardless of
the caller's authorship, each with `nameable`, the grammar's `reason`
and its generation handles, plus the kill switch as the read saw it.
The effective answer SHALL equal the matching resolver's answer field
for field; the reads SHALL resolve nothing on the client. Both routes
SHALL enter the auth route table and the OpenAPI table (the drift and
golden tests extend). `fingerprint_policy` SHALL NOT join the
whole-value effective-settings read.

#### Scenario: The candidates are what the plane may name, not what the caller may author

- **WHEN** a project maintainer who holds neither the space nor the
  org tier reads the candidates of a project that belongs to a space,
  and the org, the space and the project each own a live detector
- **THEN** the read answers all three rows (the org's `js:g.*`, the
  space's `js:s.*`, the project's own `js:p.*`) in the listing's
  order, while `GET /detectors` for the same caller still lists the
  project tier alone

#### Scenario: Nothing outside the vantage is listed

- **WHEN** another org owns a detector with the same slug, or another
  project of the same org owns a project-tier detector
- **THEN** neither row appears in the candidates of this project

#### Scenario: The candidates are metadata only

- **WHEN** the candidates read answers
- **THEN** each row carries the id, the `DET-` display id, the type,
  the slug, the name, the description, the tier, the owner and the
  active and draft generation ids — and never the code, the
  generations trail or the config schema text

#### Scenario: The candidates say what will run

- **WHEN** a listed row has no active generation and the kill switch
  is off
- **THEN** the row carries an empty `activeGenerationId` and the
  read's `runtime` is `false` — the same switch the detector listing
  carries

#### Scenario: The plane parameter is honest

- **WHEN** the candidates read is asked for `plane=space` or
  `plane=org`, or for an unknown project, or by a principal without
  `project-settings:read`
- **THEN** it answers 400 `bad-plane` naming the served plane, 404
  `project-not-found`, or the middleware's refusal — never an empty
  list in place of a refusal

#### Scenario: The effective answer is the resolver's answer

- **WHEN** every plane stores a layer (legacy and detection
  spellings, an empty `enabled`, a corrupt org row) and the read is
  compared with the matching resolver for the same project
- **THEN** each field's `effective` value equals the resolver's
  config field for field — the matching type, the fallback, the
  suggest list, the active windows and the async names, the
  detectors map, the case scoping and the signature anchor — pinned
  by a test over the plane matrix, with the resolver unchanged

#### Scenario: Provenance is per field

- **WHEN** the instance row spells `enabled: ["top", "bottom",
  "case_top"]`, the org spells the legacy `plugin_types: ["plugin:x"]`
  (which moves the async half alone), the space spells `primary:
  "auto"`, and the project spells `fallback: "bottom"` only
- **THEN** the read reports `source: project` for `fallback`,
  `source: space` for `primary`, the windows of `enabled` answering
  from `instance` while its async half answers from `org` (two
  sources stated, never one blended), and `inherited` (the answer
  with the project's layer removed) for every field — `fallback`
  inheriting the empty derivation from `default` — so an Inherit
  preview is the server's walk, not the client's

#### Scenario: A corrupt plane is ignored, and said

- **WHEN** the org's stored policy cannot be parsed
- **THEN** the read still answers 200 with the next plane's values,
  lists the org under `ignored` with the parse's reason, and never
  renders the corrupt plane as "not set"

#### Scenario: The vocabulary comes from the registry

- **WHEN** the read answers
- **THEN** `vocabulary.types` carries each registered type's name,
  role, confidence, strictness and refinement edges; the
  `assertion_strict` entry's `warning` is the registry's pinned
  string verbatim; the js family's declared role and confidence are
  carried; and `limits` carries the 16-entry bound, the detector cap
  and the value size cap the settings planes enforce

#### Scenario: The rewrite recipe is offered only when it would save

- **WHEN** the project's stored layer is in the legacy spelling with
  at least one mappable field
- **THEN** the read carries a `rewrite` whose layer passes the
  project plane's own save path (the shape bounds, the same-layer
  coherence law, the JS save-time hook, the detector cap), preserves
  today's matching type and every type whose keys are stored today,
  and lists each dropped formula knob with its value before and the
  plane answering after; when the legacy layer has no mappable field
  no recipe is offered, and a recipe the save path would refuse is
  answered as `blocked` with the server's reason, never offered

#### Scenario: The rewrite is the minimal rewrite

- **WHEN** the legacy layer spells only a matching type (and formula
  knobs that do not change which windows store facts today)
- **THEN** the recipe's layer carries `primary` and omits `enabled`, so
  the project keeps inheriting its active types
- **AND WHEN** the legacy layer spells a non-empty `plugin_types`, or a
  dropped formula knob would change the stored windows
- **THEN** the recipe spells one `enabled` list and the response names
  the pin (`pins`) with the inherited list before, the pinned list after
  and the plane that answered before

#### Scenario: The layers are the policy key's own rows, and only those

- **WHEN** a holder of `project-settings:read` calls the effective read
- **THEN** `layers` carries what each plane set for `fingerprint_policy`
  and the read touches no other settings key

#### Scenario: A project in another org is not found

- **WHEN** org A's token asks for either read on a project of org B
- **THEN** the answer is the same 404 as for an unknown project

#### Scenario: The two answers agree when the row changes between the runs

- **WHEN** the project's policy row is changed between the resolver's
  two runs inside the read
- **THEN** `effective` and `inherited` still answer from one snapshot

#### Scenario: The whole-value effective read is left alone

- **WHEN** `GET /settings/effective` answers for the project
- **THEN** its key list is unchanged: `fingerprint_policy` is not
  resolved there, because the policy merges field by field and a
  whole-value replace would lie
