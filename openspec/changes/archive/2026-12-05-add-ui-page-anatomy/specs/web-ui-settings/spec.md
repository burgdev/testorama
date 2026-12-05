# web-ui-settings Specification (delta)

## ADDED Requirements

### Requirement: Settings and Preferences name the page in the h1

Settings and Preferences SHALL render the PAGE name as the h1 through
`TorPageHeader` ("Settings", "Preferences"), full width, above the
scope switch (Settings only) and the sub-nav (openspec
add-ui-page-anatomy, D11's header half). Each topic's heading SHALL be a
level-2 header (`TorPaneHeader` `level="2"`: an h2 at
`--tor-text-md`/600, its sentence under it), visibly above the
sub-sections, which SHALL be `TorSection` (a sentence-case h3):
Settings' h3s as they are, and Preferences' row-group headings (today
`h2` at md/600) by a heading swap only, the rows keeping their grammar,
rendered in the topic column. The row grammar SHALL stay Preferences' (label
and hint on the left, control on the right, a rule between rows) and
Settings' rows SHALL NOT be re-skinned onto it in this change; THE SAVE
MODEL of Settings SHALL be autosave (the owner's ruling of 2026-12-02,
verbatim "Autosave"): every change persisting at once as Preferences
does, no pending state and no Save button over a section's standing
settings (the law governs those; a form opened by an explicit act,
Add, Edit, Rename or an upload, that commits one entity whole keeps
its labelled commit, as Preferences' API key entry does); a text
field commits on change (blur or Enter), never per keystroke, and a
value that fails the client's check is never written (the error
shows at the field and the last saved value stands), as a write the
server refuses shows its error at the field and keeps the user's
text; the section drafts task 4.F names are converted red-first:
every spec asserts the write on commit and that the Save, dirty and
Discard testids are gone, and fails on today's tree before the edit.

#### Scenario: Preferences names the page

- **WHEN** Preferences renders the Appearance topic after its lane
- **THEN** the h1 reads "Preferences" at the page-title rule, the
  sub-nav and "Appearance" sit below it, "Appearance" as a level-2
  header above its `TorSection` row groups, and the rows keep their
  grammar and autosave

#### Scenario: Settings keeps its placement

- **WHEN** Settings renders a scope after its lane
- **THEN** the h1 reads "Settings" above the scope switch and the
  sub-nav as today, the topics are level-2 headers over `TorSection`
  sub-sections, and each section saves on every change (autosave)

#### Scenario: The two read alike at the top

- **WHEN** settings-1 and settings-2 render side by side after lane F
- **THEN** both pages' titles sit at the same y and read the page
  name, and the topic headings sit at the same y in both, visibly
  above the row-group labels
