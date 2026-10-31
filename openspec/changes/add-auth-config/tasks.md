## 1. Auth

- [ ] 1.1 API keys CRUD (admin), hashing, scopes, version pin field, audit rows
- [ ] 1.2 resource:action middleware + project scoping + bootstrap admin token + auth modes
- [ ] 1.3 Wire middleware into all existing endpoints; rate-limit stub per key

## 2. Config

- [ ] 2.1 Config loader: dir/env/DB precedence, validation, hot reload (fsnotify+polling),
      boot-critical marking, reload audit + alarm events
- [ ] 2.2 Settings service (secret-typed write-only), export/import (PoC format), doctor
      basics (bind guard, storage reachability, drift flag)

## 3. Tests & commit

- [ ] 3.1 Integration: full key lifecycle incl. revocation, cross-project isolation,
      invalid-config reload keeps last-good, export excludes secrets, loopback guard
- [ ] 3.2 Dual review, fix, commit
