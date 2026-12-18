# CI recipes for Testorama (one file per system)

These are the recipes the docs embed (docs/send-results/ci.md). Each
file carries its snippets, one recipe each, under one pinned tag
(`TESTORAMA_TAG`, in every recipe that names it):

- `upload` — fetch the bash uploader `scripts/testo.sh` from the Testorama
  repository by a pinned tag (the GitHub Actions recipe pins the composite
  action that wraps it, `@<tag>`) and upload the finished results directory
  in one batch after the suite, whether the suite passed or failed.
- `run` — download the thin client `testo-client` from the tag's GitHub
  prerelease (`releases/download/<tag>/testo-client_<version>_…`) and wrap
  the suite with `testo run`: results upload live, and the test run finishes
  with the suite's exit code.
- `image` (GitLab alone) — the client image `ghcr.io/burgdev/testorama-client`
  as the job image: nothing to download; the entrypoint is overridden, as
  the runner passes the job's script to a shell.

Every recipe publishes a results directory into a Testorama project and
relies on the server's idempotent ingest, so re-running a job is always
safe. The testrun ref is (job, build) so retries converge on the same
test run.

The server side of these recipes: docs/send-results/ci.md
