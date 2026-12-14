# Tasks

- [ ] 1. THE TOOL: the generator core (the flags incl. -series/-run
      /-budget, the seeded PRNG, the streaming writer, the
      allure2-results emitter; unique-per-series case identities
      asserted; the FIXED-PAST clock anchor; executor.json buildOrder
      per -run; environment.properties; links; the testify frame-first
      trace shapes)
- [ ] 2. THE SHAPE: hierarchy/status/labels/steps/metrics/descriptions
      per the spec
- [ ] 3. THE ATTACHMENTS: the small/medium/large mix with the
      controlled dup fraction
- [ ] 4. THE RETRIES: the -retries chains honoring the clone-skip law
- [ ] 5. THE PROOF: generate a default run (4000/1GB), INGEST it
      (a scratch server, never .demo) BOTH WAYS (testo upload; testo
      run WRAPPING the generator, live streaming); verify: the case
      count == -results EXACTLY (the uniqueness assertion), the
      groups (serial/platform aggregate; the per-case labels vary),
      the dedup fraction, the retry chains land as retries not
      clones, -results 10000 -budget stays near the cap, a 5-run
      series (core defect count stable; churn opens/heals a few via
      onset+duration intervals; flaky chains land as retries), and
      defect counts asserted under BOTH top and auto anchors
- [ ] 6. THE DOC + gates: the README; the speed gate (<60s for the
      default run); vocabulary; a scratch-server IT only
