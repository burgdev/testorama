# CI recipes for Testorama (one file per system)
#
# These are the recipes the docs embed (docs/send-results/ci.md).
# Every recipe publishes a results directory into a Testorama project
# and relies on the server's idempotent ingest, so re-running a job is
# always safe. The testrun ref is (job, build) so retries converge on
# the same test run.
#
# Files:
#   github-actions.yml  the composite action from the Testorama repo
#   gitlab-ci.yml       the zero-binary bash lane (testo.sh)
#   Jenkinsfile         a pipeline with a post-block batch upload
#
# The server side of these recipes: docs/send-results/ci.md
