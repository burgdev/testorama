## ADDED Requirements

### Requirement: The compile budget

The devtool SHALL cap each command's compile at four workers by
default, overridable by the caller or by `--uncapped`, and the recipes
`testf`, `lint`, `build` and `_web-build` SHALL take a machine-wide
compile slot of two before they compile, waiting in order when both are
taken; `TESTORAMA_COMPILE_SLOTS=0` SHALL turn the slot off for the
battery and CI.

#### Scenario: Three lanes compile at once
- **WHEN** three lanes run a compile-heavy gate in the same minute
- **THEN** two run and the third waits for a slot, printing one line
  that says so, and runs when the first releases

#### Scenario: The quiet window
- **WHEN** the master runs the battery with `TESTORAMA_COMPILE_SLOTS=0`
- **THEN** no gate waits for a slot and the compiles run uncapped
