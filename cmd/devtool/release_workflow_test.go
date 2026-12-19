package main

// release_workflow_test.go — the static pins of openspec
// add-prerelease-client-assets (P1, P5, P6; design §5): the publish job's
// shape in release.yml, the two goreleaser keys, the client Dockerfile's
// laws, and the fourth image's place in docker.yml, release.yml's docker
// job and security.yml's nightly matrix. The workflows are parsed as YAML
// (the module's go.yaml.in/yaml/v3) and asserted by content; the
// Dockerfile, which is not YAML, is read as text.
//
// NAMED MUTANTS: M1 (replace_existing_artifacts off, or mode at
// keep-existing), M2 (prerelease: false) and M3 (the stable-only `if`
// back on the publish job) red TestReleaseWorkflowPublishJob and
// TestGoreleaserReleaseKeys; M5 (a second RUN, the install without zip,
// USER root, a HEALTHCHECK) reds TestClientImageDockerfileLaws; M6 (edge
// without the client image, or a docker job without the emulator) and M7
// (the matrix without the leg) red the workflow pins.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const (
	releaseWorkflowPath  = "../../.github/workflows/release.yml"
	dockerWorkflowPath   = "../../.github/workflows/docker.yml"
	securityWorkflowPath = "../../.github/workflows/security.yml"
	goreleaserPath       = "../../.goreleaser.yml"
	clientDockerfilePath = "../../docker/Dockerfile.client"
)

type wfStep map[string]any

type wfJob map[string]any

func readYAML(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the repository's own workflow or config file at a fixed relative path under test; no untrusted input
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return doc
}

func workflowJobs(t *testing.T, path string) map[string]wfJob {
	t.Helper()
	rawJobs, ok := readYAML(t, path)["jobs"].(map[string]any)
	if !ok {
		t.Fatalf("%s: no jobs", path)
	}
	jobs := map[string]wfJob{}
	for name, j := range rawJobs {
		m, ok := j.(map[string]any)
		if !ok {
			t.Fatalf("%s: job %q is not a mapping", path, name)
		}
		jobs[name] = wfJob(m)
	}
	return jobs
}

func jobSteps(t *testing.T, path string, job wfJob) []wfStep {
	t.Helper()
	raw, ok := job["steps"].([]any)
	if !ok {
		t.Fatalf("%s: the job has no steps", path)
	}
	steps := make([]wfStep, 0, len(raw))
	for i, s := range raw {
		m, ok := s.(map[string]any)
		if !ok {
			t.Fatalf("%s: step %d is not a mapping", path, i)
		}
		steps = append(steps, wfStep(m))
	}
	return steps
}

func stepText(s wfStep) string {
	run, _ := s["run"].(string)
	uses, _ := s["uses"].(string)
	return run + "\n" + uses
}

func stepIndexOf(steps []wfStep, needle string) int {
	for i, s := range steps {
		if strings.Contains(stepText(s), needle) {
			return i
		}
	}
	return -1
}

func stepEnv(s wfStep) map[string]any {
	env, _ := s["env"].(map[string]any)
	return env
}

func stepWith(s wfStep) map[string]any {
	with, _ := s["with"].(map[string]any)
	return with
}

// buildPushSteps returns the docker/build-push-action steps by the
// Dockerfile each builds (the action's `file` input).
func buildPushSteps(steps []wfStep) map[string]wfStep {
	out := map[string]wfStep{}
	for _, s := range steps {
		uses, _ := s["uses"].(string)
		if strings.HasPrefix(uses, "docker/build-push-action@") {
			file, _ := stepWith(s)["file"].(string)
			out[file] = s
		}
	}
	return out
}

// stepBuildingFile returns the index of the build-push step for a file.
func stepBuildingFile(steps []wfStep, file string) int {
	for i, s := range steps {
		uses, _ := s["uses"].(string)
		if strings.HasPrefix(uses, "docker/build-push-action@") && stepWith(s)["file"] == file {
			return i
		}
	}
	return -1
}

func TestGoreleaserReleaseKeys(t *testing.T) {
	doc := readYAML(t, goreleaserPath)
	rel, ok := doc["release"].(map[string]any)
	if !ok {
		t.Fatalf("%s: no release section", goreleaserPath)
	}
	if got := rel["prerelease"]; got != "auto" {
		t.Fatalf("release.prerelease = %v, want auto (the tag marks the release)", got)
	}
	if got := rel["mode"]; got != "replace" {
		t.Fatalf("release.mode = %v, want replace (a re-run's notes win)", got)
	}
	if got, ok := rel["replace_existing_artifacts"].(bool); !ok || !got {
		t.Fatalf("release.replace_existing_artifacts = %v, want true (the 422 path on a re-run)", rel["replace_existing_artifacts"])
	}
	if got, ok := rel["draft"].(bool); !ok || got {
		t.Fatalf("release.draft = %v, want false", rel["draft"])
	}
	// The changelog pipe is what loads --release-notes into the release
	// body (goreleaser 2.19, internal/pipe/changelog/changelog.go); a
	// disabled pipe left alpha.3's body empty (fix-release-publish-notes).
	if cl, ok := doc["changelog"].(map[string]any); ok && cl["disable"] == true {
		t.Fatalf("changelog.disable is true: the pipe that loads --release-notes would be skipped and the body empty")
	}
}

func TestClientImageDockerfileLaws(t *testing.T) {
	raw, err := os.ReadFile(clientDockerfilePath)
	if err != nil {
		t.Fatalf("%v", err)
	}
	lines := strings.Split(string(raw), "\n")
	lastFROM := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "FROM ") {
			lastFROM = i
		}
	}
	if lastFROM < 0 {
		t.Fatalf("no FROM in %s", clientDockerfilePath)
	}
	final := lines[lastFROM:]
	// The build stage is pinned to the build platform (the cross-compile is native).
	if !strings.Contains(string(raw), "FROM --platform=$BUILDPLATFORM golang:") {
		t.Fatalf("the build stage is not pinned to $BUILDPLATFORM")
	}
	// The final stage: Debian 13 slim by its multi-arch index digest.
	if !regexp.MustCompile(`^FROM debian:13-slim@sha256:[0-9a-f]{64}$`).MatchString(strings.TrimSpace(final[0])) {
		t.Fatalf("the final stage is not debian:13-slim by digest: %q", final[0])
	}
	// Exactly ONE RUN in the final stage: the tools' install, four packages.
	// The RUN and its continuation lines (a backslash-joined command).
	runs := 0
	var runLines []string
	inRun := false
	for _, l := range final {
		tl := strings.TrimSpace(l)
		if strings.HasPrefix(tl, "RUN ") {
			runLines = append(runLines, strings.TrimPrefix(tl, "RUN "))
			inRun = strings.HasSuffix(tl, "\\")
			runs++
			continue
		}
		if inRun {
			runLines = append(runLines, tl)
			inRun = strings.HasSuffix(tl, "\\")
		}
	}
	if runs != 1 {
		t.Fatalf("the final stage carries %d RUN instructions, want exactly one", runs)
	}
	runText := strings.Join(runLines, " ")
	for _, pkg := range []string{"bash", "curl", "zip", "ca-certificates"} {
		if !strings.Contains(" "+runText+" ", " "+pkg+" ") {
			t.Fatalf("the install lacks %s (its words: %s)", pkg, runText)
		}
	}
	if strings.Contains(runText, " unzip") {
		t.Fatalf("unzip is installed: nothing in the image reads it (round 1, D6)")
	}
	if !strings.Contains(runText, "--no-install-recommends") {
		t.Fatalf("the install does not use --no-install-recommends")
	}
	finalText := strings.Join(final, "\n")
	if !strings.Contains(finalText, "ENV HOME=/tmp") {
		t.Fatalf("HOME is not /tmp")
	}
	if !strings.Contains(finalText, "USER 65532:65532") {
		t.Fatalf("the image does not run as uid 65532")
	}
	if !strings.Contains(finalText, `ENTRYPOINT ["/usr/local/bin/testo-client"]`) {
		t.Fatalf("the entrypoint is not the client")
	}
	if !strings.Contains(finalText, `CMD ["--version"]`) {
		t.Fatalf("the default command is not --version")
	}
	for _, l := range final {
		if strings.HasPrefix(strings.TrimSpace(l), "HEALTHCHECK") {
			t.Fatalf("a job image binds no listener: no HEALTHCHECK (found %q)", l)
		}
	}
	if !strings.Contains(string(raw), `org.opencontainers.image.title="testorama-client"`) {
		t.Fatalf("the title label is not testorama-client (the naming law)")
	}
}

func TestDockerWorkflowBuildsTheClientImage(t *testing.T) {
	jobs := workflowJobs(t, dockerWorkflowPath)
	for _, name := range []string{"pr", "edge"} {
		job, ok := jobs[name]
		if !ok {
			t.Fatalf("%s: no %q job", dockerWorkflowPath, name)
		}
		steps := jobSteps(t, dockerWorkflowPath, job)
		qemu := stepIndexOf(steps, "docker/setup-qemu-action@")
		buildx := stepIndexOf(steps, "docker/setup-buildx-action@")
		if qemu < 0 || buildx < 0 || qemu > buildx {
			t.Fatalf("%s/%s: the emulator step must precede the builder (qemu=%d buildx=%d)", dockerWorkflowPath, name, qemu, buildx)
		}
		if !regexp.MustCompile(`setup-qemu-action@[0-9a-f]{40}`).MatchString(stepText(steps[qemu])) {
			t.Fatalf("%s/%s: setup-qemu-action is not pinned to a commit SHA", dockerWorkflowPath, name)
		}
		bp := buildPushSteps(steps)
		client, ok := bp["docker/Dockerfile.client"]
		if !ok {
			t.Fatalf("%s/%s: no build of docker/Dockerfile.client (files built: %v)", dockerWorkflowPath, name, keysOf(bp))
		}
		clientWith := stepWith(client)
		if got := clientWith["platforms"]; got != "linux/amd64,linux/arm64" {
			t.Fatalf("%s/%s: the client image's platforms = %v", dockerWorkflowPath, name, got)
		}
		wantPush := name == "edge"
		if got, _ := clientWith["push"].(bool); got != wantPush {
			t.Fatalf("%s/%s: the client image's push = %v, want %v", dockerWorkflowPath, name, got, wantPush)
		}
		// The metadata step before it names <repo>-client.
		idx := stepBuildingFile(steps, "docker/Dockerfile.client")
		if idx < 1 {
			t.Fatalf("%s/%s: the client build step not found", dockerWorkflowPath, name)
		}
		meta := steps[idx-1]
		with := stepWith(meta)
		if got := with["images"]; got != "${{ env.REGISTRY }}/${{ github.repository }}-client" {
			t.Fatalf("%s/%s: the client image's name = %v (want the siblings' template -client)", dockerWorkflowPath, name, got)
		}
		args, _ := clientWith["build-args"].(string)
		wantVersion := "VERSION=pr-"
		wantTag := "type=sha"
		if name == "edge" {
			wantVersion, wantTag = "VERSION=edge-", "type=edge,branch=main"
		}
		if !strings.Contains(args, wantVersion) {
			t.Fatalf("%s/%s: the client build's VERSION build-arg lacks %q: %q", dockerWorkflowPath, name, wantVersion, args)
		}
		if !strings.Contains(with["tags"].(string), wantTag) {
			t.Fatalf("%s/%s: the client image's tags lack %q", dockerWorkflowPath, name, wantTag)
		}
		// The three listener images are still built beside it (the main
		// image's step names no file: the root Dockerfile is the default).
		for _, file := range []string{"", "docker/Dockerfile.ui", "Dockerfile.srv"} {
			if _, ok := bp[file]; !ok {
				t.Fatalf("%s/%s: the sibling image %q is no longer built (built: %v)", dockerWorkflowPath, name, file, keysOf(bp))
			}
		}
	}
}

func keysOf(m map[string]wfStep) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestSecurityWorkflowScansTheClientImage(t *testing.T) {
	jobs := workflowJobs(t, securityWorkflowPath)
	trivy, ok := jobs["trivy"]
	if !ok {
		t.Fatalf("%s: no trivy job", securityWorkflowPath)
	}
	strategy, _ := trivy["strategy"].(map[string]any)
	matrix, _ := strategy["matrix"].(map[string]any)
	include, _ := matrix["include"].([]any)
	var leg map[string]any
	for _, row := range include {
		if m, _ := row.(map[string]any); m["name"] == "client" {
			leg = m
		}
	}
	if leg == nil {
		t.Fatalf("%s: the trivy matrix carries no client leg", securityWorkflowPath)
	}
	if leg["file"] != "docker/Dockerfile.client" || leg["category"] != "trivy-image-client" {
		t.Fatalf("%s: the client leg = %v", securityWorkflowPath, leg)
	}
	for _, s := range jobSteps(t, securityWorkflowPath, trivy) {
		if uses, _ := s["uses"].(string); strings.HasPrefix(uses, "aquasecurity/trivy-action@") {
			with, _ := s["with"].(map[string]any)
			if with["exit-code"] != "0" && with["exit-code"] != 0 {
				t.Fatalf("%s: the image scan is not report-only (exit-code %v)", securityWorkflowPath, with["exit-code"])
			}
		}
	}
	if len(include) != 4 {
		t.Fatalf("%s: the trivy matrix carries %d legs, want four", securityWorkflowPath, len(include))
	}
}

func TestReleaseWorkflowPublishJob(t *testing.T) {
	jobs := workflowJobs(t, releaseWorkflowPath)
	if _, ok := jobs["prerelease"]; ok {
		t.Fatalf("%s: the prerelease job is gone (one publish job for both shapes)", releaseWorkflowPath)
	}
	job, ok := jobs["goreleaser"]
	if !ok {
		t.Fatalf("%s: no goreleaser job", releaseWorkflowPath)
	}
	if got, has := job["if"]; has {
		t.Fatalf("%s: the publish job carries an if (%v) — it runs for both shapes", releaseWorkflowPath, got)
	}
	perm, _ := job["permissions"].(map[string]any)
	if perm["contents"] != "write" {
		t.Fatalf("%s: the publish job's permissions.contents = %v, want write", releaseWorkflowPath, perm["contents"])
	}
	steps := jobSteps(t, releaseWorkflowPath, job)
	notes := stepIndexOf(steps, "changelog-prerelease.py extract")
	before := stepIndexOf(steps, "verify-release.sh before-publish")
	publish := stepIndexOf(steps, "goreleaser release")
	edit := stepIndexOf(steps, "gh release edit")
	after := stepIndexOf(steps, "verify-release.sh after-publish")
	if notes < 0 || before < 0 || publish < 0 || edit < 0 || after < 0 || notes >= before || before >= publish || publish >= edit || edit >= after {
		t.Fatalf("%s: the publish job's steps are not notes < before-publish < publish < edit < after-publish (notes=%d before=%d publish=%d edit=%d after=%d)", releaseWorkflowPath, notes, before, publish, edit, after)
	}
	// The notes live OUTSIDE the checkout (goreleaser validates the git
	// state first and refuses a dirty tree: the alpha.3 run's
	// `?? release-notes.md`): both steps name the runner's temp file, and
	// no step writes release-notes.md into the tree.
	const notesFile = `$RUNNER_TEMP/release-notes.md`
	if run, _ := steps[notes]["run"].(string); !strings.Contains(run, "> \""+notesFile+"\"") {
		t.Fatalf("%s: the notes step does not write %s outside the checkout: %q", releaseWorkflowPath, notesFile, run)
	}
	if run, _ := steps[publish]["run"].(string); !strings.Contains(run, "--release-notes \""+notesFile+"\"") {
		t.Fatalf("%s: the publish does not read %s: %q", releaseWorkflowPath, notesFile, run)
	}
	for _, s := range steps {
		if run, _ := s["run"].(string); strings.Contains(run, "> release-notes.md") || strings.Contains(run, "--release-notes release-notes.md") {
			t.Fatalf("%s: a step names release-notes.md inside the checkout (goreleaser refuses a dirty tree): %q", releaseWorkflowPath, run)
		}
	}
	if run, _ := steps[edit]["run"].(string); !strings.Contains(run, "--notes-file \""+notesFile+"\"") {
		t.Fatalf("%s: the body is not set from the notes file outside the checkout: %q", releaseWorkflowPath, run)
	}
	for _, i := range []int{before, edit, after} {
		env := stepEnv(steps[i])
		if env["GH_TOKEN"] != "${{ secrets.GITHUB_TOKEN }}" {
			t.Fatalf("%s: the %q step reads no GH_TOKEN (round 2, note 1): env %v", releaseWorkflowPath, strings.TrimSpace(stepText(steps[i])), env)
		}
	}
	for _, s := range steps {
		if uses, _ := s["uses"].(string); strings.HasPrefix(uses, "actions/upload-artifact@") {
			t.Fatalf("%s: the publish job uploads a run artifact (the release is the one durable copy)", releaseWorkflowPath)
		}
	}
	for _, s := range steps {
		if uses, _ := s["uses"].(string); strings.HasPrefix(uses, "actions/checkout@") {
			with, _ := s["with"].(map[string]any)
			if with["fetch-depth"] != 0 || with["persist-credentials"] != false {
				t.Fatalf("%s: the publish job's checkout = %v (want fetch-depth 0, persist-credentials false)", releaseWorkflowPath, with)
			}
		}
	}
	// docs keeps its stable-only if.
	docs, ok := jobs["docs"]
	if !ok {
		t.Fatalf("%s: no docs job", releaseWorkflowPath)
	}
	if got := docs["if"]; !strings.Contains(fmtOf(got), "shape == 'stable'") {
		t.Fatalf("%s: the docs job's if = %v (it stays stable-only)", releaseWorkflowPath, got)
	}
}

func fmtOf(v any) string {
	s, _ := v.(string)
	return s
}

func TestReleaseWorkflowDockerJobBuildsTheClientImage(t *testing.T) {
	jobs := workflowJobs(t, releaseWorkflowPath)
	job, ok := jobs["docker"]
	if !ok {
		t.Fatalf("%s: no docker job", releaseWorkflowPath)
	}
	steps := jobSteps(t, releaseWorkflowPath, job)
	qemu := stepIndexOf(steps, "docker/setup-qemu-action@")
	buildx := stepIndexOf(steps, "docker/setup-buildx-action@")
	if qemu < 0 || buildx < 0 || qemu > buildx {
		t.Fatalf("%s: the docker job registers the emulator before the builder (qemu=%d buildx=%d)", releaseWorkflowPath, qemu, buildx)
	}
	bp := buildPushSteps(steps)
	client, ok := bp["docker/Dockerfile.client"]
	if !ok {
		t.Fatalf("%s: the docker job builds no client image (files: %v)", releaseWorkflowPath, keysOf(bp))
	}
	clientWith := stepWith(client)
	if clientWith["push"] != true || clientWith["platforms"] != "linux/amd64,linux/arm64" {
		t.Fatalf("%s: the client image's build = %v", releaseWorkflowPath, clientWith)
	}
	idx := stepBuildingFile(steps, "docker/Dockerfile.client")
	if idx < 1 {
		t.Fatalf("%s: the client build step not found", releaseWorkflowPath)
	}
	with := stepWith(steps[idx-1])
	if got := with["images"]; got != "${{ env.REGISTRY }}/${{ github.repository }}-client" {
		t.Fatalf("%s: the client image's name = %v", releaseWorkflowPath, got)
	}
	// The siblings' tag policy: the raw tag always, X.Y and latest on stable.
	tags := with["tags"].(string)
	for _, want := range []string{"type=raw,value=${{ github.ref_name }}", "type=semver,pattern={{major}}.{{minor}},enable=${{ env.PROMOTE }}", "type=raw,value=latest,enable=${{ env.PROMOTE }}"} {
		if !strings.Contains(tags, want) {
			t.Fatalf("%s: the client image's tags lack %q", releaseWorkflowPath, want)
		}
	}
	if !strings.Contains(clientWith["build-args"].(string), "VERSION=${{ github.ref_name }}") {
		t.Fatalf("%s: the client image's VERSION build-arg is not the tag", releaseWorkflowPath)
	}
}

func TestClientImageDockerignoreKeepsTheBuildContext(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(clientDockerfilePath), "Dockerfile.client.dockerignore"))
	if err != nil {
		t.Fatalf("%v", err)
	}
	for _, kept := range []string{"go.mod", "go.sum", "cmd", "internal", "scripts"} {
		if kept == "scripts" {
			continue // scripts/ is not excluded; the file must not name it
		}
		if strings.Contains(string(raw), "\n"+kept+"\n") {
			t.Fatalf("the context excludes %s, which the build needs", kept)
		}
	}
	if strings.Contains(string(raw), "\nscripts\n") {
		t.Fatalf("the context excludes scripts/, which carries testo.sh")
	}
	if !strings.Contains(string(raw), "\nweb\n") {
		t.Fatalf("the context does not exclude web/ (the thin client needs none of it)")
	}
}
