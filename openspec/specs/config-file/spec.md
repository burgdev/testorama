# config-file Specification

## Purpose
TBD - created by archiving change add-config-file. Update Purpose after archive.
## Requirements
### Requirement: TOML config file
The server and CLI SHALL load a `testorama.toml` when given `--config` or when discovered at
`./testorama.toml`, `$XDG_CONFIG_HOME/testorama/config.toml`, or
`/etc/testorama/testorama.toml` (first hit wins), with environment variables always
overriding file values, and unknown keys failing startup with a suggested correction.

#### Scenario: File plus env override
- **WHEN** testorama.toml sets `server.addr = ":8080"` and `TESTORAMA_ADDR=127.0.0.1:9090` is set
- **THEN** the server binds 127.0.0.1:9090 (env wins) while all other file values apply

#### Scenario: Unknown key rejected
- **WHEN** the file contains `[sever]` (typo)
- **THEN** startup fails with `unknown key "sever" — did you mean "server"?`

#### Scenario: Secrets rejected
- **WHEN** the file contains any key/token/password field
- **THEN** startup fails naming the field and pointing to env/settings-DB instead

