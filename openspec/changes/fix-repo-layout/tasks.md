# Tasks: fix-repo-layout

- [ ] 0. THE OPUS SPEC REVIEW (two rounds at most, A5).
- [ ] 1. THE LAYOUT (zones: the root, `.gitignore`, the justfile, the
      workflows, the docs, the four lint classes' `design.md` zone
      maps, `scripts/check-layout.sh`): R-RL1 to R-RL5 and R-RL7's pin
      RED FIRST, then applied; every moved path's references updated
      (`grep -rn` each old path across the living tree: zero left
      outside historical records). Gates: `just build`, `just vet`,
      `just dev test '.' ./examples/plugins/...` (the six), the docs
      build (`just dev docs build`), `dev lint` once, the vocabulary
      gate, `openspec validate fix-repo-layout --strict`.
- [ ] 2. THE GLM REVIEW (routine, ruling 1): every reference followed,
      the pin both ways.
- [ ] 3. THE MASTER LANDS (strict pathspec) WITH R-RL6's baseline step;
      the demo re-seeded if its seed moved; archived.
