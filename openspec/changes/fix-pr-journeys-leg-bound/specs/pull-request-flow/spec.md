## MODIFIED Requirements

### Requirement: A pull request runs its own journeys

The journeys of a pull request SHALL be the journey files it touches and
those named in the `pr-checks.txt` files its diff adds or changes, one
file per line with an optional title filter after `::`. They SHALL run on
at most four legs, whole files dealt by size, each on its own server and
freshly seeded world, each journey step bounded at 25 minutes.

`plan` SHALL ask for a named journey when `web/src`, or a file the
journeys share (`web/tests/journey/` outside `*.e2e.ts`,
`web/scripts/demo-seed.sh`), changed. It SHALL fail, naming the cure, when
it asks and no journey file is touched or named (a line `none: <reason>`
is an answer), and when a named file does not exist. It SHALL fail when a
file whose cells outlast the step's bound (`touch-floors.e2e.ts`,
`touch-floors-settings.e2e.ts`) is owed without a title filter. The
viewer-cookie files SHALL select `e2e-dogfood` and no journey leg;
`scale.e2e.ts` SHALL select none, and the plan's line SHALL say it is run
by hand. A filter SHALL narrow its own file alone, and a named line that
runs no cell SHALL fail its leg: a named check that runs nothing is not a
check. Such a line is a wrong filter, and its author SHALL narrow or widen
it in `pr-checks.txt`. The mutants SHALL stay the implementer's, their
logs read in review.

#### Scenario: A screen changes and names its journey

- **WHEN** a pull request changes a view and its `pr-checks.txt` names
  `filter-field.e2e.ts`
- **THEN** that file's cells run on the pull request and no other file's

#### Scenario: A screen changes and names nothing

- **WHEN** a pull request changes `web/src`, touches no journey file and
  has no `pr-checks.txt`
- **THEN** `plan` fails and names the file to write

#### Scenario: The touch floors are touched

- **WHEN** a pull request changes `touch-floors.e2e.ts` and names no
  filter for it
- **THEN** `plan` fails and says that the file needs one

#### Scenario: A named line matches no cell

- **WHEN** a `pr-checks.txt` line's filter matches no cell of its file
- **THEN** its leg fails, whatever the leg's other lines did
