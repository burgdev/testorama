## 1. Loader

- [x] 1.1 TOML mirror struct (toml tags) + decode; burntsushi/toml dep
- [x] 1.2 Discovery (--config > ./testorama.toml > XDG > /etc), file:line in errors
- [x] 1.3 Precedence defaults < file < env; unknown-key nearest-match error; secret-field
      rejection; doctor reports loaded file
- [x] 1.4 `config export --format toml` round-trip (secrets elided as `# set via env:`)

## 2. Tests & commit

- [x] 2.1 Integration: file+env precedence table, discovery order, typo suggestion,
      secret rejection, export round-trip feeds a clean boot
- [x] 2.2 Review, fix, test-verify, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
      (review-fix round 2026-11-01 applied: empty-string boot-value rejection
      with file:line, anonymous_read source attribution, REDACTED-DSN export
      UX + base_url redaction, yaml in --format usage, five-layer chain pin,
      macOS config-dir note — all green; commit stays with the coordinator)
