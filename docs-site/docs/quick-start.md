import Tabs from '@theme/Tabs'
import TabItem from '@theme/TabItem'

# Quick start

Your first test run in Testorama, in under five minutes: start a server,
push a real pytest suite into it with one command, open the report. No
config file, no database setup, no report build step.

You need a terminal, [uv](https://docs.astral.sh/uv/getting-started/installation/)
(the Python runner the example suite uses), and either Docker or the
release binary.

## 1. Start a server

<Tabs>
<TabItem value="release-binary" label="Release binary">


Download the archive for your platform from the
[releases page](https://github.com/burgdev/testorama/releases) (every
release publishes its archives there — a prerelease as a GitHub
prerelease, marked pre-release and never `latest` — under its container
images' tag; or use the Docker tab or build from source), unpack it, and
start the server:

```console
$ ./testorama serve --addr 127.0.0.1:8080
testorama: serving on http://127.0.0.1:8080 (db=sqlite storage=fs auth=none)
```

</TabItem>
<TabItem value="docker" label="Docker">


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
    ghcr.io/burgdev/testorama:v0.1.0-alpha.4 serve
```

**Tag policy:** prereleases (`vX.Y.Z-alpha.N`, `-beta.N`, `-rc.N`) publish
their exact tag only; `:edge` updates from `main` after a
`BUILD:docker`-labeled merge (or a manual `add_edge` workflow run);
`:latest` and `X.Y` are published from the first stable `vX.Y.Z` release.

`:edge` tracks `main` (it is rebuilt when a merge carries the
`BUILD:docker` label), so it is the image to run when following these
pages between releases; a tag runs the code of its release.

The container must bind `0.0.0.0` for the port mapping to see it, and
auth is off for this local trial, so the port is published to your
loopback only (`-p 127.0.0.1:8080:8080`). For anything beyond a local
trial see [Install](self-hosting/install.md).

</TabItem>
</Tabs>

Either way the server is now on [http://127.0.0.1:8080](http://127.0.0.1:8080): SQLite, files on
disk, no auth (loopback-only by design). Migrations run automatically at
boot; there is no extra setup step to forget.

## 2. Push a real test suite

Testorama ships an example pytest suite: 21 test items covering every
result status (stable passes, deliberate failures, broken tests, a skip,
a flaky test with retries), a parameterized matrix, deep step trees, and
attachments of every flavor. The failures are shipped on purpose, so your
very first run has something to triage.

Open a second terminal, in the directory where you unpacked the
release, and put the binary on `PATH` for this session (Docker users:
the container is only the server; the release archive's `testorama`
binary is the client):

<Tabs>
<TabItem value="bash-zsh" label="bash / zsh">


```console
$ cd /where/you/unpacked/the/release
$ export PATH="$PWD:$PATH"
```

</TabItem>
<TabItem value="powershell" label="PowerShell">


```powershell
PS> cd C:\where\you\unpacked\the\release
PS> $env:Path += ";$pwd"
```

</TabItem>
</Tabs>

Now grab the repo (it only carries the example; you are not building
anything) and wrap the suite with `testorama run`, the same command a
CI job uses:

```console
$ git clone --depth 1 https://github.com/burgdev/testorama && cd testorama
$ testorama run -a http://127.0.0.1:8080 -p demo -R "local#1" \
    -d examples/demo/tests/python/.allure-results \
    -- uv run --directory examples/demo/tests/python pytest
testorama run — uv run --directory examples/demo/tests/python pytest
watching …/examples/demo/tests/python/.allure-results → http://127.0.0.1:8080 (project demo, ref local#1)
testorama run: project project=demo source=flag or env
testorama run: testrun testrunId=run_01M7… lifecycle=live
… pytest runs the 21-item suite; the deliberate failures and setup error print their tracebacks …
=============== 4 failed, 15 passed, 1 skipped, 1 error in 0.28s ===============
testorama run: globals message=captured exit code + output tail as run-level globals artifacts=3 testrunId=run_01M7…
testorama run: uploaded 63 files in 2 batches
testorama run: finish testrunId=run_01M7… lifecycle=finished verdict=failed counters=passed=15 failed=3 broken=2 skipped=1 unknown=0 total=21 flaky=0
testorama run: exit exitCode=1 signaled=false signal=0 durationMs=763
exit code 1 after 763ms
```

What just happened:

- A test run `local#1` was created in a new `demo` project (first ingest
  auto-provisions the project), results streamed in live while pytest
  ran, and the run finished with the suite's exit code. The `exit code 1`
  is the suite's own failure, passed through.
- pytest's `4 failed` + `1 error` = Testorama's `3 failed + 2 broken` (allure-pytest
  separates assertion failures from unexpected exceptions and fixture setup errors). The flaky
  test drew a pass in this run (`flaky=0`); when its dice strike, the
  failed attempt and its passing retry collapse into one case flagged
  `flaky`. Re-running the same command (same `-R local#1`) adds attempts
  to the same run as retries, which is how you catch it.

The suite needs no Testorama-specific code. Its whole wiring is one
pytest flag in `examples/demo/tests/python/pyproject.toml`:

```toml
--8<-- "examples/demo/tests/python/pyproject.toml:quickstart"
```

That `--alluredir` flag makes pytest write one JSON file per test into
`.allure-results/` (the Allure results format every Testorama client
reads), and `testorama run` watches that directory and uploads as files
appear.

The suite's deliberate failure looks like this in
`examples/demo/tests/python/test_demo.py` (embedded, not retyped):

```python
--8<-- "examples/demo/tests/python/test_demo.py:quickstart"
```

The cart helper forgets to multiply by quantity, the assertion catches
it, and the debug log attached right above the `assert` arrives as an
attachment.

## 3. Open the report

Open [http://127.0.0.1:8080](http://127.0.0.1:8080) in a browser:

- **Projects → demo → Test runs → local#1** opens the report: live
  counters, the results tree, no report build step anywhere.
- Click the failed checkout test: the failure message, its steps, and
  the attached `checkout-debug.log`.
- **Open in Allure** (the ⋮ menu) opens the embedded Allure report for
  the same run: the same data in the upstream rendering.

Want cross-run history in the report? Run the suite a second time as a
second run, with a new ref:

```console
$ testorama run -a http://127.0.0.1:8080 -p demo -R "local#2" …   # same command, new ref
```

(The ref names the run. Reusing `local#1` would add retries to the
first run instead of starting a new one; `local#2` starts a fresh run,
and the History tab of any test now spans both.)

## Next steps

- Wire your own suite into CI: [Send results from CI](send-results/ci.md)
- Every way to send results (CLI, URL import, volumes): [Send results](send-results/index.md)
- The vocabulary (testrun, testcase, defect, signature): [Concepts](concepts.md)
- Keep the server running for a team: [Set up for your team](self-hosting/set-up-for-your-team.md)
- Every screen of the web UI and TUI: [Guides](guides/index.md)

A note on spelling: these docs usually type `testo`, a shell alias for
the same binary (`alias testo=testorama` in bash or zsh, `Set-Alias
 testo testorama` in PowerShell). Add it once if you prefer the short
form; every command works the same either way.
