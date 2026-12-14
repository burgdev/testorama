## ADDED Requirements

### Requirement: The import file input is named and leaves the Tab order

The settings export/import card (`ExportImportCard.vue`) SHALL, at
every mount (the global plane's General tab, the project plane's General
tab, Preferences › Connection & data), give its hidden file input the
accessible name "Import <plane> settings file" and SHALL take it out of
the Tab order. The visible "Import…" button SHALL stay the one keyboard
and pointer path to the file picker.

#### Scenario: One stop for the keyboard

- **WHEN** a keyboard user tabs through Settings › General to the
  import control and presses it
- **THEN** the Tab order holds the "Import…" button and not the file
  input, pressing the button opens the file picker, and the import
  preview flow runs as before

#### Scenario: The input is named for assistive technology

- **WHEN** the card renders
- **THEN** the file input's accessible name is "Import <plane> settings
  file", and an axe scan of the General tab reports no `label`
  violation in the project scope and in the global scope
