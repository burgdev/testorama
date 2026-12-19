# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: A published release is verified by the job that published it
The job that publishes a release through goreleaser SHALL run the release
check (`scripts/verify-release.sh`) in two steps, stable or prerelease
alike. BEFORE the publish, `before-publish` SHALL list the releases,
delete every DRAFT carrying the tag (a first publish that failed midway
leaves one — the release is created as a draft and published only after
every upload — and so does a tag deleted and pushed again) and leave a
PUBLISHED release to the publish's replace mode. AFTER the publish,
`after-publish` SHALL read the published state through the GitHub API
with the job's own token and fail the job, naming the cause, unless
every one of these holds: exactly one release carries the tag, drafts
included, and it is not a draft; its assets are exactly the
eleven goreleaser builds — for `<version>`, the tag without its `v`:
`testo-client_<version>_Linux_x86_64.tar.gz`,
`testo-client_<version>_Linux_arm64.tar.gz`,
`testo-client_<version>_Darwin_x86_64.tar.gz`,
`testo-client_<version>_Darwin_arm64.tar.gz`,
`testo-client_<version>_Windows_x86_64.zip`, the five `testorama_`
archives of the same shape, and `checksums.txt` — none of them empty;
`checksums.txt` names exactly the ten archives; the release's
`prerelease` flag is true for a prerelease tag and false for a stable
one; the release notes carry the folded changelog section's header; and,
for a prerelease, `GET /repos/{owner}/{repo}/releases/latest` does not
name the tag. The check SHALL also prove the documented download: with no
token, it fetches
`https://github.com/<owner>/<repo>/releases/download/<tag>/testo-client_<version>_Linux_x86_64.tar.gz`,
extracts `testo-client`, runs it, and reads the tag as its version. The
run's own artifact SHALL NOT be uploaded: the release is the one durable
copy.

THE NOTES ARE WRITTEN OUTSIDE THE CHECKOUT AND ARE THE RELEASE'S BODY.
The notes step SHALL write the tag's folded section to the runner's
temp directory (`$RUNNER_TEMP/release-notes.md`), never into the checkout,
and the publish SHALL read it from there: `goreleaser release` validates
the git state first and refuses a dirty tree, so nothing the job writes
may land in the checkout before it. The body SHALL be the notes by two
means: the `--release-notes` file — which goreleaser 2.19 loads in its
changelog pipe alone, so `.goreleaser.yml` SHALL NOT disable that pipe
(`changelog.disable` was the alpha.3 empty body) — and, idempotently,
`gh release edit --notes-file` with the same file after the publish;
`after-publish`'s header check then reads it by itself. THE PROOF FROM NOW
ON INCLUDES THE VALIDATION: a `goreleaser release --skip=publish` that
also skips `validate` proves nothing about the tree.

#### Scenario: The prerelease carries the client's archives
- **WHEN** `after-publish` runs after a prerelease tag's publish
- **THEN** the release exists once, marked `prerelease`, with the eleven
  assets by name and the notes' header, and `releases/latest` names
  another tag or nothing; an asset missing, an asset empty, the flag
  false, a draft beside it, a second release for the tag, or `latest`
  naming the tag fails the job naming it

#### Scenario: A draft left by a failed publish
- **WHEN** the workflow runs again after a publish that failed midway (its
  release left as a draft), or after the tag was deleted and pushed again
- **THEN** `before-publish` deletes the draft carrying the tag and names
  it, the publish creates the release afresh, and `after-publish` counts
  one release for the tag, not a draft; a `before-publish` that leaves the
  draft, or an `after-publish` that counts published releases alone,
  fails the pin

#### Scenario: A published release is updated, never duplicated
- **WHEN** the workflow runs again after a publish that completed
- **THEN** `before-publish` finds the published release and deletes
  nothing, the publish replaces its notes and its assets by its replace
  mode, and `after-publish` counts the one release; a second release for
  the tag fails the check

#### Scenario: The documented download works
- **WHEN** the check fetches the Linux amd64 client archive from the
  release's download URL with no credentials
- **THEN** the archive unpacks a `testo-client` that prints the tag; a
  fetch that answers nothing, an archive without the binary, or another
  printed version fails the job

#### Scenario: The check reads recorded answers
- **WHEN** the two steps run against recorded API answers —
  `before-publish` over a set holding a draft and a published release,
  over a draft alone, over a published release alone, over none;
  `after-publish` over the complete set, then the set with one asset name
  dropped, the flag false, a draft beside the published release, two
  releases for the tag, and `latest` naming the tag
- **THEN** `before-publish` deletes the draft and nothing published and
  exits 0 each time; `after-publish` exits 0 on the complete set and 1 on
  each other, naming the cause; a step that passes a dropped name, the
  false flag, the draft, the double release or the `latest` hit fails the
  pin

#### Scenario: The notes never dirty the checkout, and the body is the notes
- **WHEN** the publish job runs — the notes step, the publish, the edit
- **THEN** the notes file lives under the runner's temp directory, the
  publish passes it to `--release-notes` with the changelog pipe enabled,
  the body is set again from the same file after the publish, and
  `after-publish` reads the section's header in it; a notes file written
  into the checkout fails the publish with the dirty-state error, and an
  empty body fails `after-publish` — both proven on a clean clone at a
  local tag with the validation on

#### Scenario: A step names the notes file inside the checkout by another spelling
- **WHEN** a step of the publish job names `release-notes.md` in the
  checkout by any spelling but the runner's temp path — a copy of
  `$RUNNER_TEMP/release-notes.md` to `./release-notes.md`, or into a
  subdirectory of the checkout
- **THEN** the static pin of the workflow, `TestReleaseWorkflowPublishJob`,
  fails naming the step: it reads every step's `run` with the temp path
  removed and refuses the bare file name, so no spelling of the name in
  a step's `run` passes it (the pin read two spellings alone before, and
  such a copy passed it); the three primary pins — the notes step writes
  the temp file, the publish reads it, the edit sets the body from it —
  stay as they are

## ADDED Requirements

### Requirement: The module files are tidy
`go.mod` and `go.sum` SHALL be what `go mod tidy` writes: `go mod tidy
-diff` SHALL answer nothing on the committed tree, so every build flavor
and the release's `before` hook (which runs `go mod tidy`) change nothing —
a module the tree no longer imports is not required, a module the tree
imports directly is a direct requirement, and go.sum carries no line tidy
drops. A dependency change is reviewed as the diff of these two files,
never left to the hook; the Dependabot configuration and the images'
module handling (`COPY go.* ./`, then `go mod download`) are not this
pin's to move.

#### Scenario: The tree drifts from tidy
- **WHEN** a change imports a module directly and leaves it in the
  indirect block, keeps a require the tree no longer imports (the MinIO
  module after its suite moved to Garage), or leaves a go.sum line tidy
  drops
- **THEN** the static pin of `cmd/devtool`, `TestGoModTidyAnswersNothing`,
  fails printing the diff `go mod tidy -diff` answers — 34 lines at the
  drift this pin closed — and `go mod tidy` applied by hand turns it green
