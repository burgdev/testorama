# docs Specification (delta)

## MODIFIED Requirements

### Requirement: Container image tags and user-facing quickstart examples match the release workflows and binary

User-facing container commands and compose examples SHALL reference an
image tag published by `.github/workflows/release.yml` or
`.github/workflows/docker.yml` across `README.md`, `docs-site/docs/`,
and embedded `examples/` files (never `:latest` or untagged Testorama
images while only prereleases exist, and never bare `X.Y.Z` without the
`v` prefix), SHALL state the tag policy beside the first pull command
(prereleases publish their exact tag only; `:edge` updates from `main`
after a `BUILD:docker`-labeled merge or manual `add_edge` workflow run;
`:latest` and `X.Y` publish from the first stable `vX.Y.Z` release), and
SHALL include the `serve` subcommand on every `testorama` container
invocation whose entrypoint is the bare binary (`Dockerfile`).
User-facing CLI flags, compose build contexts, config defaults, and
relative or site links in `README.md` and `docs-site/docs/` SHALL match
the live binary, config loader, and repository layout.

THE CLIENT'S INSTALL PATHS ARE PINNED BY TAG, NEVER `latest`
(`add-prerelease-client-assets`): the CI page carries, per system, its
`scripts/testo.sh` recipe (the docs micro's, fetched by tag) and a
download recipe for the client, both reading one tag variable per system
under the name the micro gave it — `TESTORAMA_TAG` in GitLab, `TAG` in
Jenkins, `TESTORAMA_TAG` in the GitHub Actions workflow's `env` — at one
value across the page (today `v0.1.0-alpha.3`, the first tag that
carries both the archives and the script); GitHub Actions passes it to
`gh release download`, GitLab and Jenkins build
`releases/download/<tag>/testo-client_<version>_<Os>_<arch>.tar.gz` from
it (`<version>` the tag without its `v`; `<Os>` `Linux`, `Darwin` or
`Windows` as the release workflow names them); no recipe resolves
`releases/latest` or calls `gh release download` without a tag (both
answer the latest stable release, which does not exist while only
prereleases do), and the page's one sentence naming `releases/latest` —
a prerelease is never it, so the recipe pins a tag (the micro's wording)
— stays; the client-image recipe names
`ghcr.io/burgdev/testorama-client:<tag>` with `entrypoint: [""]` (the
runner passes the job's script to a shell; the image's entrypoint is the
client); the CLI page's download section names the five `testo-client`
archives, `checksums.txt` and the image; and the quick-start's and the
install guide's release-binary notes say that a prerelease's archives
sit on its GitHub prerelease, never on `latest`.

#### Scenario: Reader copies the README or quick-start Docker command on alpha day

- **WHEN** a reader runs the `docker volume create`, `chown`, and
  `docker run` commands from `README.md`, `docs-site/docs/quick-start.md`,
  or `docs-site/docs/self-hosting/install.md` against the prerelease image
- **THEN** the command references an explicit prerelease tag
  (`ghcr.io/burgdev/testorama:v0.1.0-alpha.1`) with `serve` appended,
  starts the server with `/healthz`, `/readyz`, `/api/v1/health`, and the
  embedded web UI answering HTTP 200, and states the tag policy beside the
  first pull command

#### Scenario: A reader sends results from GitLab with the client image
- **WHEN** a reader copies the image recipe from the CI page
- **THEN** its `image:` names `ghcr.io/burgdev/testorama-client:<tag>`
  with `entrypoint: [""]`, its script runs `testo-client upload` (or
  `testo.sh upload`) on results an earlier job published, the snippet is
  the example file's section through the snippet seam, and nothing in it
  resolves `latest`

#### Scenario: The recipes pin the tag
- **WHEN** `examples/` and `README.md` are scanned for `releases/latest`,
  `docs-site/docs/` for every line naming it, every recipe for `gh release
  download` without a tag, and the CI page for a second tag value
- **THEN** the first two scans find no recipe and exactly one docs line,
  the micro's why-sentence ("a prerelease is never `releases/latest` …
  so the recipe pins a tag", reading "latest full release"); no recipe
  calls `gh release download` without a tag; every recipe that downloads
  names its tag variable and the archive by the release workflow's names
  (`testo-client_0.1.0-alpha.3_Linux_x86_64.tar.gz` at the pinned tag),
  and the page's tag variables carry one value; a recipe back on the
  `latest` redirect, or a second value, fails the scan

#### Scenario: No user-facing pull command or embedded compose example names `:latest`

- **WHEN** `docs-site/`, `README.md`, and embedded `examples/` files are
  scanned for Testorama image references
- **THEN** zero pull commands or compose `image:` fields reference
  `:latest` or an untagged `ghcr.io/burgdev/testorama*` image, and
  illustrative release upgrade tags carry the `v` prefix matching
  `.github/workflows/release.yml`
