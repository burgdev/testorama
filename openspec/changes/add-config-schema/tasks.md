## 1. Schema

- [ ] 1.1 Schema generation from the mirror struct (invopop/jsonschema or
      hand-rolled reflect walk — pick; hover docs from field comments; env-only
      knobs as readOnly informational keys)
- [ ] 1.2 just config-schema writes schemas/config.v{major}.json (float,
      drift-golden-tested) AND config.v{semver}.json snapshots; `just release`
      snapshots the current schema under the release tag; .taplo.toml
      association; export directive line; configuration.md Editor support
- [ ] 1.3 Review, fix, commit
