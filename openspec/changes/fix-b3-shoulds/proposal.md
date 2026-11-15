# The Block 3 should-sweep: three small query-law fixes

## Why

The Block 3 rounds 2-3 (block-3-fable.md) left three graded-should
findings in one zone (the query compiler + the finisher). This change
carries them as one lane:

- **B3R2-02**: build_order is declared numeric in the field registry but
  the untyped-key ruling made == compare strings, so junk literals no
  longer 400. FABLE-DECIDED: it keeps numeric equality.
- **B3R2-03**: literals on confirmed number fields still accept inf/nan/
  hex; a nan literal returns no rows on SQLite and every row on Postgres.
- **B3R3-01**: a results file can give a run a far-future numeric
  _heartbeat_at and that run then never times out (the round-2 fix text
  asked for the p.source = 'heartbeat' condition; it did not land).

## What Changes

Each fix red-test-first; no scope beyond the three.

## Capabilities

### query-api

- Confirmed-numeric fields compare numerically and reject non-finite
  literals; the finisher's heartbeat activity reads only heartbeat-sourced
  values.
