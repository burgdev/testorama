# CI recipes for Testorama (one file per system)

These are the recipes the docs embed (docs/send-results/ci.md). Each
file carries one snippet, `upload`: fetch the bash uploader
`scripts/testo.sh` from the Testorama repository by a pinned tag (the
GitHub Actions recipe pins the composite action that wraps it, `@<tag>`)
and upload the finished results directory in one batch after the suite,
whether the suite passed or failed.

Every recipe publishes a results directory into a Testorama project and
relies on the server's idempotent ingest, so re-running a job is always
safe. The testrun ref is (job, build) so retries converge on the same
test run.

The server side of these recipes: docs/send-results/ci.md
