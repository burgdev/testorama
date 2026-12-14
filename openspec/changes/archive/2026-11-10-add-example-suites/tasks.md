# Tasks

- [x] 1. Restructure: deploy/ -> examples/config/ (with the wiring
      examples); top README becomes the gallery index
- [x] 2. examples/config/testorama.toml: the fully-commented reference
      config (schema-complete, grouped, env-var column)
- [x] 3. examples/js/: the vitest/node-test suite with the python
      parity palette (statuses, matrix, attachments)
- [x] 4. examples/c/: the minimal C runner + Makefile emitting Allure
      JSONs directly
- [x] 5. examples/large/: the generator script + the hierarchy-heavy
      hundreds-of-tests suite (seeded determinism; exercises pagination
      + tree + report load)
- [x] 6. just examples dispatcher (or example-python/js/c/large recipes)
      + docs/how-to/examples.md + zensical nav
- [x] 7. Vocabulary gate + README law (no forbidden vocabulary); the python demo
      untouched functionally
- [x] 8. Owner ruling restructure (2026-11-09, verbatim: 'This should all
      be in the demo app / Examples/demo/tests/python'): the suites move to
      examples/demo/tests/{python,js,c,large} (git mv, history preserved),
      the reference toml to examples/demo/testorama.toml, the deploy wiring
      stays in examples/config/; gallery README, justfile demo+examples
      recipes, docs/how-to/{examples,demo}.md, .gitignore paths and the spec
      deltas updated; the accidentally-committed C binary untracked
