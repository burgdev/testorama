# testorama — canonical developer entry point (openspec change: bootstrap-project)

default: build

# Build the static binary into bin/
build:
    go build -trimpath -ldflags="-s -w" -o bin/testorama ./cmd/testorama

# Run all tests (integration-first, race detector on — matches CI)
test:
    go test ./... -race -count=1

# Lint (golangci-lint if installed, otherwise go vet)
lint:
    @command -v golangci-lint >/dev/null && golangci-lint run ./... || go vet ./...

# Format every Go file we own (root module + future plugin/sdk modules)
fmt:
    @find cmd internal sdk plugins -type f -name '*.go' -print0 2>/dev/null | xargs -0 -r gofmt -w

# Run server locally (once implemented)
run *args: build
    ./bin/testorama {{args}}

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
