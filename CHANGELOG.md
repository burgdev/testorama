<!-- Auto generated. Run 'GITHUB_TOKEN=… git-cliff --config cliff.toml -o CHANGELOG.md' -->

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),

and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Per-surface changelogs (API, CLI, plugin, web) live in changelogs/ and on the docs site.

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


