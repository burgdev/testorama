## 1. Loader

- [ ] 1.1 TOML mirror struct (toml tags) + decode; burntsushi/toml dep
- [ ] 1.2 Discovery (--config > ./testorama.toml > XDG > /etc), file:line in errors
- [ ] 1.3 Precedence defaults < file < env; unknown-key nearest-match error; secret-field
      rejection; doctor reports loaded file
- [ ] 1.4 `config export --format toml` round-trip (secrets elided as `# set via env:`)

## 2. Tests & commit

- [ ] 2.1 Integration: file+env precedence table, discovery order, typo suggestion,
      secret rejection, export round-trip feeds a clean boot
- [ ] 2.2 Review, fix, test-verify, commit
