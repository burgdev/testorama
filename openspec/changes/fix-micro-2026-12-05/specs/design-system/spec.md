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

- **WHEN** each of the eight verbs is focused by the keyboard at 1440,
  820 and 390 in both themes: the five policy verbs live, and the three
  detector verbs (they need an authorable tier) by their exact class
  lists on the app's own CSS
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
differs on every rebuild (on the tree before this change the runs cells
were 1,857 and 1,863 pixels red by the stamp alone, over the suite's
1,296-pixel threshold). The mask SHALL name the testids the source
renders (`NavInfoItem.vue`, `SettingsView.vue`). The mask is Playwright's
pink box: it differs from the stamp text a baseline carries, so every
keyViews cell that shows the rail SHALL be refreshed with this change.

#### Scenario: The cells refresh with the mask, by the measured recipe

- **WHEN** the visual suite's keyViews cells run on the tree before
  this change without the masks, then with the masks alone
- **THEN** every cell's differing pixel count grows by one constant, the
  stamp's masked box (about 7,500 pixels), and the cells already red
  before the masks (eight of twelve, the report cells among them) stay
  red by their own drift

#### Scenario: The twelve baselines refresh and read green

- **WHEN** the twelve keyViews baselines are refreshed on the tree with
  this change and the cells run again
- **THEN** the twelve pass, and the cells differ from the tree before
  this change by the mask alone (the same counts with the masks on
  either tree)

#### Scenario: The masks name what the source renders

- **WHEN** either testid leaves the source or the shared list
- **THEN** the masks pin fails
