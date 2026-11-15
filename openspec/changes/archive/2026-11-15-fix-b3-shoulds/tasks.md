# Tasks

- [x] 1. B3R2-02 red + fix: build_order keeps NUMERIC equality (junk
      literals 400 again for the confirmed-numeric field; string fields
      unaffected — the untyped ruling stands for untyped keys)
- [x] 2. B3R2-03 red + fix: inf/nan/hex literals on confirmed number
      fields are rejected 400 (both dialects agree — no rows never vs
      all rows)
- [x] 3. B3R3-01 red + fix: the finisher's heartbeat MAX reads only
      heartbeat-sourced values (p.source = 'heartbeat' or the writer's
      equivalent marker); a file-sourced far-future _heartbeat_at no
      longer keeps a run live forever; a REAL heartbeat still delays
- [x] 4. Gates: build/vet/gofmt; the query + live suites; the conformance
      matrix stays green
