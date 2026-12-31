## ADDED Requirements

### Requirement: A quoted value is read as the server reads it

The filter field SHALL read a value wrapped in single or double quotes as
the server does: the quotes are syntax, and a backslash escapes the next
character. It SHALL write the value back in one canonical form, bare when
it can be and single-quoted otherwise. A list term whose item the field
cannot hold (a comma, edge spaces or an empty item) SHALL be kept as
typed.

#### Scenario: A double-quoted value finds what it names

- **WHEN** `name=="login"` is typed into the filter field and entered
- **THEN** the filter reads `name==login` and the list shows what the
  server answers for that name

#### Scenario: A value that needs quotes keeps them

- **WHEN** `name=="a b"` is entered
- **THEN** the filter reads `name=='a b'`

#### Scenario: Quoted list items are not quoted twice

- **WHEN** `status=in=("failed",'broken')` is entered
- **THEN** the filter reads `status=in=(failed,broken)`

#### Scenario: A list the field cannot hold stays as typed

- **WHEN** `label.tag=in=("a,b",c)` is entered
- **THEN** the filter keeps that text unchanged
- **AND** the same holds in the run report's bar and the defects registry's bar, which map free words to terms
