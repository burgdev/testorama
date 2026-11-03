## 1. Schema

- [x] 1.1 Schema generation from the mirror struct (invopop/jsonschema or
      hand-rolled reflect walk — pick; hover docs from field comments; env-only
      knobs as readOnly informational keys)
- [x] 1.2 just config-schema writes schemas/config.v{major}.json AND
      config.v{major.minor}.json floats + config.latest.json (current major's
      schema, dev-only pointer; drift-golden-tested) — major updates every
      release, minor on patches within it; `just release` snapshots
      config.v{major.minor.patch}.json at tag time; .taplo.toml
      association; export directive line; configuration.md Editor support
- [x] 1.3 Review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
