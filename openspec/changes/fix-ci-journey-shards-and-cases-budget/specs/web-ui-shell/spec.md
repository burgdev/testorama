## ADDED Requirements

### Requirement: The filter syntax help is asked for when it is first opened

The filter field SHALL NOT ask for the syntax help's script until the
reader first opens the help, from the picker's "Filter syntax" or the
expanded dialog's Help. Once it lands the dialog SHALL open as before:
focus in the dialog, and back to its opener on close. A fetch that fails
SHALL say so and offer Retry.

#### Scenario: A first visit

- **WHEN** a view with the filter field is opened and the help never is
- **THEN** no script of the help is asked for; with the static import
  restored the Test cases view asks for more script than its budget

#### Scenario: The help's fetch fails

- **WHEN** the help is opened and its script is refused
- **THEN** "The filter syntax help did not load" stands with Retry, and
  Retry, the script answered, opens the dialog

#### Scenario: The help is opened

- **WHEN** the reader chooses "Filter syntax" in the picker
- **THEN** the help dialog stands open, and closing it returns focus to the
  filter's input
