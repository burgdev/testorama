# Tasks

- [x] 1. THE FORMULA + ENCODING (fingerprint_types.go's family):
      `FPTypeAssertionStrict` const + `literalsKeptLine` (TrimSpace →
      ToLower → collapse ONLY — the five masks and the quote strip
      named as NOT running) + the raw-frame-tracking variant of the
      survivingFrames pass (same skip rules; the raw line keeps its
      bytes minus one trailing "\r") + `AssertionStrictKey` (tag
      "a1\n"; u32be section count; u64be length + bytes per section;
      sections: status render, M normalized lines, N top frames, M
      literals-kept lines, the raw frame; empty sections emitted;
      no surviving frame ⇒ no fact).
- [x] 2. THE DETECTOR + REGISTRY (the computing path): the
      `assertion-strict` sync detector (kebab id; primary/high/
      "assertion" label; Needs {status, message, trace}; no stable
      key); `syncDetectorFacts`' detector-granularity skip (all
      types outside ActiveSync ⇒ not called); registration third in
      the wiring; `builtinSyncTypes` gains the name;
      `DetectorType.Refines []string` with the edge set
      {case_top→top, case_bottom→bottom, assertion_strict→top} and
      the Strictness doc-comment correction (edges, never a rank).
- [x] 3. THE SINGLE-HASH + SELECTOR PATHS: `FingerprintOfType`'s
      explicit branch BEFORE the cfgForType fall-through (the
      FPTypeMessage precedent); `ResolveMatchType`'s concrete-case
      list; `ValidFingerprintType`; the scopeAndAnchorOf/cfgForType
      guard comments; `alternateAnchorOf` reads strict as the top
      family (default arm, with the test).
- [x] 4. THE POLICY VOCABULARY (both planes in ONE change):
      `isBuiltinWindow` + `selectorWindows` + the enabled/primary/
      match_type message strings (fpolicy.go); `validBuiltinFallback`
      NOT gained (the holes rule, 400 message names the four);
      query/settings.go's mirror (`isQueryBuiltinWindow`,
      `querySelectorWindows`, match_type/primary/fallback/enabled
      cases); the OpenAPI enumeration texts.
- [x] 5. THE SEED/HEAL WIRING (no new code expected — the gates
      prove it): enabled[] → ActiveTypes → ingest seeding + the
      consumer heal + the seed job's window unit + marker; the
      completeness probe stays the ACTIVE count.
- [x] 6. THE UI WARNING CONTENT: the pinned warning string in the
      type's registry metadata + the 400/help surfaces + OpenAPI;
      the picker-rendering boundary recorded (the first policy
      editor renders it).
- [x] 7. GATES (the oracles): (a) fingerprints.json byte-identical,
      untouched; (b) fingerprints_strict.json — equal under masked
      noise, different on literal/quote/line-number deltas, the
      subset-of-exactly-one-top-group check; (c) the adversarial
      unambiguity suite (quotes, \n, \r, delimiter-lookalikes,
      multi-byte, invalid UTF-8, empty sections, the concatenation
      class — decode-injectivity); (d) differs-from-top (the
      missing-branch regression); (e) incomparability
      (strict-vs-case_top both directions); (f) the vocabulary
      matrices on both validation planes + seed-on-enable; (g)
      `just testf` focused suites + `just build`; full suites once,
      post-review.
