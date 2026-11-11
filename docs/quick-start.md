# Quick start

Your first test run in Testorama, in under five minutes: start a server,
push a real pytest suite into it with one command, open the report. No
config file, no database setup, no report build step.

You need a terminal, [uv](https://docs.astral.sh/uv/getting-started/installation/)
(the Python runner the example suite uses), and either Docker or the
release binary.

## 1. Start a server

=== "Release binary"

    Download the archive for your platform from the
    [releases page](https://github.com/burgdev/testorama/releases),
    unpack it, and start the server:

    ```console
    $ ./testorama serve --addr 127.0.0.1:8080
    testorama: serving on http://127.0.0.1:8080 (db=sqlite storage=fs auth=none)
    ```

=== "Docker"

    The container runs as a non-root user, so prepare the data volume
    once, then start the server:

    ```console
    $ docker volume create testorama-data
    $ docker run --rm -v testorama-data:/data alpine:3 chown -R 65532:65532 /data
    $ docker run -d --name testorama -p 127.0.0.1:8080:8080 \
        -v testorama-data:/data \
        -e TESTORAMA_DB=sqlite:///data/testorama.db \
        -e TESTORAMA_STORAGE=fs:///data \
        -e TESTORAMA_ADDR=0.0.0.0:8080 \
        -e TESTORAMA_AUTH_INSECURE_BIND=1 \
        ghcr.io/burgdev/testorama:latest serve
    ```

    The container must bind `0.0.0.0` for the port mapping to see it, and
    auth is off for this local trial, so the port is published to your
    loopback only (`-p 127.0.0.1:8080:8080`). For anything beyond a local
    trial see [Install](self-hosting/install.md).

Either way the server is now on <http://127.0.0.1:8080>: SQLite, files on
disk, no auth (loopback-only by design). Migrations run automatically at
boot; there is no extra setup step to forget.

## 2. Push a real test suite

Testorama ships an example pytest suite: 13 test items covering every
result status (stable passes, a deliberate failure, a broken test, a skip,
a flaky test with retries), a parameterized matrix, and attachments of
every flavor. The failures are shipped on purpose, so your very first run
has something to triage.

Grab the repo (it only carries the example; you are not building
anything), then wrap the suite with `testo run`, the same command a CI
job uses (`testo` is the short alias of the `testorama` binary):

```console
$ git clone --depth 1 https://github.com/burgdev/testorama && cd testorama
$ testo run -a http://127.0.0.1:8080 -p demo -R "local#1" \
    -d examples/demo/tests/python/.allure-results \
    -- uv run --directory examples/demo/tests/python pytest
testorama run: watching …/examples/demo/tests/python/.allure-results → http://127.0.0.1:8080 (project demo, ref local#1)
testorama run: testrun testrunId=ld29… lifecycle=live
=============== 3 failed, 9 passed, 1 skipped, 1 rerun in 0.05s ===============
testorama run: finish testrunId=ld29… lifecycle=finished verdict=failed counters=passed=9 failed=2 broken=1 skipped=1 total=13 flaky=1
testorama run: exit exitCode=1 signaled=false durationMs=2140
exit code 1 after 2.14s
```

What just happened:

- A test run `local#1` was created in a new `demo` project (first ingest
  auto-provisions the project), results streamed in live while pytest
  ran, and the run finished with the suite's exit code. The `exit code 1`
  is the suite's own failure, passed through.
- pytest's 3 failed = Testorama's 2 failed + 1 broken (allure-pytest
  separates assertion failures from unexpected exceptions), and the flaky
  test's failed attempt + passing retry collapse into one case flagged
  `flaky`.

The suite needs no Testorama-specific code. Its whole wiring is one
pytest flag in `examples/demo/tests/python/pyproject.toml`:

```toml
--8<-- "examples/demo/tests/python/pyproject.toml:quickstart"
```

That `--alluredir` flag makes pytest write one JSON file per test into
`.allure-results/` (the Allure results format every Testorama lane
ingests), and `testo run` watches that directory and uploads as files
appear.

The suite's deliberate failure looks like this in
`examples/demo/tests/python/test_demo.py` (embedded, not retyped):

```python
--8<-- "examples/demo/tests/python/test_demo.py:quickstart"
```

The cart helper forgets to multiply by quantity, the assertion catches
it, and the debug log attached right above the `assert` rides along as
an attachment. Push the suite twice and you have a retry chain, history,
and something to triage.

## 3. Open the report

Open <http://127.0.0.1:8080> in a browser:

- **Projects → demo → Test runs → local#1**: the run with live counters
  and the results tree, no report build step anywhere.
- Click the failed checkout test: the failure message, its steps, and
  the attached `checkout-debug.log`.
- The **report viewer** link on the run page opens the Allure-style
  report for the run, fed by synthesized data including cross-run
  history (rerun step 2 to see it).

## Next steps

- Wire your own suite into CI: [Send results from CI](send-results/ci.md)
- All ingest lanes (CLI, URL import, volumes): [Send results](send-results/index.md)
- The vocabulary (testrun, testcase, defect, signature): [Concepts](concepts.md)
- Keep the server running for a team: [Self-hosting](self-hosting/install.md)
- Every screen of the web UI and TUI: [Guides](guides/index.md)
