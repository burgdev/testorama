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
[releases page](https://github.com/burgdev/testorama/releases),
unpack it, and start the server:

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
    ghcr.io/burgdev/testorama:latest serve
```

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

Testorama ships an example pytest suite: 16 test items covering every
result status (stable passes, a deliberate failure, a broken test, a skip,
a flaky test with retries), a parameterized matrix, and attachments of
every flavor. The failures are shipped on purpose, so your very first run
has something to triage.

These docs type `testo`, the short alias for the `testorama` binary.
Aliases belong to your shell — no installer creates one — so provision
it once, in the terminal you will send results from, pointing wherever
the binary lives (serving via Docker? The container is only the
server; download the release archive — its `testorama` binary is the
client):

<Tabs>
<TabItem value="bash-zsh" label="bash / zsh">


```console
$ cd /where/you/unpacked/the/release
$ export PATH="$PWD:$PATH"
$ alias testo=testorama       # add to ~/.bashrc or ~/.zshrc to keep it
```

</TabItem>
<TabItem value="powershell" label="PowerShell">


```powershell
PS> cd C:\where\you\unpacked\the\release
PS> $env:Path += ";$pwd"
PS> Set-Alias testo testorama # add to $PROFILE to keep it
```

</TabItem>
</Tabs>

Now grab the repo (it only carries the example; you are not building
anything) and wrap the suite with `testo run`, the same command a CI
job uses:

```console
$ git clone --depth 1 https://github.com/burgdev/testorama && cd testorama
$ testo run -a http://127.0.0.1:8080 -p demo -R "local#1" \
    -d examples/demo/tests/python/.allure-results \
    -- uv run --directory examples/demo/tests/python pytest
testorama run — uv run --directory examples/demo/tests/python pytest
watching …/examples/demo/tests/python/.allure-results → http://127.0.0.1:8080 (project demo, ref local#1)
testorama run: project project=demo source=flag or env
testorama run: testrun testrunId=run_01M7… lifecycle=live
… pytest runs the 16-item suite; the three deliberate failures print their tracebacks …
=================== 3 failed, 12 passed, 1 skipped in 0.07s ====================
testorama run: globals message=captured exit code + output tail as run-level globals artifacts=3 testrunId=run_01M7…
testorama run: uploaded 51 files in 2 batches
testorama run: finish testrunId=run_01M7… lifecycle=finished verdict=failed counters=passed=12 failed=2 broken=1 skipped=1 unknown=0 total=16 flaky=0
testorama run: exit exitCode=1 signaled=false signal=0 durationMs=763
exit code 1 after 763ms
```

What just happened:

- A test run `local#1` was created in a new `demo` project (first ingest
  auto-provisions the project), results streamed in live while pytest
  ran, and the run finished with the suite's exit code. The `exit code 1`
  is the suite's own failure, passed through.
- pytest's `3 failed` = Testorama's `2 failed + 1 broken` (allure-pytest
  separates assertion failures from unexpected exceptions). The flaky
  test drew a pass in this run (`flaky=0`); when its dice strike, the
  failed attempt and its passing retry collapse into one case flagged
  `flaky` — rerun `testo run` a few times to catch it.

The suite needs no Testorama-specific code. Its whole wiring is one
pytest flag in `examples/demo/tests/python/pyproject.toml`:

```toml
<!-- FROZEN-SNAPSHOT: inlined from examples/demo/tests/python/pyproject.toml" section quickstart as of 2026-11-09; live includes are forbidden in versioned pages -->
```text
addopts = "--alluredir=.allure-results"
testpaths = ["."]
# --8<-- 
```
```

That `--alluredir` flag makes pytest write one JSON file per test into
`.allure-results/` (the Allure results format every Testorama lane
ingests), and `testo run` watches that directory and uploads as files
appear. If your install uses spaces, a first push can also name where
the new project lands: `--space <slug-or-id>` on `run`, `watch` and
`upload` (without it, an identity belonging to exactly one space
defaults there; several spaces without a choice is an honest error
naming them — see [the CLI page](send-results/cli.md#landing-a-new-project-in-a-space)).

The suite's deliberate failure looks like this in
`examples/demo/tests/python/test_demo.py` (embedded, not retyped):

```python
<!-- FROZEN-SNAPSHOT: inlined from examples/demo/tests/python/test_demo.py" section quickstart as of 2026-11-09; live includes are forbidden in versioned pages -->
```text
@allure.epic("Demo")
@allure.feature("Checkout")
@allure.story("Totals")
@allure.severity(allure.severity_level.CRITICAL)
def test_checkout_total_is_summed():
    cart = _fake_cart()
    expected = sum(item["qty"] * item["price_cents"] for item in cart)  # 6797
    actual = _fake_total_cents(cart)  # 5888: qty ignored
    allure.attach(
        f"cart={cart!r}\nexpected_total_cents={expected}\nactual_total_cents={actual}\n",
        name="checkout-debug.log",
        attachment_type=allure.attachment_type.TEXT,
    )
    assert actual == expected, f"checkout total {actual} != expected {expected} (qty ignored?)"
# --8<-- 
```
```

The cart helper forgets to multiply by quantity, the assertion catches
it, and the debug log attached right above the `assert` rides along as
an attachment. Push the suite twice and you have a retry chain, history,
and something to triage.

## 3. Open the report

Open [http://127.0.0.1:8080](http://127.0.0.1:8080) in a browser:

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
