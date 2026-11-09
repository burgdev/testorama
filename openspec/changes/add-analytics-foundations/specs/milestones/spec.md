# Milestones spec deltas (add-analytics-foundations)

The Opus design (openspec/changes/archive/add-competitive-scan/OPINION.md
Part 2) is the law this implements.

## ADDED Requirements

### Requirement: The milestone entity with aliases and merge
A milestone SHALL be a project-scoped entity (kind release|iteration,
status planned|open|released|archived, dates, origin
manual|ingest|tracker|api, an optional tracker binding, a computed sort
key, and a verdict) with `UNIQUE (project_id, kind, name)`. A merge SHALL
repoint assigned runs and defect stamps to the target milestone, keep the
old name resolving as an alias, and delete the source row; alias lookups
SHLL resolve in both name and RSQL contexts, and an alias that would
shadow an existing name or alias SHALL be refused in both directions.

#### Scenario: Merge keeps the old name resolving
- **WHEN** milestone "1.2.3" (typo of "1.2") is merged into "1.2"
- **THEN** its runs and defect stamps repoint to "1.2", the row "1.2.3"
  disappears, and a later ingest naming "1.2.3" resolves to "1.2" through
  the alias instead of materializing a new milestone

#### Scenario: Alias shadowing is refused
- **WHEN** an alias is added whose name equals an existing milestone name
  or an existing alias of another milestone in the project
- **THEN** the write is refused with a conflict error, never silently
  re-pointed

### Requirement: Source rules over run properties
Milestone source rules SHALL mirror the requirement_sources pattern:
global (`project_id=''`) and project planes with per-project hides, an
ordered walk, each rule naming a run property key ONLY (labels are
refused as a source), a ReDoS-bounded key pattern, and a name template
with `{g0}`/`{gN}` group expansion. The absent-rows default SHALL be one
rule: key `milestone`, whole value. Property value precedence within a
key SHALL be api > ci > executor > transform:* > file.

#### Scenario: The default rule needs no configuration
- **WHEN** a run carries property `milestone=1.2` and no source rules
  exist
- **THEN** the run derives milestone name "1.2" exactly as if the default
  rule were configured

#### Scenario: Labels cannot be a source
- **WHEN** a source rule names a label kind as its property key
- **THEN** the rule is refused at write time (labels are result-level and
  multi-valued per run)

### Requirement: Membership derivation with manual precedence
`testruns.milestone_id` + `milestone_source` SHALL be derived on every
run-property write (idempotently; late properties re-derive), with
`manual` assignments always winning over `source` derivation — ingest
never overwrites a manual assignment, and clearing a manual assignment
re-derives from the rules. A Re-derive action SHALL dry-run preview the
move counts ("N runs would move, M become unassigned") and then run a
bounded, audited job over `milestone_source='source'` rows only. Unassigned
runs SHALL be first-class: `milestone=isnull=true` in RSQL and an
"Unassigned runs" bucket on the milestones page.

#### Scenario: Manual wins, always
- **WHEN** a run is manually assigned to milestone X and a later property
  write would derive milestone Y
- **THEN** the run stays on X (0 rows updated by the guarded write) and
  the source chip reads "manual"

#### Scenario: Re-derive never touches manual rows
- **WHEN** the re-derive job runs after source rules change
- **THEN** only `milestone_source='source'` rows move, manual assignments
  are untouched, and the dry-run preview counts match the applied result

### Requirement: Auto-materialize with guard rails
An unknown name yielded by a rule SHALL materialize a milestone with
origin=ingest and status=open (no draft state). Guard rails SHALL apply:
a per-project cap (default 100) on open origin=ingest milestones — beyond
it the run stays unassigned and the ingest response carries a warning —
and the project setting `milestones.auto_create` = auto|tracker_only|off.

#### Scenario: The cardinality cap refuses loudly
- **WHEN** a pattern like `.*` on `git.branch` would create the 101st
  open ingest-origin milestone in a project
- **THEN** the run stays unassigned, no milestone is created, and the
  ingest batch response carries the cap warning

### Requirement: milestone_cases census and the frozen verdict
`milestone_cases` SHALL hold the per-milestone per-case final status
(latest finished assigned run, latest seq within the run), the known flag
aligned with the run verdict's open-defect law (an OPEN defect new|known
linked through defect_occurrences OR defect_links; the bare match-time
defect_id snapshot is NOT known; non-failing statuses are never known),
and the stamping testrun_id with NO FK (rows may outlive the run). The
milestone verdict SHALL be the ordered rule new-failed > broken > known >
unknown/not-run > passed over that census, recomputed on run finish, and
FROZEN at released: entering released/archived force-stamps once (the
release transition's own write), the fill then no-ops for frozen
milestones so runs assigned or merged after a release never make the
census disagree with the frozen verdict, and a manual unrelease
re-enables the live fill.

#### Scenario: The freeze covers the census
- **WHEN** a run is assigned to a released milestone after its verdict
  froze
- **THEN** FillMilestoneCases no-ops for that milestone and the frozen
  verdict and census stay the pair they were stamped as

#### Scenario: Known follows open defects, not the snapshot
- **WHEN** a failing result's only defect evidence is a match-time
  defect_id snapshot whose defect has since closed
- **THEN** the case stamps known=0 (resolved is not known), matching the
  run verdict's cnt_known_fails semantics

### Requirement: Defect milestone stamps
`defects.introduced_milestone_id` + `fixed_milestone_id` SHALL be stamped
at first occurrence and at the fixed transition respectively, so
"regressed in 1.4 after being fixed in 1.3" stays answerable; a merge
repoints the stamps before the source row dies.

#### Scenario: The regression question survives
- **WHEN** a defect's first occurrence lands in milestone 1.3 and it
  transitions to fixed while 1.4 is assigned
- **THEN** the defect reads introduced_in 1.3 / fixed_in 1.4

### Requirement: RSQL milestone fields
The query API SHALL accept `milestone==<name|alias>` (resolution through
aliases), `milestone.status==<status>`, `milestone=isnull=true`, and the
relative tokens `@current`/`@previous` (latest open by due_at, then
sort_key) on the testruns surface, with results and cases inheriting the
fields through the testrun join.

#### Scenario: The relative token follows the release
- **WHEN** a dashboard filter carries `milestone==@current` and a new
  open milestone with an earlier due_at appears
- **THEN** the filter resolves to that new milestone on the next read
  without editing the dashboard
