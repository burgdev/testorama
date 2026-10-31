## 1. Agent

- [ ] 1.1 agent cmd: watch (fsnotify+poll fallback), debounce/batching, launch ref handling,
      heartbeats, explicit finish, retry/backoff, offline queue
- [ ] 1.2 publish hardening: zip/multipart streaming, resume on failure, exit codes for CI

## 2. Volume watcher & packaging

- [ ] 2.1 Server-side watcher dirs + mapping config + quarantine integration
- [ ] 2.2 GitHub Action (action.yml) + Jenkins step docs + quickstart snippet

## 3. Tests & commit

- [ ] 3.1 Integration: end-to-end live run via agent against a real server (spawn runner
      script writing allure files), volume-watcher e2e incl. simulated slow writes
- [ ] 3.2 Dual review, fix, commit
