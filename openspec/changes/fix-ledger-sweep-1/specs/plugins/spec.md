# plugins Specification (delta)

## ADDED Requirements

### Requirement: The unwired fallback answers a full sentence

The detector routes' unwired fallback SHALL answer a message that stands alone as a sentence: a capital letter, a full stop, and no dependency on the caller's surrounding text.

#### Scenario: The editor splices the fallback into its own sentence

- **WHEN** the candidates read answers the unwired fallback and the editor shows its message after its own sentence
- **THEN** the combined text reads as two sentences
