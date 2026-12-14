# docs Specification (delta)

## ADDED Requirements

### Requirement: A generated reference shows its placeholders as text

The generator of the config reference SHALL backslash-escape the
characters `<`, `{` and `}` wherever they occur outside a code span in
a description, a type or its own prose, so that the published page
shows a placeholder such as `<key>` or `{KEY}` as the text it is and
the page compiles as MDX.

#### Scenario: A schema description names a placeholder
- **WHEN** a key's description in the committed config schema says
  `<key>` or `{KEY}`
- **THEN** the generated reference shows that placeholder as text, and
  the page compiles as MDX under the docs site's compiler

#### Scenario: A code span keeps its content
- **WHEN** a description carries a code span with a marker inside it
- **THEN** the code span is emitted unchanged

#### Scenario: The marker is left bare
- **WHEN** a scratch edit removes the escaping
- **THEN** the compile oracle fails naming the line, and the gate that
  runs it goes red
