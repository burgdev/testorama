# Tasks

- [ ] 1. THE TOOL: the generator core (the flags, the seeded PRNG,
      the streaming writer, the allure2-results emitter)
- [ ] 2. THE SHAPE: hierarchy/status/labels/steps/metrics/descriptions
      per the spec
- [ ] 3. THE ATTACHMENTS: the small/medium/large mix with the
      controlled dup fraction
- [ ] 4. THE RETRIES: the -retries chains honoring the clone-skip law
- [ ] 5. THE PROOF: generate a default run (4000/1GB), INGEST it
      (a scratch server, never .demo), and verify: the counts, the
      groups (serial/platform aggregate; the per-case labels vary),
      the dedup fraction, the retry chains land as retries not clones
- [ ] 6. THE DOC + gates: the README; the speed gate (<60s for the
      default run); vocabulary; a scratch-server IT only
