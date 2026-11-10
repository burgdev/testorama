# Serverless deploy: testo-server (headless, Postgres-only, fast-start)

## Why

The user: "spec the serverless version. I think we can drop sqlite there
as well (so no ui and web ui). maybe a testorama-srv. Anything else we
could drop? Needs to be optimized for fast startup." Target platforms:
Scaleway Serverless Containers (stateless, PORT=8080 injected, ~80
concurrent requests/instance, scale-to-zero, ephemeral FS) and
equivalents (Cloud Run, Container Apps).

## The binary: testo-server (the image stays testorama-srv)

USER RULING (naming): the thin flavor binaries share the SHORT prefix
as a family — `testo-client` <-> `testo-server` are siblings; the
deployable IMAGES carry the product name (`testorama`,
`testorama-srv`, `testorama-ui`). The binary inside the image and
the image name MAY differ. Bonus ergonomics: no-arg invocation = serve
(container-friendly ENTRYPOINT), `jobs` the explicit one-shot.

Same codebase, one build flavor (`just build srv` →
`cmd/testo-server`, build tag `srv`). DROPPED in this flavor — the
USER RULING (verbatim): "testo-server should drop everything not
needed for a serverless container (or any server serve (no ui) ... No
tui, no run, watch, upload and so on .. No sqlite":

1. **The embedded web UI** — no dist embed (nil distFS); `/` answers a
   JSON notice + redirect to `ui.external_url` when set (the hosted SPA
   rides security-gates SG-2's cross-site bearer mode). The
   synthesized DATA routes + the document API STAY (they are the
   SPA's API); the vendored awesome STATIC shell is the one
   borderline artifact (the SPA's compare view iframes it) — the
   closure audit decides: serve it from here or from the ui image.
2. **SQLite** — the modernc driver excluded (PG-only; serverless has
   ephemeral FS — a file DB is wrong there anyway). Boot REFUSES a
   sqlite:// DSN in this flavor with a clear error.
3. **The TUI** — bubbletea/lipgloss and the whole terminal client.
4. **The ENTIRE client command surface** — run, watch, upload, login,
   logout, whoami, credstore, the test/defect/triage query CLI family,
   admin CLI, config init/set, the `[cli]` cfgfile path: NOTHING
   client-side links. testo-server has exactly TWO modes: `serve`
   (no-arg default) and `jobs` (one-shot). Server-side ingest STAYS
   (tus receiving, zip batches, importfmt for remote-import jobs).
5. **The closure is GUARDED mechanically** (the testo-client
   thin_test.go precedent): a test asserts the binary links none of
   the dropped packages (import-graph check) and stays under the size
   budget — a future import that drags the TUI or the client commands
   back in FAILS the build.

Keep: everything server-side — the API, report synthesis + data
routes, SSE, tus, MCP, notifications, the ops jobs (below).

NAME (user floated `testo-api`): kept as `testo-server` — the
client/server sibling pairing is the stronger family shape, and the
`jobs` mode is not API-serving (an `api` name would under-describe).
One-sed rename if overruled.

## Runtime ruling: standard Go, NOT TinyGo

CONSIDERED, REJECTED (user round: "Can we use tinygo for the server
version?"): pgx/database-sql has no real TinyGo story; aws-sdk-go-v2 is
not TinyGo-shaped; SSE flushing/TLS/tus are exactly net/http's weakest
TinyGo corners; the synthesis engine is reflect-heavy JSON. Even
compiling would mean maintaining a SECOND runtime's quirks forever.
The cold-start math doesn't need it: process start of a Go binary is
tens of ms (never the bottleneck — image pull + sandbox are, both
cached); <=20MB vs ~8MB saves nothing that matters.

## Fast startup (the optimization law for this flavor)

- Target: **< 500 ms cold start to readyz** (measured; a startup test
  asserts the budget from a cold binary against a live PG).
- `-ldflags "-s -w"` + the drops above → target binary ≤ 20 MB.
- **Migrations OFF by default** (`--no-migrate` implied): a one-off
  deploy step (or the advisory-lock leader runs them once) — boot never
  waits on DDL.
- **Lazy heavy init**: DB pool + S3 client created on first use;
  healthz answers before them; readyz flips when the first probe
  succeeds (PG round-trip).
- Static distroless/scratch image, single COPY, no shell.
- Env-only config (no TOML file read on the cold path).

## Serverless-correctness (the real work — shared with plain HA)

1. **Cross-instance SSE**: the live hub subscribes via Postgres
   LISTEN/NOTIFY bridged from the existing outbox — ingest on instance
   A fans out to SSE clients on instance B. Single-instance deployments
   keep the in-process path (fast-path when only one listener).
2. **Jobs = a one-shot mode, not in-process (user round: "Should we
   use a serverless job for the jobs?")**: scale-to-zero means no
   resident leader — `serve` mode in this flavor DISABLES the
   in-process scheduler entirely (a pure request container). The same
   binary gains `testo-server jobs`: one full pass (migrations first,
   then gc + quota + audit-prune) → exit 0 — driven by ANY platform
   scheduler (Scaleway Serverless Jobs schedule, Cloud Scheduler →
   Run Job, k8s CronJob, plain cron). The advisory lock REMAINS as an
   overlap guard (cron firing mid-pass). The self-host full binary
   keeps the in-process scheduler unchanged.
3. **State audit**: live-run state and tus chunk state verified
   DB-backed (no in-memory ownership that a second instance can't
   see); anything found in-memory moves to the DB.
4. **SSE heartbeats** (platform request timeouts) + docs: min=1
   instance for prod latency-sensitive deploys; min=0 for dev.

## Deploy recipe (docs/how-to/serverless.md)

Scaleway Serverless Containers (canonical example) + Cloud Run parity:
managed PG + S3-compatible object storage, PORT env, healthz/readyz
probes, concurrency ≈ default, the srv image. The SPA deploys to static
hosting pointing at the container URL (cross-site bearer mode).

## Tasks

- [ ] 1. The srv build flavor: cmd/testorama-srv + tags (no UI embed,
      no sqlite driver) + the mechanical closure guard (thin_test precedent: import-graph + size budget); binary ≤ 20 MB
- [ ] 2. ui.external_url redirect + the JSON notice; env-only config
- [ ] 3. LISTEN/NOTIFY SSE bridge from the outbox (fast-path single listener)
- [x] 4. RULING: jobs = one-shot mode (serve disables the in-process scheduler; testorama-srv jobs runs one pass for any platform scheduler; advisory lock = overlap guard) — implementation task below
- [ ] 4b. Implement the jobs one-shot mode + serve-mode scheduler-off + the lock guard
- [ ] 5. Live-run/tus state audit → DB-backed where in-memory
- [ ] 6. SSE heartbeats; startup-budget test (< 500 ms to readyz)
- [ ] 7. Dockerfile.srv (distroless static) → ghcr.io/burgdev/testorama-srv (the -ui suffixed-repo precedent; same vX.Y.Z/X.Y/latest/edge tags) + docs/how-to/serverless.md
      + zensical nav
- [ ] 8. Review (sonnet-5.5), fix round, commit, archive

## Sequencing

After add-security-gates SG-2 (the cross-site bearer mode this rides);
items 3-5 are standalone HA wins and may land earlier opportunistically.

## Implementation rulings (the lane's delivered decisions)

Recorded verbatim-from-review so the archive carries them (task 5's
audit write-up and the size arithmetic included):

1. **Binary size: the review round re-measured — 43.39 MB for the
   flavor build** (`_build-srv`'s exact flags: overlay + `-s -w`,
   go1.27.3, 45,494,432 bytes), matching the original 43.4 MB ruling.
   The review's 47.53 MB reading reproduces as a stripped build WITHOUT
   the overlay — the SPA dist (~4 MB) riding along, exactly what the
   overlay exists to prevent; the shipped flavor never builds that way
   (`_build-srv`, Dockerfile.srv and the test twin all overlay). At
   50 MB the gate keeps 6.6 MB headroom on the honest number (and 2.5 MB
   even on the accidental no-overlay shape), so it stays — but a UI
   relink fits inside that headroom, which is why the review round
   added the EMBED gate (web embeds ZERO files under the overlay,
   `go list -f '{{len .EmbedFiles}}'` — srv_test.go + the `_build-srv`
   twin): an SPA-embed regression now fails mechanically, not by
   grams. The keep-list is the reason for the size: aws-sdk-go-v2 (S3
   storage) alone is ~16 MB, pgx ~3.7 MB, otel ~3 MB, the MCP endpoint
   ~1.4 MB — all explicitly KEPT by this proposal. The drops (sqlite
   driver, TUI/charm, SPA embed, client commands) landed exactly as
   ruled; the 20 MB figure predated the keep-list arithmetic. The
   mechanical closure guard stands (import-graph bans + the 50 MB size
   gate that trips on any single dropped-family relink: TUI +8-10 MB,
   sqlite driver +9-11 MB, SPA embed +5-15 MB) —
   `cmd/testorama-srv/srv_test.go` and the justfile `_build-srv` twin.
2. **No dist embed by build overlay.** The SPA embed lives in a
   gitignored, UNTAGGED generated file (`web/distembed_gen.go`), so a
   build tag cannot exclude it and the generator belongs to the web
   lane. `_build-srv` and Dockerfile.srv build with a `-overlay` that
   replaces the generated file with an empty `package web` — the
   flavor never embeds the UI, on any machine, without touching web/.
3. **The outbox bridge is trigger-fed.** A Postgres trigger
   (`event_outbox → pg_notify`) is installed at bridge start by
   idempotent, best-effort runtime DDL — the portable-SQL migration set
   cannot carry PG-only DDL (one set serves both dialects), and a
   managed PG that denies its app user DDL rights degrades to plain
   polling with one loud line (the bridge is a latency path; the poll
   loop remains the correctness path either way). NOTIFY is a WAKE-UP,
   never a transport: frames ride the outbox read (8 KB notify payload
   limits never see them).
4. **Task 5 audit findings: both planes already DB/file-backed.**
   Live-run state (lifecycle, counters, heartbeats) is database state —
   pinned by a two-instance test (run created on A, finished on B,
   reads finished on both). tus chunk state is file-backed (.info +
   data files) with the binding in the .info; the boot recovery pass
   re-feeds completed leftovers through the idempotent promote path,
   which makes cross-instance recovery work by construction (shared
   staging dir + PutIfAbsent/ON CONFLICT dedup) — pinned by tests incl.
   double-recovery. No in-memory ownership existed to move; the
   recovery law from e90d4c5 is untouched and its suite stays green.
   One serverless gap found and closed: serve runs no tus janitor in
   this flavor, so the `jobs` pass sweeps staging
   (`server.SweepTusStaging`, extracted from the plane, one
   implementation).
5. **`jobs` pass scope**: the registry's recurring set at pass time =
   gc + audit-prune + quota + analytics-rollup (analytics-reconcile
   stays the operator's on-demand full pass). Notification digest,
   snapshot writer and schedule tick remain worker-role lanes of the
   full binary — dormant on a pure serverless fleet (documented in the
   how-to).
