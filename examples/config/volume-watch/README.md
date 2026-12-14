# The volume-watcher wiring: Testorama watches a directory the CI job
# writes into (shared filesystem), no client software on the CI side.
# Embedded from docs/send-results/volume.md.
#
# Files:
#   volumes.yaml        the server-side mapping (config dir)
#   docker-compose.yml  the shared-volume compose stack
#
# The server side of this wiring: docs/send-results/volume.md
