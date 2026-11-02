# Test Testorama with itself (dogfood)

Testorama ingests Allure results — so its own test evidence should be
Allure results produced by the adapters the real world uses, ingested by
the product itself. The dogfood lane closes that loop:

```
go test (TESTORAMA_DOGFOOD=1)     testo serve            testo upload
allure-go writes ───────────────► ephemeral instance ◄── your results ───┐
real allure-results/               loopback, auth=none                   │
                                        │                                │
                                        └── REST verify: run, counters, ─┘
                                            verdict match the disk files
```

## Why it matters (the drift-guard rationale)

Until now, Testorama's parser was validated against **handcrafted
fixtures** — files we wrote by hand to look like allure output. If
`allure-go` (or any real adapter) changed a field name, reshaped a
timestamp, or renamed a status, every fixture would still pass and the
drift would surface in a *user's* upload, not ours.

The dogfood suite inverts the oracle: `internal/dogfood` wraps
[allure-go](https://github.com/ozontech/allure-go) (Apache-2.0), and
`TestDogfoodRoundTrip` spawns a real child `go test` run whose wrapped
tests **pass, fail, break, skip, die through the raw `testing.T` and
fail-then-skip on purpose** — then feeds that genuine adapter output
through `internal/ingest.ParseAllure2Result`, the exact parser production
uploads hit. The guard asserts:

- every `*-result.json` parses, and the uuid matches the filename;
- all four statuses (passed/failed/broken/skipped) round-trip;
- failures carry message + trace in `statusDetails`;
- raw `testing.T` failures land failed, never green: a subtest
  `Fatal` (Goexit), a top-level body closing over the outer `t`, and a
  fail-then-skip case that must stay failed;
- `t.Run` subtests became steps with real `start`/`stop` timings, and
  testify assertions nest as steps under them;
- package/suite labels, parameters and attachments survive;
- hook steps (`Setup`/`Teardown`) land in the container's
  `befores`/`afters`, with the result as a child;
- `executor.json` and `environment.properties` (written by the adapter's
  `Main`) parse and yield an external ref and properties.

If any of that drifts, `just check` fails — before a user notices.

## The adapter

`internal/dogfood` is a thin, opt-in wrapper:

- **`dogfood.Main(m)`** — call from a package's `TestMain`. Without
  `TESTORAMA_DOGFOOD=1` it is `os.Exit(m.Run())`, nothing else. With it,
  the allure output directory is pinned and `executor.json` +
  `environment.properties` are written next to the results after the run.
- **`dogfood.Run(t, name, body)`** — wraps one top-level Go test as
  exactly one allure result. Labels land as allure-go writes them for a
  bare runner call: `suite` empty, `parentSuite` = the enclosing test
  function's name, `package` = the import path (ingest drops the empty
  value, persists the rest). Result counts therefore equal `go test`
  counts.
- **`dogfood.T`** — the handle the body receives:
    - `t.Run(name, body)` — a real Go subtest that also becomes an allure
      step (durations real; a subtest that failed through raw
      `testing.T` calls — including `Fatal`/Goexit — is reconciled, never
      a false green; a body failing the outer raw `t` is caught by a
      post-run result rewrite);
    - `t.Assert()` / `t.Require()` — the testify hook: assertions become
      steps with expected/actual parameters, failures land in
      statusDetails;
    - `t.Errorf/Fatalf/Skip/Breakf` — one call updates both ledgers (the
      Go test *and* the allure result; `Breakf` marks broken, the
      vocabulary Testorama counts separately);
    - `t.Step`, `t.Attach`, `t.Parameters`, `t.Tag/Feature/Story/Epic`,
      `t.Setup/Teardown` — steps, attachments (real
      `{uuid}-attachment.*` files), parameters, labels and hook blocks.

Without the env every one of these is inert — local runs and
`just test` are unchanged.

## Run it locally

```sh
# suite only (writes internal/dogfood/allure-results/)
just dogfood-test

# the full loop CI runs: suite → serve → upload → REST-verify
just dogfood-loop

# stop the ephemeral server and wipe .dogfood/
just dogfood-clean
```

`just dogfood-loop` leaves the server running so you can browse the
report at the URL it prints. Set `DOGFOOD_PORT` to move it off 18086.

## The CI lane

[`.github/workflows/dogfood.yml`](https://github.com/burgdev/testorama/blob/main/.github/workflows/dogfood.yml)
runs on every pull request and push to `main`:

1. build the `testorama` binary;
2. run the dogfood suite with `TESTORAMA_DOGFOOD=1` (includes the
   drift-guard round-trip);
3. serve an ephemeral instance — loopback bind, `auth = none` (the dev
   mode that is refused off-loopback), sqlite + fs storage under
   `.dogfood/`;
4. upload the produced `allure-results/` through `testo upload` — the
   same batch lane any CI user hits;
5. REST-verify with `internal/dogfood/verify-upload.py`: the stored
   testrun must be `finished`, the verdict must match the suite outcome,
   and the counters must equal the `*-result.json` files on disk — three
   independent sources that have to agree;
6. check the report viewer answers for the new run.

## Scope and vocabulary notes

- One result per top-level Go test; subtests are steps. That mapping is
  deliberate (it keeps testrun counters equal to `go test` output), which
  is why the adapter does not use allure-go's suite runner — that maps
  every subtest to a full result.
- The uploaded lane results are all-passed; the failing statuses are
  exercised by the palette child in the round-trip (its deliberate
  failures run as a separate process with a scratch dir, so the lane
  step itself stays green).
- The results dir accumulates uuid-named files across runs, like any
  allure-results directory; the lane and `just dogfood-loop` wipe it
  first for deterministic counters.
- The web E2E half of the dogfood story (Playwright specs emitting
  allure results) is slice B of the same change and lands with the `web/`
  lane.
