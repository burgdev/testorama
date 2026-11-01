# testorama — canonical developer entry point (openspec change: bootstrap-project)

default: build

# Build the static binary into bin/
build:
    go build -trimpath -ldflags="-s -w" -o bin/testorama ./cmd/testorama

# Run all tests (integration-first, race detector on — matches CI).
# -timeout 20m: the server package's full integration suite under -race
# runs 7-10 min on CI-class hardware — the 10m default flakes there.
test:
    go test ./... -race -count=1 -timeout 20m

# Lint (golangci-lint if installed, otherwise go vet)
lint:
    @command -v golangci-lint >/dev/null && golangci-lint run ./... || go vet ./...

# Format every Go file we own (root module + future plugin/sdk modules)
fmt:
    @find cmd internal sdk plugins -type f -name '*.go' -print0 2>/dev/null | xargs -0 -r gofmt -w

# Run server locally (once implemented)
run *args: build
    ./bin/testorama {{args}}

# Live watch CLI: watch a results dir and stream batches (the advanced Go
# lane; scripts/ci-upload.sh is the zero-dependency default CI path)
watch *args: build
    ./bin/testorama watch {{args}}

# Batch upload: zip a results dir, upload once, print counters, exit
upload *args: build
    ./bin/testorama upload {{args}}

# Zero-dependency CI uploader (bash+curl+zip) — flags pass through
ci-upload *args:
    ./scripts/ci-upload.sh {{args}}

# Agent/publish/CI-script integration tests only (spawn a real server)
e2e: build
    go test ./cmd/testorama -run '^TestE2E' -count=1 -v -timeout 5m

# Build the container image
docker tag="testorama:dev":
    docker build -t {{tag}} .

# Docs: preview the Zensical site (uv-managed dev dependency).
# Optional port arg (just docs 8123); default picks a free port automatically.
docs port="":
    @port="{{port}}";     if [ -z "$port" ]; then port=$(uv run python -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()'); fi;     echo "docs: serving on http://127.0.0.1:$port";     uv run zensical serve -f docs/zensical.toml --dev-addr 127.0.0.1:$port

# Docs: strict build (CI gate, add-documentation-site)
docs-build:
    uv run zensical build -f docs/zensical.toml --strict

# Everything CI runs
ci: fmt lint test build

# Regenerate api/openapi-v1.json (the committed OpenAPI artifact, spec 10).
# The golden test (internal/server/openapi_test.go) fails CI on drift.
openapi:
    go run ./cmd/testorama openapi > api/openapi-v1.json

### demo ### — runnable example suite + live agent lane (openspec: add-demo-examples)
#
# One command from clean clone to a finished, queryable launch: `just demo-all`
# (docs/how-to/demo.md). Auth story: TESTORAMA_AUTH=none on a loopback bind
# (spec 08 dev mode — the server refuses that mode on non-loopback binds),
# so the agent needs no key. Override the port with DEMO_PORT=18080.

demo_port := env_var_or_default("DEMO_PORT", "8080")
demo_base := "http://127.0.0.1:" + demo_port

# Build + start the demo server in the background (sqlite + fs storage under
# .demo/, auth-free loopback). Idempotent: re-runs reuse a live server.
demo-serve:
    @mkdir -p .demo
    @if [ -f .demo/serve.pid ] && kill -0 $(cat .demo/serve.pid) 2>/dev/null; then \
        echo "demo: server already running (pid $(cat .demo/serve.pid)) at {{demo_base}}"; \
        exit 0; \
    fi
    @go build -o .demo/testorama ./cmd/testorama
    @echo "demo: starting server at {{demo_base}} — auth=none (loopback only), sqlite+fs under .demo/, log .demo/serve.log"
    @(TESTORAMA_ADDR=127.0.0.1:{{demo_port}} \
        TESTORAMA_DB=sqlite://.demo/testorama.db \
        TESTORAMA_STORAGE=fs://.demo/data \
        TESTORAMA_AUTH=none \
        ./.demo/testorama serve >> .demo/serve.log 2>&1 & echo $! > .demo/serve.pid)
    @for i in $(seq 1 60); do \
        curl -sf {{demo_base}}/healthz >/dev/null 2>&1 && { echo "demo: server ready ({{demo_base}}/healthz)"; exit 0; }; \
        sleep 0.25; \
    done; \
    echo "demo: server did not become ready — check .demo/serve.log" >&2; exit 1

# Run the example suite once, local only (no server, no upload). Fails by
# design: the suite ships a deterministic failure palette (docs/how-to/demo.md).
demo-tests:
    @cd examples/python && uv sync && uv run pytest

# Live lane: agent watches the results dir while pytest runs (batches upload
# as they land), then the agent flushes + finishes the launch. Leaves the
# server running so the report viewer stays browsable.
demo-live: demo-serve
    @if [ -f .demo/agent.pid ] && kill -0 $(cat .demo/agent.pid) 2>/dev/null; then \
        echo "demo: stopping stale watcher (pid $(cat .demo/agent.pid)) from a previous run"; \
        kill -TERM $(cat .demo/agent.pid) 2>/dev/null || true; \
        for i in $(seq 1 40); do kill -0 $(cat .demo/agent.pid) 2>/dev/null || break; sleep 0.25; done; \
    fi
    @echo "demo: fresh results dir + deps"
    @rm -rf examples/python/.allure-results && mkdir -p examples/python/.allure-results
    @cd examples/python && uv sync
    @echo "${DEMO_LAUNCH_REF:-demo-$(date +%Y%m%d%H%M%S)}" > .demo/launch-ref
    @./.demo/testorama watch --api-url {{demo_base}} --project demo \
        --launch-ref $(cat .demo/launch-ref) --title "Python demo suite" \
        --results-dir examples/python/.allure-results > .demo/agent.log 2>&1 \
        & echo $! > .demo/agent.pid
    @echo "demo: agent live (pid $(cat .demo/agent.pid)) watching examples/python/.allure-results — log .demo/agent.log"
    @curl -sN --max-time 300 {{demo_base}}/api/v1/events > .demo/sse.log 2>&1 & echo $! > .demo/sse.pid
    @cd examples/python && DEMO_SEED="${DEMO_SEED:-3}" uv run pytest || echo "demo: pytest reported failures (the demo suite ships them on purpose)"
    @echo "demo: letting the watcher batch-upload everything (settle 0.3s + debounce 0.5s + rerun delay)…"
    @sleep 3
    @kill -TERM $(cat .demo/agent.pid) 2>/dev/null || true
    @echo "demo: sent SIGTERM — agent flushing tail + finishing launch (graceful shutdown path)"
    @for i in $(seq 1 120); do \
        kill -0 $(cat .demo/agent.pid) 2>/dev/null || break; \
        sleep 0.25; \
    done
    @LID=$(grep -o 'launchId=[^ ]*' .demo/agent.log | head -1 | cut -d= -f2); \
        state=$(curl -sf {{demo_base}}/api/v1/projects/demo/launches/$LID); \
        echo "demo: launch $LID → $(echo "$state" | uv run --project examples/python python -c 'import json,sys; d=json.load(sys.stdin)["data"]; print(d["lifecycle"], d.get("verdict",""))')"; \
        echo "demo: report viewer → {{demo_base}}/report-viewer/$LID/"

# Full tour: live run + SSE evidence + counter check + viewer URL.
# Expected: passed=9 failed=2 broken=1 skipped=1 total=13 (+flaky=1 when the
# seeded strike hits and a rerun passes; DEMO_SEED defaults to 3 in demo-live
# so the default run is deterministic). pytest prints "3 failed" = these
# failed+broken; allure-pytest separates the vocabularies.
demo-all: demo-live
    @LID=$(grep -o 'launchId=[^ ]*' .demo/agent.log | head -1 | cut -d= -f2); \
        curl -sf {{demo_base}}/api/v1/projects/demo/launches/$LID \
        | uv run --project examples/python python -c 'import json,sys; d=json.load(sys.stdin)["data"]; c=d["counters"]; print("demo: counters  passed=%d failed=%d broken=%d skipped=%d flaky=%d total=%d (verdict: %s)" % (c["passed"],c["failed"],c["broken"],c["skipped"],c["flaky"],c["total"],d.get("verdict","?")))'
    @kill $(cat .demo/sse.pid) 2>/dev/null || true
    @echo "demo: SSE sample (first frames, .demo/sse.log):"; head -6 .demo/sse.log 2>/dev/null || echo "  (no frames captured — see docs/how-to/demo.md > troubleshooting)"
    @echo "demo: done — browse the viewer URL above or stop everything with: just demo-clean"

# Stop server/agent/SSE capture and wipe all demo state.
demo-clean:
    @for p in .demo/serve.pid .demo/agent.pid .demo/sse.pid; do \
        if [ -f $p ]; then kill $(cat $p) 2>/dev/null || true; fi; \
    done
    @rm -rf .demo examples/python/.allure-results
    @echo "demo: removed .demo/ and examples/python/.allure-results"
