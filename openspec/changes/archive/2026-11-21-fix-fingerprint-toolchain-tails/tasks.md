# Tasks

- [x] 1. THE FAMILIES: the exclusion patterns per family (Go
      toolchain paths + asm; Python system-python runner contexts;
      JVM module-path; the versioned-module function prefix; Rust
      libtest verified) — each conservative-commented like the
      existing table
- [x] 2. THE PINS: the family table extended (drops + survivals:
      a project /go/src/ path is NOT possible but a project path
      CONTAINING /testing/ must survive); the panic-merge regression
      (distinct Go panics -> distinct defects under bottom + auto);
      the vendor function-prefix pin
- [x] 3. THE REBASE CHECK: the existing fingerprints.json testdata
      re-verified (no existing expectation changes silently; any
      change is an EXPECTED fingerprint migration -> document in the
      report what shifts)
- [x] 4. Gates: the triage suite + the synthetic generator's
      auto-anchor proof (both anchors assert distinct defect counts)
      — the fingerprint/table gates ran in this lane (green); the
      synthetic auto-anchor proof rides the synthetic-generator lane
      per the dispatch split
