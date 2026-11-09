# Example gallery — delta

## ADDED Requirements

### Requirement: The examples tree is the gallery
examples/ SHALL contain exactly: config/ (the reference toml + deploy
wiring), python/ (the demo suite), js/ (the JS parity suite), c/ (the
minimal C runner), large/ (the generated hierarchy suite), plugins/
(the example SERVER plugins — hello and ai-verdict; they document the
plugin protocol, not the ingest format, and predate the gallery), and
README.md (the index table). No test-run output or state may be
committed. (Mid-work update, task 1: the pre-existing examples/plugins/
stays — moving it is out of this lane's zone; the gallery index links
it as a pointer, not a runner.)

### Requirement: The reference config is schema-complete
examples/config/testorama.toml SHALL carry every knob the config schema
ships, commented, grouped by section, naming the env-var twin where one
exists.

### Requirement: Runner suites are format-parity twins
The js and c suites SHALL emit the same status palette as the python
suite (stable pass, deterministic fail, broken, skip, flaky-with-retry,
a parameterized matrix with exactly one failing combo, attachments) so a
single Testorama project shows comparable reports across runners.

### Requirement: The large suite scales the surfaces
examples/large/ SHALL provide hundreds of tests across many hierarchy
levels with seeded determinism (same seed = same report), enough volume
to exercise pagination, keyset cursors, lazy tree loading, and the
report under load; the generator is committed and single-command.
