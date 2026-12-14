# CI recipes for Testorama (one file per system)

These are the recipes the docs embed (docs/send-results/ci.md). Each
file carries two snippets: `run`, the default recipe (download the
thin `testo-client` binary and wrap the test command with `testo
run`), and `fallback`, the zero-install path through
scripts/testo.sh (bash, zip, curl or wget).

Every recipe publishes a results directory into a Testorama project
and relies on the server's idempotent ingest, so re-running a job is
always safe. The testrun ref is (job, build) so retries converge on
the same test run.

The server side of these recipes: docs/send-results/ci.md
