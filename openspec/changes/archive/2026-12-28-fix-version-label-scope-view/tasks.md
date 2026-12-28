## 1. The form

- [x] 1.1 `CaseVersionLabelForm.vue`: a refused or failed global read is kept as
      its own state, apart from "not set"
- [x] 1.2 The Manual switch writes nothing while that state holds; an explicit
      Off still writes
- [x] 1.3 The Global tab (the same component) states the phrase

## 2. Pins (`web/tests/caseVersionLabelForm.spec.ts`)

- [x] 2.1 The spec's scenarios, red at the base where the behaviour is new
- [x] 2.2 Mutants red: the Manual guard dropped; a refusal read as "not set"

## 3. Evidence and gates

- [x] 3.1 The before and after pair, 390 and 1440, light, maintainer at the
      project scope
- [x] 3.2 Neighbour specs, source readers, the Labels journey cells, type check,
      land-check, openspec validate, lint
