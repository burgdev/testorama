# c/ — the minimal C example runner

Runner #3 of the [example gallery](../../../README.md): proof that the
Testorama ingest format is **runner-agnostic** — no framework, no
dependency. One C99 file, one header, one Makefile; the runner writes
allure2 result JSONs directly.

- 13 cases (the python palette): 3 stable passes, a deterministic
  fail, a broken, a skip, a flaky emitted as a retry chain (two
  result files, same `historyId`), and a 2×3 login matrix with
  exactly one failing combo → `9 passed, 2 failed, 1 broken, 1
  skipped (+1 flaky) — total 13`, 14 result files
- attachments: JSON, text and CSV files written next to the results
- **deterministic**: uuids/historyIds derive from case identities
  (FNV-1a digests), so every run regenerates the same report — the C
  suite's "seed" is the code itself

## Run it

```sh
just examples c   # from the repo root
# or directly:
make -C examples/demo/tests/c
```

Prereqs: `cc` + `make` — nothing else. The runner exits non-zero **on
purpose**; results land in `.allure-results/` (gitignored).

## Files

- `allure_emit.h` — the single-header emitter: `allure_begin(dir)` →
  `allure_emit(&case)` per case → `allure_finish()`. Handles JSON
  escaping, label/parameter/attachment arrays (NULL-terminated), and
  the `${seq}-${uuid}-result.json` naming that keeps upload order
  chronological
- `test_demo.c` — the case table (the palette, the matrix loop, the
  retry chain)
- `Makefile` — build + run + clean

Upload into the demo server like any suite — see
[the gallery README](../../../README.md) and the
[examples how-to](../../../../docs/how-to/examples.md).
