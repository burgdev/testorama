## ADDED Requirements

### Requirement: A filled primary button never wears the inset ring

A filled `tor-btn primary` SHALL NOT also carry `tor-ring-inset`: the
inset ring paints `--color-focus-ring` inside the border box, the
primary fill is that same token, and the focused verb shows nothing at
all. The global halo SHALL be a filled primary verb's focus indicator.

Law L37 (`web/tests/designSystemLaw.spec.ts`) SHALL flag the pairing:
a static `class` or `v-bind:class` attribute whose tokens hold
`tor-btn`, `primary` and `tor-ring-inset`, any order, a multi-line
attribute included, in any `.vue` or `.ts` file under `web/src`. A
`ghost` or `danger` verb SHALL keep its inset ring and pass the law.
L37 SHALL sit in the ratchet loop (`LAW_IDS`: L1 to L25 and L37) with
EMPTY known lists on every slice and no waiver: the ratchet lists stay
empty (a law, not an entry).

The eight verbs SHALL drop the class and render the halo when focused:
`DetectorsSection.vue` (New detector), `DetectorActivateDialog.vue`
(Activate detector), `DetectorEditor.vue` (Save),
`DetectionPolicyChain.vue` (Add plugin), `DetectionPolicyForm.vue`
(Rewrite, Stop overriding, the rewrite confirm) and
`DetectionPolicyActiveTypes.vue` (Add plugin).

#### Scenario: A new pairing is caught

- **WHEN** a component ships `class="tor-btn primary tor-ring-inset"`
- **THEN** the law gate fails naming the file and the attribute, and
  no known list may take it

#### Scenario: A ghost verb keeps its inset ring

- **WHEN** a row's verb is `class="tor-btn ghost small tor-ring-inset"`
- **THEN** L37 passes it

#### Scenario: The eight verbs show their ring

- **WHEN** each of the eight verbs is focused by the keyboard at 1440
  in both themes, before and after this change
- **THEN** the 1px halo sits at its 2px offset outside the fill after
  this change, and no ring shows before it

#### Scenario: The registry

- **WHEN** the gate runs after this change
- **THEN** `LAW_IDS` is L1 to L25 and L37, L37 reads the corpus with
  no violation, and its known lists and waivers are empty

### Requirement: The visual baselines mask the build stamp

`SHARED_MASKS` (`web/tests/visual/helpers.ts`) SHALL carry the nav's
build line (`[data-testid="nav-info-text"]`) and Settings' UI build
stamp (`[data-testid="about-ui-build"]`): both read the build's sha
and time, which change with every build, so a baseline that shows them
differs on every rebuild, by a pixel count that drifts around the
suite's threshold. The mask SHALL name the testids the source renders
(`NavInfoItem.vue`, `SettingsView.vue`).

#### Scenario: The report cells refresh, the other ten do not

- **WHEN** the visual suite runs on the tree before this change, then
  again with the masks alone
- **THEN** the `report-light` and `report-dark` cells fail both times
  with the same magnitude (their last refresh predates the report's
  anatomy), the other ten cells pass both times, and only the two
  report baselines are refreshed

#### Scenario: The masks name what the source renders

- **WHEN** either testid leaves the source or the shared list
- **THEN** the masks pin fails
