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

# Docs: preview the Zensical site (docs change installs it in CI)
docs:
    @command -v zensical >/dev/null && zensical serve -f docs/mkdocs.yml || echo "zensical not installed — see docs/README.md"

# Everything CI runs
ci: fmt lint test build
