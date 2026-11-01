## 1. Agent

- [x] 1.0 scripts/ci-upload.sh: minimal bash watcher+uploader (curl+zip only): poll dir,
      batched zip upload, X-Launch-Ref, finish on exit, retry/backoff, --once mode for
      non-watch batch; documented in the CI how-tos; tested via bats or e2e shell test
- [x] 1.1 agent cmd (advanced option): watch (fsnotify+poll fallback), debounce/batching,
      launch ref handling, heartbeats, explicit finish, retry/backoff, offline queue
- [x] 1.2 publish hardening: zip/multipart streaming, resume on failure, exit codes for CI

## 2. Volume watcher & packaging

- [ ] 2.1 Server-side watcher dirs + mapping config + quarantine integration
- [x] 2.2 GitHub Action (action.yml) + Jenkins step docs + quickstart snippet

## 3. Tests & commit

- [ ] 3.1 Integration: end-to-end live run via agent against a real server (spawn runner
      script writing allure files), volume-watcher e2e incl. simulated slow writes
- [ ] 3.2 Dual review, fix, commit
- [ ] 2.9 Cross-compile matrix green: linux/amd64, linux/arm64, darwin/amd64,
      darwin/arm64, windows/amd64 (GOOS/GOARCH build in justfile `release` task);
      watch path documented per-OS (fsnotify backends + poll fallback)
