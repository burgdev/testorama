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

### Requirement: An inherited value states its plugin types' state

The detection policy editor SHALL render, for every plugin type in a field's inherited (effective) value while that field is on Inherit, the same state chip as the Manual rows, the state's note in that field's context when the state is not running, and the plugin's warning for an enabled type, all read-only with no tick, reorder or remove controls, and SHALL resolve them from the same candidates read (unresolved while it is pending or failed, unregistered once it is in without the type).

#### Scenario: A space policy names a disabled plugin

- **WHEN** the project inherits a matching type `plugin:failing-file` from its space and that plugin is disabled
- **THEN** the inherited value shows the Disabled chip and the note that matching uses the built-in fallback, with no control to change it

#### Scenario: An inherited running type stays quiet

- **WHEN** the project inherits an active types list naming a running plugin type with no warning
- **THEN** the inherited value shows the Running chip and no note

#### Scenario: Inherited before the read answers

- **WHEN** the candidates read is pending or failed and the inherited value names a plugin type
- **THEN** the type reads unresolved, never unregistered

### Requirement: The JS-off note speaks only of JS types

When JS detectors are switched off on the server, the detection policy editor SHALL word its note so that it claims only that ticked JS detector types are idle, and SHALL NOT claim that every ticked type is idle while a plugin type is ticked.

#### Scenario: A plugin type is ticked while JS detectors are off

- **WHEN** JS detectors are off on the server and the policy ticks a running plugin type
- **THEN** the note says that ticked JS detector types are saved but do not run until an operator turns them on, and says nothing that denies the plugin type runs
