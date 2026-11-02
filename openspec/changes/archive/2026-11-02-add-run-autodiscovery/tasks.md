## 1. Project autodiscovery (run/watch/upload)

- [x] 1.1 Resolution order `-p` > `TESTORAMA_PROJECT` > `[cli] project`
      > git toplevel basename (slugified) > cwd basename + notice;
      output names the discovered project and its source
- [x] 1.2 `upload` refuses the git/cwd fallbacks (error asks for
      `--project`, names the repo and the slug it would use); `--project-`
      explicitly opts in
- [x] 1.3 Slugifier: lowercase, `[^a-z0-9-]` → `-` (matches the
      `[cli] project` validation shape)

## 2. Results-dir discovery (`testo run` without -d)

- [x] 2.1 Child starts immediately; bounded walk (~1s cadence, ≤60s
      budget + short post-exit window) of the `[cli] discovery_root`
      (default cwd), ANY depth below it, skipping
      .git/node_modules/vendor/target/.venv but NOT hidden dirs
- [x] 2.2 Fresh-file ranking: only `*-result.json` / `*-attachment.*`
      with mtime ≥ run start count; most fresh wins, tie → shallowest;
      stale-only dirs never win and are named in the failure; second-dir
      notice after latch; `-d .` still pins the cwd
- [x] 2.3 On latch the dir becomes the watched root (pre-latch files
      upload via the first scan); live loop starts at latch; post-exit
      latch allowed; nothing found → non-zero exit naming stale
      candidates

## 3. env_file (volume-watcher parity)

- [x] 3.1 `KEY=VALUE` parser (comments, first `=`, trimmed, empty
      present-but-empty) + `{KEY}` expansion in `--testrun-ref` /
      `--title` (missing/empty keys stay literal + warning)
- [x] 3.2 Properties ride the testrun: run merges into
      `environment.properties` at latch/pin AND re-merges at finish
      (adapter rewrites tolerated); watch merges into the watched dir;
      upload merges/synthesizes the entry in the zip (batch + tus lane)

## 4. Tests + docs

- [x] 4.1 Unit: slugify, precedence (+ refusal), env parser/template,
      discovery snapshot/ranking/latch/stale/second-dir/failure-message
      with real temp dirs and real written files (hidden dirs included)
- [x] 4.2 e2e: dogfood suite through `testo run` with NO -p and NO -d
      inside the git repo (assert slugified project, latched hidden
      nested `.allure-results`, env-file properties + `ci.exit_code`
      land via REST); upload refusal (+ `--project-` opt-in)
- [x] 4.3 docs/how-to/cli.md: resolution order, discovery walkthrough,
      refusal semantics, `[cli]` pointer
