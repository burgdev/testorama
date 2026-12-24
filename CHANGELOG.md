<!-- Auto generated. Run 'GITHUB_TOKEN=… git-cliff --config cliff.toml -o CHANGELOG.md' -->

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),

and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Per-surface changelogs (API, CLI, plugin, web) live in changelogs/ and on the docs site.

## [0.1.0-alpha.7] - 2026-12-24

> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v0.1.0-alpha.7, images tagged v0.1.0-alpha.7

> Notes for this pre-release: the storage work a report from the alpha.5 test asked for is complete. Every file under 64 KiB in an upload batch (results and small attachments alike) is stored as one object per batch instead of one per file — on a test against a real S3, 53 objects where the earlier layout wrote 2,404; `limits.pack_ceiling_kb` sets the size and `0` turns packing off, and runs uploaded before this version stay readable. The server limits how many storage writes run at once (`TESTORAMA_STORAGE_MAX_INFLIGHT`, default 8) and how long each may take, retries with back-off, and answers a slow storage with 429 and `Retry-After` instead of failing a batch; an accepted batch now outlives its client's request, and a server shutting down under one answers 503 `shutting-down` with `Retry-After`, never an internal error. `testo-client run` and `testo-client watch` honour both answers and adapt the live batch size: it starts at 50 files, doubles while the server answers within two seconds up to `--batch-files` (now 500 by default, was 50), and halves on a 429. Prometheus metrics per storage operation and per batch, and a warning when the p95 of a minute's S3 requests exceeds one second, are new. Also: an Allure 2 run's set-up and tear-down steps, statuses, messages and attachments now reach the report (the `*-container.json` files are read; pytest included), for live uploads and URL imports alike — for runs uploaded from this version on; earlier runs are not back-filled. Known: an attachment removed from the storage behind the ledger's back stays listed until a read or the nightly sweep flags it, and in that window the embedded Allure report's own download still saves the server's not-found answer as the file without saying so (the app's attachment views do say so; a reload after five minutes shows the row as missed).

#### 🚀 Features
- Store an upload batch's files as one object instead of one per file
- Read the Allure 2 container files: a test's set-up and tear-down steps reach the report
#### 🐛 Fixes
- Keep a slow object storage from failing uploads: a write limit, per-request budgets, retries and 429 with Retry-After
[0.1.0-alpha.7]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.6..v0.1.0-alpha.7

## [0.1.0-alpha.6] - 2026-12-23

> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v0.1.0-alpha.6, images tagged v0.1.0-alpha.6

#### 🐛 Fixes
- Keep one run of a job on one instance ([#76](https://github.com/burgdev/testorama/pull/76))

[0.1.0-alpha.6]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.5..v0.1.0-alpha.6

## [0.1.0-alpha.5] - 2026-12-22

> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v0.1.0-alpha.5, images tagged v0.1.0-alpha.5

#### 🚀 Features
- Link a project to its Git repository so commit, branch and merge-request links work ([#67](https://github.com/burgdev/testorama/pull/67))
- Declare projects in a configuration file that a platform can keep in Git ([#70](https://github.com/burgdev/testorama/pull/70))
- Add a Helm chart whose defaults match the Kubernetes page, with a CI gate ([#66](https://github.com/burgdev/testorama/pull/66))

#### 🐛 Fixes
- Read the session cookie on the report viewer's mounts and stop the single sign-on loop ([#71](https://github.com/burgdev/testorama/pull/71))
- Fix the analytics rollup failing on Postgres when no promoted key is set ([#72](https://github.com/burgdev/testorama/pull/72))

[0.1.0-alpha.5]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.4..v0.1.0-alpha.5

## [0.1.0-alpha.4] - 2026-12-21

> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v0.1.0-alpha.4, images tagged v0.1.0-alpha.4

#### 🚀 Features
- Keep the hosted MCP sessions in the database so replicas share them ([#56](https://github.com/burgdev/testorama/pull/56))
- Move the single sign-on state into the database with the verifier sealed ([#47](https://github.com/burgdev/testorama/pull/47))

#### 🐛 Fixes
- Measure a job's lease from its write and release it once the job is removed ([#65](https://github.com/burgdev/testorama/pull/65))
- Keep the page the reader asked for when a sign-in redirect fires before navigation settles ([#61](https://github.com/burgdev/testorama/pull/61))
- Say "server error" with its correlation id on every error state, and word the single sign-on refusal honestly ([#55](https://github.com/burgdev/testorama/pull/55))
- Give the docs' Copy buttons a 44-pixel hit area and check it on every docs build ([#57](https://github.com/burgdev/testorama/pull/57))
- Answer a minted key with its prefix ([#54](https://github.com/burgdev/testorama/pull/54))
- Keep the docs from scrolling sideways on a phone ([#50](https://github.com/burgdev/testorama/pull/50))
- Keep the required-group gate on when only the role map is malformed ([#46](https://github.com/burgdev/testorama/pull/46))

#### 📝 Documentation
- Capture the docs screenshots in CI on every web change and keep their freshness honest ([#49](https://github.com/burgdev/testorama/pull/49))

#### 🧰 Tooling
- Publish the release notes from outside the checkout and let goreleaser read them ([#44](https://github.com/burgdev/testorama/pull/44))

#### 🌀 Others
- Make two pace-dependent stream tests wait on their own events and tighten the hit-area check ([#63](https://github.com/burgdev/testorama/pull/63))
- Pin the detached session writes against the request's context and cure two time-dependent tests ([#60](https://github.com/burgdev/testorama/pull/60))

[0.1.0-alpha.4]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.3..v0.1.0-alpha.4

## [0.1.0-alpha.3] - 2026-12-19

> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v0.1.0-alpha.3, images tagged v0.1.0-alpha.3

#### 🚀 Features
- Create accounts at first single sign-on with the org role from the identity provider's groups ([#40](https://github.com/burgdev/testorama/pull/40))

#### 🐛 Fixes
- Answer a minted key under data and show server errors with their correlation id ([#38](https://github.com/burgdev/testorama/pull/38))
- Fix the project reads on Postgres and the upload panic without a filesystem ([#37](https://github.com/burgdev/testorama/pull/37))

#### 📝 Documentation
- Pin the docs and the examples to the alpha.3 server image ([#43](https://github.com/burgdev/testorama/pull/43))
- Fix the docs the alpha.3 report named and add the Kubernetes page ([#41](https://github.com/burgdev/testorama/pull/41))

#### 🧰 Tooling
- Publish a prerelease with the client archives and a client image for every prerelease tag ([#42](https://github.com/burgdev/testorama/pull/42))
- Run Postgres with S3 end to end on every change and fail on a skipped suite ([#39](https://github.com/burgdev/testorama/pull/39))

[0.1.0-alpha.3]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.2..v0.1.0-alpha.3

## [0.1.0-alpha.2] - 2026-12-18

> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v0.1.0-alpha.2, images tagged v0.1.0-alpha.2

#### 💥 Breaking changes
- Run the images unprivileged on current bases with built-in health checks ([#17](https://github.com/burgdev/testorama/pull/17))

#### 🚀 Features
- Answer the Awesome report's refused trace action with Testorama's own notice ([#36](https://github.com/burgdev/testorama/pull/36))

#### 🐛 Fixes
- Count a page view only for a navigation that completed ([#35](https://github.com/burgdev/testorama/pull/35))
- Close the three open roads of the report page's popup guard ([#31](https://github.com/burgdev/testorama/pull/31))
- Keep the embedded report from opening popups to the hosted trace viewer ([#19](https://github.com/burgdev/testorama/pull/19))
- Verify the image health check's TLS name in the right order and answer worker-only roles ([#18](https://github.com/burgdev/testorama/pull/18))
- Make report deep links select reliably right after the page loads ([#15](https://github.com/burgdev/testorama/pull/15))

#### 📝 Documentation
- Close three pin gaps and document the result document's new keys and the health check's TLS facts ([#23](https://github.com/burgdev/testorama/pull/23))
- Deploy the docs site to GitHub Pages from every push to main ([#22](https://github.com/burgdev/testorama/pull/22))
- State the licence notice's scope truly and add a positive control for the journey guard ([#16](https://github.com/burgdev/testorama/pull/16))

#### 📦 Dependencies
- Bump the gomod-production group with 7 updates ([#34](https://github.com/burgdev/testorama/pull/34))
- Bump vue-tsc from 3.4.1 to 3.4.2 ([#33](https://github.com/burgdev/testorama/pull/33))
- Move the UI image's nginx base to the 1.31 mainline line ([#30](https://github.com/burgdev/testorama/pull/30))
- Bump the gomod-production group with 6 updates ([#27](https://github.com/burgdev/testorama/pull/27))
- Bump typescript-eslint from 8.75.0 to 8.76.0 ([#26](https://github.com/burgdev/testorama/pull/26))
- Scan all three images nightly and let the security workflow run on demand ([#24](https://github.com/burgdev/testorama/pull/24))
- Update the vendored Allure Awesome viewer to 3.34.1 ([#21](https://github.com/burgdev/testorama/pull/21))
- Update the web dependencies, ship a licence notice and harden the journey guard ([#14](https://github.com/burgdev/testorama/pull/14))

#### 🧰 Tooling
- Bind the licence gate's exception to its licence and hash the banner into the asset names ([#32](https://github.com/burgdev/testorama/pull/32))
- Wait for the docs deploy's artifact and make its reruns work ([#29](https://github.com/burgdev/testorama/pull/29))

#### 🌀 Others
- Drain the re-triage lanes once in the test environments and gate the upload kill on staged bytes ([#28](https://github.com/burgdev/testorama/pull/28))
- Cure a focus flake and a clock race in the test suites ([#20](https://github.com/burgdev/testorama/pull/20))
- Bump modernc.org/sqlite from 1.62.0 to 1.64.0 ([#9](https://github.com/burgdev/testorama/pull/9))

[0.1.0-alpha.2]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.1..v0.1.0-alpha.2

## [0.1.0-alpha.1] - 2026-12-15

> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v0.1.0-alpha.1, images tagged v0.1.0-alpha.1

#### 🚀 Features
- Add the Testorama platform: self-hosted, Allure-native test results ([#1](https://github.com/burgdev/testorama/pull/1))

#### 🐛 Fixes
- Make live streams recover from a lost position and send the reset as resume:reset ([#8](https://github.com/burgdev/testorama/pull/8))
- Stop random event identifiers from silencing notifications and live updates ([#7](https://github.com/burgdev/testorama/pull/7))

#### 📝 Documentation
- Hold web majors, Node 26 and regexp2 in Dependabot and correct stale action pin comments ([#6](https://github.com/burgdev/testorama/pull/6))

#### 📦 Dependencies
- Bump the gomod-production group with 33 updates ([#5](https://github.com/burgdev/testorama/pull/5))
- Bump the GitHub Actions group with 9 updates ([#3](https://github.com/burgdev/testorama/pull/3))

[0.1.0-alpha.1]: https://github.com/burgdev/testorama/releases/tag/v0.1.0-alpha.1


