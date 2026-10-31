## 1. Foundation

- [x] 1.1 go mod init, .gitignore extensions (bin/, web/node_modules, docs/_site), golangci-lint config
- [x] 1.2 cmd/testorama main with version flag; internal/version from build info
- [x] 1.3 justfile: build, test, lint, run, fmt, ci tasks (integration-first test wiring)
- [x] 1.4 Dockerfile multi-stage (golang:alpine → distroless/static) + .dockerignore

## 2. Structure & CI

- [x] 2.1 internal/ package skeleton (server, ingest, storage, query, live, auth, config, plugins, reports, obs) with doc.go placeholders
- [x] 2.2 GitHub Actions workflow: just ci on PR (Go cache, golangci-lint action)
- [x] 2.3 sdk/ skeleton with Apache-2.0 header policy + plugins/ layout + README

## 3. Docs skeleton

- [x] 3.1 Zensical init (zensical.yml, nav, material look), Diátaxis sections + index
- [x] 3.2 `just docs` task; docs build added to CI (warnings-as-errors later, in docs change)

## 4. Verification

- [x] 4.1 `just ci` green locally (build+lint+placeholder integration test booting main)
- [x] 4.2 Commit (subject: "Bootstrap project skeleton, just tasks, Dockerfile, CI, docs skeleton")
