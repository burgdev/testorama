# web-ui-settings Specification (delta)

## ADDED Requirements

### Requirement: The policy editor lists registered plugin types with their state

The detection policy editor SHALL offer every registered plugin type (whatever its state) from the candidates read in the per-role chains (matching type: primary-role types; suggestions: suggest-role types with their declared confidence; active types: all), SHALL render each row's state (`running`, `starting`, `down`, `disabled`, `conflict`, `unavailable`) and its `warning` text as untrusted escaped text, SHALL never offer a plugin type as the fallback, and SHALL keep the typed "Add a plugin type" entry for names no loaded plugin owns, labelled unregistered.

#### Scenario: A running plugin type is selectable

- **WHEN** the candidates list `plugin:failing-file` running with role primary
- **THEN** the matching type select offers it and the active types list shows it with a running state

#### Scenario: A disabled plugin type is honest

- **WHEN** a stored policy enables a plugin type whose plugin is disabled
- **THEN** the row shows the disabled state and the note that matching uses the built-in fallback

#### Scenario: A suggest-role plugin type joins the ordered list

- **WHEN** a plugin type has role suggest and confidence medium
- **THEN** it can be added to the suggestions list, moved up and down, and shows its confidence

#### Scenario: A warning is text

- **WHEN** a plugin's warning contains angle brackets
- **THEN** it renders literally as text, never as markup

#### Scenario: A type nobody owns

- **WHEN** the policy names `plugin:gone` and no loaded plugin owns it
- **THEN** the row reads unregistered, remains removable, and the form still saves

### Requirement: The editor states that custom patterns run first

The detection policy editor SHALL show a read-only tier-0 note from the candidates read's `tier0` object, stating that the project's active custom patterns run before this chain and outrank it, with the active count, and SHALL NOT offer a custom pattern as a policy type.

#### Scenario: The note with patterns

- **WHEN** the project has three active custom patterns
- **THEN** the note says custom patterns run first and names the count three

#### Scenario: The note with none

- **WHEN** the project has no active custom patterns
- **THEN** the note is hidden or reads zero, and no layout shift occurs on load
