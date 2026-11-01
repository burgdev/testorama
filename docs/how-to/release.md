# Cut a release

One command prepares a release locally, one push publishes it. Changelog
entries are PR titles — already changelog-ready by PR convention — grouped
by the labels of the merged PR, wodore-style git-cliff with a GitHub
remote, adapted to Testorama's three-axis label scheme.

## Labels — the three axes

Every merged PR becomes a changelog entry based on its labels (seed list:
`.github/labels.yml`):

| Axis | Labels | Rule | Effect |
| --- | --- | --- | --- |
| Type | `type:feature` `type:bug` `type:deprecation` `type:refactor` `type:docs` `type:deps` `type:tooling` `type:others` | **required, exactly one** | CHANGELOG.md group (🚀 Features, 🐛 Fixes, ⏳ Deprecations, 🏭 Refactor, …) |
| Breaking | `BREAKING` | optional | Entry moves to the 💥 Breaking changes group (first) and forces a higher bump level (see below) |
| Domain | `domain:api` `domain:cli` `domain:web` `domain:plugin` `domain:core` `domain:db` `domain:infra` | optional, multiple | Rendered as chips (`api` `db`) on the entry; `domain:api`/`cli`/`web`/`plugin` also list the PR in the matching `changelogs/*.md` |

Two more: `INTERNAL` skips a PR from every changelog entirely, and PRs
with no type label fall back to 🌀 Others — nothing is silently dropped.

`BREAKING` and `INTERNAL` are uppercase on purpose: they are modifiers,
not axis values — `BREAKING` never changes *which* type group an entry
would land in (it overrides it) and `INTERNAL` is a pure skip flag.

### Multiple type labels — priority, not duplication

A PR with several type labels lands in **exactly one** group. The
commit-parser order in `cliff*.toml` *is* the priority:

> `BREAKING` > feature > bug > deprecation > refactor > docs > deps >
> tooling > others

Rule of thumb: **label exactly one type**. If two feel right, the
higher-priority one was correct. (Same for a `BREAKING` + `type:*` pair:
`BREAKING` wins — the entry lands in Breaking changes.)

### What about "improvements"?

- improvement a **user** can feel → `type:feature`
- internal rework with no behavior change → `type:refactor`
- not changelog-worthy at all → `INTERNAL`

### The operator callout

A PR labeled both `BREAKING` and `domain:db` additionally renders the
operator callout under its entry:

> ⚠️ **Operator action required** — DB-affecting breaking change: back up
> your database before upgrading; rolling back is not supported.

## The changelog layout

| File | Contents |
| --- | --- |
| `CHANGELOG.md` (repo root) | Everything — all types, all domains, breaking first. Linked from the docs nav to GitHub, not embedded. |
| `changelogs/API.md` | Only `domain:api` PRs, same grouping |
| `changelogs/CLI.md` | Only `domain:cli` PRs |
| `changelogs/PLUGIN.md` | Only `domain:plugin` PRs |
| `changelogs/WEB.md` | Only `domain:web` PRs |

A per-domain changelog is written **only when it has content**: a domain
with no matching PRs yet has no file, and a file that renders empty is
removed by the next `just release` — `plugin`/`web` stay out of the repo
until their first PR. On the docs site, the *Changelog* section renders
these files as pages (`just docs-changelogs` materializes
`docs/changelog/*.md`; domains without a changelog get a placeholder
page).

## `just release` — the local half

```console
$ export GITHUB_TOKEN="$(gh auth token)"   # labels come from the GitHub API
$ just release minor
release: v0.0.0 → v0.1.0 — regenerating CHANGELOG.md + changelogs/
release: v0.1.0 committed and tagged (NOT pushed). Next steps:
  1. review:    git show v0.1.0
  2. publish:   git push origin main v0.1.0
  3. CI:        release.yml builds binaries + ghcr image + GitHub Release + docs
```

What it does:

1. Computes the next version from the latest **strict** `vX.Y.Z` tag
   (`v0.0.0` before the first release) — `major`, `minor` or `patch`.
   If the latest tag is not strict (`v1.2.3-rc1`), it aborts with a clear
   error: the release flow only cuts stable tags.
2. `git-cliff --tag vX.Y.Z -o` regenerates **CHANGELOG.md** and every
   non-empty **changelogs/\*.md** for the new tag (the level is explicit;
   git-cliff's auto-bump is not used). Empty domain renders leave no
   file.
3. **Breaking gate:** lists PRs labeled `BREAKING` merged since the last
   tag (`gh pr list`). If the chosen level is below what breaking changes
   require, it prints the list and asks for confirmation. Without a
   usable `gh` (missing or not authenticated) the check is skipped with a
   notice — verify manually before shipping. No `GITHUB_TOKEN` at all →
   the recipe stops before touching anything.
4. Commits `Release vX.Y.Z` and creates the **annotated** tag.
5. **Never pushes.** The push is the human review step — inspect the
   release commit, then `git push origin <branch> vX.Y.Z`.

### Bump rules

| Line | Breaking means | Everything else |
| --- | --- | --- |
| `0.x` (pre-1.0) | **minor** — `just release minor` (warned if you pick `patch`) | patch; minor for features is fine |
| `1.0+` | **major** — `just release major` (warned if you pick minor/patch) | minor for features, patch for fixes |

The warning lists the offending PRs and requires an explicit `y` to
proceed.

## What CI publishes — the remote half

Pushing the `vX.Y.Z` tag triggers `.github/workflows/release.yml`:

| Job | Publishes |
| --- | --- |
| `ci` | tag-shape guard (strict `vX.Y.Z` only — a pushed `v1.2.3-rc1` is rejected here with a clear error), then `just ci` (fmt + lint + race tests + build) — gate for everything below |
| `goreleaser` | Binaries for linux/darwin × amd64/arm64 + windows/amd64 (`tar.gz`, `zip` on windows), `checksums.txt`, and the GitHub Release with git-cliff-generated notes |
| `docker` | Multi-arch ghcr.io image tagged `vX.Y.Z`, `X.Y`, `latest` (version injected via `--build-arg`, `testo` symlink included) |
| `docs` | Zensical site → GitHub Pages (own job, pages-scoped permissions) |

Every push to `main` additionally refreshes the rolling `edge` image
(`.github/workflows/docker.yml`). Binaries and images report their
version: `testorama --version` prints the tag on release images and
`edge-<short sha>` on edge images (ldflags-injected); local builds fall
back to `dev-<sha>` or `dev`.

## One-time setup

- **Labels** — seed from `.github/labels.yml` (e.g. with
  `gh label create`, or [crazy-max/ghaction-github-labeler]). `BREAKING`,
  `INTERNAL` and most `type:*` labels already exist on GitHub; the
  `domain:*` set and `type:deprecation` still need seeding.
- **GitHub Pages** — enable *Source: GitHub Actions* in repo Settings →
  Pages (the docs job uses the actions deployment).
- **Registry** — nothing: `GITHUB_TOKEN` with `packages: write` pushes to
  ghcr.io automatically.

Tooling for local releases: [git-cliff] (labels need the GitHub API) and
optionally `gh` for the breaking-change gate.

### Before the first release

The label→group pipeline has been verified against real labeled merged
PRs, but this repository itself has no merged PRs yet. After the **first
labeled PR** merges, sanity-check the grouping before cutting v0.1.0:

```console
$ export GITHUB_TOKEN="$(gh auth token)"
$ git-cliff --config cliff.toml --unreleased        # type groups + chips
$ git-cliff --config cliff-api.toml --unreleased    # domain filter
```

[crazy-max/ghaction-github-labeler]: https://github.com/crazy-max/ghaction-github-labeler
[git-cliff]: https://git-cliff.org
