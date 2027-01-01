<!-- Auto generated. Run 'GITHUB_TOKEN=… git-cliff --config cliff.toml -o CHANGELOG.md' -->

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),

and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Per-surface changelogs (API, CLI, plugin, web) live in changelogs/ and on the docs site.

## [0.1.0-alpha.8] - 2027-01-01

> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v0.1.0-alpha.8, images tagged v0.1.0-alpha.8

> Notes for this pre-release: two small database migrations run at the first start and rewrite no data. Data read in the last 14 days is now kept past its delete age, so the storage may shrink more slowly; `access_grace_days: 0` in `retention.yaml` restores the old rule. Cold storage stays off until you set `TESTORAMA_STORAGE_COLD`; set it two weeks after the upgrade, because reads from before it are unknown and older files would move at once. `--batch-files` is 50 again by default (alpha.7 had raised it to 500); pass 500 to keep the larger batches. A stop can take up to 49 seconds: use `docker stop -t 60`; the Helm chart (0.1.1) sets this itself. If you use Umami, it must be v2.1.0 or newer; earlier Testorama builds let trackers older than v3.2.0 record page paths with project names and run ids, so clear that data if it matters. Settings has no Space scope any more: spaces are edited under Global, Spaces, and old links open the right section. If a maintainer had clicked Manual on a project's version label, the label stays off there until someone picks Inherit. Known: while the cold root is unmounted or wrong, a file stored there answers a plain server error that does not name the cause (nothing is lost; a 503 of its own is the first change after this release); two attachments with the same name and different contents in one test can open swapped; some touch targets are still small (dashboards, filter chips, a defect's Test runs tab, touch screens from 1024 pixels up); and the browser's own find sees only the report rows on screen, so use the report's search.

#### Settings
- List for a project and for Global only the settings each can change, and drop the empty Space scope
- Stop a maintainer's click on Manual from turning the global version label off for a project
#### The run, the test and the test case
- Name a run's failures first and offer "Compare with previous run" in its menu
- Open a test on its results and move tags, description, labels and links to a Metadata tab
- Show steps as Allure does, open along the path to a failure, and each attachment once, in its step
- Show an attachment the same way in its row and full size, with formatted JSON and rendered Markdown
- Show a test case's runs once, one row per run, with earlier attempts opening in place
#### The touch floors
- Give the shared controls, the shell and the lists tap areas of 44 pixels on phones and tablets
- Turn the Settings and Preferences tables into rows on narrow screens, with tap areas of 44 pixels
#### Loading states
- Show no zero, no "none" and no other run's numbers before the answer has arrived
- Open the report tree at the first failure whichever answer arrives first
- Keep large reports fast: mount only the rows in view and load the heavy parts when they are needed
- Mark the remaining loading lines as busy for screen readers
#### The shell, the tables and the lists
- Name the project in the rail, give column heads and statuses one form, and make each list one tab stop
- Show only the name on the user menu's control
- Name every page in the browser tab and say what to do at an unknown address
- Keep the filter picker inside its card and offer Edit and Clear on a filter the server refuses
- Put Sort, Group by and the quick filters in one row on phones for test runs, test cases and defects
- Shorten the suggestion rows in Defects and offer the right actions for a mixed selection
- Use the app's font on every control and tell a live neutral control from a disabled one
- Replace internal terms with plain words in Storage, Settings, the sign-in page and the run cards
#### The server
- Keep recently read data past its delete age, with a grace of 14 days by default
- Add an optional cold storage root for files nobody has read for 14 days
- Keep a test run forever from the CLI and from the run's menu
- Return the default of `--batch-files` to 50 for `testo-client run` and `testo-client watch`
- Answer 503 with `Retry-After` when the storage is too slow for an attachment read, and flag nothing as missing
- Bound the client's last upload to a slow storage, name the files not sent, and let accepted batches finish at shutdown
- Say in the refusal of a half-filled `repo` in the projects file which two keys belong together
#### The gates and the build
- Retry the download of `just` in every CI workflow
- Start no CI run for a push that changes only the ledger
- Split the journey tests into parallel shards and cancel superseded CI runs
- Check formatting across the whole Go tree and document a stop timeout of 60 seconds
- Write the cold storage query as a constant the security scan accepts
- Use the shared toast helper in one web test
- Wait for a notice to finish closing in its copy test
- Wait for the scroll lock's release in the attachment dialog's test
- Wait for a closing popover before measuring the controls in Defects
- Wait for the focus to return before the flat list's test scrolls
- Wait for the filter bar to rest before the list keyboard test presses a key
- Test the run's external reference by behaviour and correct a phone loading test
- Stop leaking timers in the web tests and refuse another process's server in the journey recipe
- Build a test token at run time so the secret scan stays clean
- Reuse compiled Go packages across clones and make the web type check incremental
- Check types once per change and build without a type check for reviews
- Reuse the type check's cache on the merged tree
- Upgrade vue-tsc to 3.4.5, about 1 GB less memory for a full type check
- Copy a seeded test world in place of seeding it, and run journey files on several servers
- Run the journey tests in seven shards and give one Settings label its tap area
- Deploy the docs only when a page changes, and give the Helm chart a stop grace of 60 seconds
#### The fixes
- Save no file when the embedded Allure report's attachment download is refused
- Keep the embedded report's shortcuts quiet behind an open notice, and close one layer per Escape
- Correct false statements about dashboards, start times, live verdicts and project health
- Print a pass rate of 100% in the web interface only when every test passed, and 0% only when none did
- Draw the Allure summary's ring correctly and show the failed icon's cross in the dark theme
- Cure the serious accessibility findings on the result view
- Turn off Umami's own tracking and send route names only
- Drop late answers from a project the reader has left, and keep a History row inside its edge
- Call a restarted plugin no second time for a detection pass that is already done

#### 🌀 Others
- Go: bump the gomod-production group across 1 directory with 7 updates ([#82](https://github.com/burgdev/testorama/pull/82))
- Web: bump the npm-web group across 1 directory with 8 updates ([#81](https://github.com/burgdev/testorama/pull/81))
- Docker: bump debian from `8aa5a7b` to `faa19aa` in /docker in the docker-ui group across 1 directory ([#77](https://github.com/burgdev/testorama/pull/77))
- Ci: bump the actions group across 1 directory with 2 updates ([#78](https://github.com/burgdev/testorama/pull/78))

[0.1.0-alpha.8]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.7..v0.1.0-alpha.8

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

> Notes for this pre-release: two defects reported from the alpha.5 test are fixed: the links from the app into the documentation now open the documentation site (they opened the app's own 404 page), and `testo-client run` keeps the wrapped command's colour and shows the upload status as a fixed footer on an interactive terminal and prints no status otherwise, the start lines, one summary line and the exit line remaining (`--progress off` for no footer on a terminal too). The storage work a report from the alpha.5 test asked for begins here: the server no longer checks or rewrites content its ledger already holds (a landed blob costs no request; new content is one upload) and the report page no longer checks every attachment against the storage on each refresh; a blob removed from the storage behind the ledger's back is still listed until a read or the nightly sweep flags it; a download of it in that window answers not found. Also in: a job is never started twice on one instance; `projects.yaml` accepts a project's `repo`; the docs build no longer serves a stale page from its cache. Not in this release: the pack layout (one object per upload batch instead of one per file) and the storage backpressure (the concurrency limit, timeouts and 429 answers); both follow in the next pre-release.

#### 🚀 Features
- Accept a project's `repo` in the projects configuration file
#### 🐛 Fixes
- Keep one run of a job on one instance ([#76](https://github.com/burgdev/testorama/pull/76))
- Open the in-app documentation links on the documentation site
- Keep the wrapped command's colour and show the upload status as a fixed footer on a terminal
- Build each docs page from its current include
- Trust the blob ledger: no storage check or rewrite for content it already holds, and no attachment check per report refresh

[0.1.0-alpha.6]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.5..v0.1.0-alpha.6

## [0.1.0-alpha.5] - 2026-12-22

> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v0.1.0-alpha.5, images tagged v0.1.0-alpha.5

> Notes for this pre-release: two defects reported from the alpha.4 test are fixed. The report viewer now reads a browser's session cookie: opening a run's report no longer bounces to the login door and loops the single sign-on until the login limit answers 429; the shell also allows only one automatic single sign-on redirect per page load; if a report page still refuses a live session, it says so with the refusal's correlation id instead of redirecting again. The analytics rollup no longer fails on Postgres when no promoted key is configured. New: a project can carry the address of its Git repository, so commit, branch and merge-request links work without a links file per run; projects can be declared in a `projects.yaml` in the configuration directory; a Helm chart under `deploy/helm/testorama` deploys the server and is checked in CI. The `repo` key of `projects.yaml` follows in a later pre-release.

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

> Notes for this pre-release: every failed load now reads by its failure kind: a server error names its correlation id and no longer blames the API key, and the login door says in one sentence why single sign-on was refused. A sign-in redirect keeps the page you asked for. A freshly minted key shows its prefix in the token list. Background jobs: a job's lease can no longer be born expired on a cold database pool, and a removed job is handed over at once instead of at its lease's expiry. Single sign-on state and the hosted MCP endpoint's sessions live in the database now (two tables added by the migrations 00063 and 00064; nothing to configure): at two or more replicas neither needs session affinity any more. Postponed to the next pre-release: linking a project to its Git repository, projects declared in a configuration file, and a Helm chart.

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

> Notes for this pre-release: the top-level `token` of a minted key's answer is deprecated in favour of `data.token` (removal no earlier than the first cut on or after 2027-02-15). The client image is `ghcr.io/burgdev/testorama-client`. Single sign-on provisioning is opt-in; accounts that existed before the role map was turned on follow it only with `TESTORAMA_OIDC_TAKEOVER_EXISTING=true`; live sessions and personal access tokens are not cut by `TESTORAMA_OIDC_REQUIRE_CLAIM`, and a role is removed only while the identity provider still sends the claim (a user left with no role sends none with the documented Zitadel action). Postponed: the server-error copy on the error states other than the project lists; the login page's sentence for single sign-on; linking a project to a Git repository, projects as configuration, and a Helm chart or Kustomize base.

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

> Pre-release (alpha) — not the stable cut; artifacts on the CI run, image tagged v0.1.0-alpha.2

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

> Pre-release (alpha) — not the stable cut; artifacts on the CI run, image tagged v0.1.0-alpha.1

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


