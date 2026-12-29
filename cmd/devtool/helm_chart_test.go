package main

// helm_chart_test.go — the static pins of openspec add-helm-chart (P4,
// P5, P6): the chart's letter (Chart.yaml's shape, no Secret/ConfigMap/
// ServiceAccount/CRD template, the Deployment's page-facts, every
// TESTORAMA_* name the chart sets one the server binary reads), the
// `helm` job's shape in ci.yaml (the workflow laws, the pinned install,
// the aggregator's always-required loop) and release.yml tag-guard's
// appVersion step. The renders' facts are scripts/ci/helm-chart.sh's
// (P1, P2, P3, P8); a render cannot show the chart's kinds, the
// environment's names, the job's shape or the guard's step — this read
// does. The workflows and the chart metadata are parsed as YAML
// (go.yaml.in/yaml/v3, the release_workflow_test.go precedent); the
// templates and the values files are read as text.
//
// NAMED MUTANTS: M9 (a TESTORAMA_OIDC_CLIENT_SECRET env entry) and M11
// (TESTORAMA_ADDR at 127.0.0.1:8080) red TestHelmChartLetter; M10 (a
// templates/secret.yaml) reds its allowed-kinds read; M17 (an image tag
// pinned in values.production.yaml) reds the tag reads; M20 (appVersion
// without its v) reds the appVersion pin; M12 (helm gone from the
// aggregator's needs or its first loop) and M13 (a job-level env:
// naming the runner context — actionlint in ci-checks reds it first)
// red TestHelmChartCIJob; M14 (the appVersion step dropped, or placed
// before the checkout) reds TestHelmChartReleaseGuard.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	helmChartDir      = "../../deploy/helm/testorama"
	helmValuesProd    = "../../deploy/helm/values.production.yaml"
	helmSchemaPath    = "../../schemas/config.v1.json"
	ciWorkflowPath    = "../../.github/workflows/ci.yaml"
	helmDigestConst   = "a7f81ce08007091b86d8bd696eb4d86b8d0f2e1b9f6c714be62f82f96a594496"
	helmPinnedVersion = "v3.19.0"
)

// readText reads a file the readYAML precedent cannot parse (templates,
// values files) and returns its lines.
func readText(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the repository's own chart, values file or schema at a fixed relative path under test; no untrusted input
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return string(raw)
}

// helmTemplatePaths lists the chart's template files, .yaml and .tpl.
func helmTemplatePaths(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(helmChartDir, "templates"))
	if err != nil {
		t.Fatalf("templates: %v", err)
	}
	paths := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		paths = append(paths, filepath.Join(helmChartDir, "templates", e.Name()))
	}
	return paths
}

// helmEnvNames collects every TESTORAMA_* name the chart sets: the
// `- name:` entries of the templates and of the two values files
// (extraEnv included). The chart never restates what a variable means,
// so its own files are the whole surface (design §1: the pin reads the
// chart's own files, an operator's extraEnv is the operator's).
func helmEnvNames(t *testing.T, texts ...string) []string {
	t.Helper()
	re := regexp.MustCompile(`name:\s*(TESTORAMA_[A-Z0-9_]+)`)
	seen := map[string]bool{}
	var out []string
	for _, text := range texts {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			if !seen[m[1]] {
				seen[m[1]] = true
				out = append(out, m[1])
			}
		}
	}
	return out
}

// schemaEnvNames reads the generated configuration schema the same way:
// every TESTORAMA_* string it carries. A SUFFICIENT list, never a
// complete one (design §1) — the one name outside it the chart sets,
// TESTORAMA_TUS_STAGING_DIR, is cited by its reading site and allowed
// explicitly below.
func schemaEnvNames(t *testing.T) map[string]bool {
	t.Helper()
	re := regexp.MustCompile(`TESTORAMA_[A-Z0-9_]+`)
	names := map[string]bool{}
	for _, m := range re.FindAllString(readText(t, helmSchemaPath), -1) {
		names[m] = true
	}
	if len(names) == 0 {
		t.Fatalf("%s: no TESTORAMA_* names read — the schema's shape changed", helmSchemaPath)
	}
	return names
}

func TestHelmChartLetter(t *testing.T) {
	// ── Chart.yaml: one library-free chart, the tag with its v ──
	chart := readYAML(t, filepath.Join(helmChartDir, "Chart.yaml"))
	if got, _ := chart["apiVersion"].(string); got != "v2" {
		t.Fatalf("Chart.yaml apiVersion = %v, want v2", got)
	}
	if got, _ := chart["name"].(string); got != "testorama" {
		t.Fatalf("Chart.yaml name = %v, want testorama", got)
	}
	if got, _ := chart["type"].(string); got != "application" {
		t.Fatalf("Chart.yaml type = %v, want application", got)
	}
	if _, ok := chart["dependencies"]; ok {
		t.Fatalf("Chart.yaml carries dependencies — the chart is library-free (no subchart, no library)")
	}
	if _, ok := chart["icon"]; ok {
		t.Fatalf("Chart.yaml carries an icon — lint's INFO line names its absence; nothing ships one")
	}
	version, _ := chart["version"].(string)
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(version) {
		t.Fatalf("Chart.yaml version = %q, want a bare semver (the chart's own version)", version)
	}
	appVersion, _ := chart["appVersion"].(string)
	if !regexp.MustCompile(`^v\d+\.\d+\.\d+`).MatchString(appVersion) {
		t.Fatalf("Chart.yaml appVersion = %q, want the release tag WITH its v (it is the default image tag)", appVersion)
	}

	// ── the templates' kinds: the page's objects and the chart's two
	// additions, nothing else — a Secret, a ConfigMap, a ServiceAccount
	// or a CRD template reds here ──
	allowedKinds := map[string]bool{
		"Deployment":          true,
		"Job":                 true,
		"Service":             true,
		"Ingress":             true,
		"PodDisruptionBudget": true,
	}
	kindRe := regexp.MustCompile(`(?m)^kind:\s*([A-Za-z]+)\s*$`)
	kinds := map[string]bool{}
	for _, path := range helmTemplatePaths(t) {
		for _, m := range kindRe.FindAllStringSubmatch(readText(t, path), -1) {
			kinds[m[1]] = true
		}
	}
	if len(kinds) == 0 {
		t.Fatalf("no kind: lines read across the chart's templates")
	}
	for kind := range kinds {
		if !allowedKinds[kind] {
			t.Fatalf("a template renders kind: %s — the chart renders no Secret, ConfigMap, ServiceAccount or CRD", kind)
		}
	}
	for _, want := range []string{"Deployment", "Job", "Service"} {
		if !kinds[want] {
			t.Fatalf("the chart's templates render no kind: %s", want)
		}
	}

	// ── the Deployment template carries the page's facts ──
	deployment := readText(t, filepath.Join(helmChartDir, "templates", "deployment.yaml"))
	for _, pin := range []struct{ what, needle string }{
		{"uid 65532 (the distroless nonroot user)", "runAsUser: 65532"},
		{"a read-only root filesystem", "readOnlyRootFilesystem: true"},
		{"TESTORAMA_ADDR at the reachable address (the binary's default bind is a loopback)", "value: 0.0.0.0:8080"},
		{"the /tmp emptyDir (every S3 put is spooled through it)", "mountPath: /tmp"},
		{"the liveness probe on /healthz", "path: /healthz"},
		{"the readiness probe on /readyz", "path: /readyz"},
		{"the probes on the container's port", "port: 8080"},
	} {
		if !strings.Contains(deployment, pin.needle) {
			t.Fatalf("deployment.yaml lacks %s (%q)", pin.what, pin.needle)
		}
	}
	// The grace a stop needs (openspec fix-micro-2026-12-29-docs-and-gates,
	// item 8: a stop takes up to 49 s, Kubernetes' default kills at 30), in
	// the chart and in the page's manifest it mirrors.
	for _, path := range []string{filepath.Join(helmChartDir, "templates", "deployment.yaml"), "../../docs-site/docs/self-hosting/kubernetes.md"} {
		if !regexp.MustCompile(`(?m)^\s+terminationGracePeriodSeconds: 60\b`).MatchString(readText(t, path)) {
			t.Errorf("%s: the Deployment sets no terminationGracePeriodSeconds: 60", path)
		}
	}
	if !strings.Contains(deployment, "- serve") {
		t.Fatalf("deployment.yaml does not run serve as the entrypoint's argument")
	}
	if !strings.Contains(deployment, "--no-migrate") {
		t.Fatalf("deployment.yaml runs no --no-migrate — with migrations.enabled the pods boot without migrating (one migrator: the hook Job)")
	}
	if strings.Contains(deployment, "emptyDir") == false {
		t.Fatalf("deployment.yaml carries no emptyDir — the page's /tmp and /data")
	}
	if strings.Contains(deployment, "testorama-ui") {
		t.Fatalf("deployment.yaml mentions the UI image — the chart deploys the server image alone (the master's ruling)")
	}

	// ── the Service template carries no sessionAffinity ──
	service := readText(t, filepath.Join(helmChartDir, "templates", "service.yaml"))
	if regexp.MustCompile(`(?m)^\s*sessionAffinity\s*:`).MatchString(service) {
		t.Fatalf("service.yaml renders a sessionAffinity key — no sessionAffinity at any replica count (the state stores' law)")
	}

	// ── the migrate Job's pod template carries no label the Service
	// selects: a Job pod has no readiness probe — it is Ready as soon
	// as its container starts — and runs migrate, listening on
	// nothing; with the selector labels it would join the Service's
	// ready endpoints for the whole pre-upgrade hook and refuse the
	// traffic routed to it (the code review of the landing, D1) ──
	job := readText(t, filepath.Join(helmChartDir, "templates", "migrate-job.yaml"))
	jobTemplate := job[strings.Index(job, "  template:"):]
	for _, banned := range []string{"testorama.selectorLabels", "app.kubernetes.io/name:", "app.kubernetes.io/instance:"} {
		if strings.Contains(jobTemplate, banned) {
			t.Fatalf("migrate-job.yaml's pod template carries %q — the Service selects it; the migrate pod would join the ready endpoints for the whole hook", banned)
		}
	}
	if !strings.Contains(jobTemplate, "app.kubernetes.io/component: migrate") {
		t.Fatalf("migrate-job.yaml's pod template carries no component label — the migrate pod must be identifiable outside the Service's selector")
	}
	if !strings.Contains(service, "testorama.selectorLabels") {
		t.Fatalf("service.yaml's selector is not the selectorLabels helper — the pair pin reads the selector through it")
	}
	if !strings.Contains(deployment, "testorama.selectorLabels") {
		t.Fatalf("deployment.yaml's pod template carries no selectorLabels — the Service would select nothing")
	}

	// ── every TESTORAMA_* name the chart sets is one the binary reads ──
	var texts []string
	for _, path := range helmTemplatePaths(t) {
		texts = append(texts, readText(t, path))
	}
	texts = append(texts, readText(t, filepath.Join(helmChartDir, "values.yaml")), readText(t, helmValuesProd))
	schema := schemaEnvNames(t)
	allowed := map[string]bool{"TESTORAMA_TUS_STAGING_DIR": true} // (*Server).tusStagingDir, internal/server/tus.go
	for name := range schema {
		allowed[name] = true
	}
	for _, name := range helmEnvNames(t, texts...) {
		if !allowed[name] {
			t.Fatalf("the chart sets %s — no template or values file may set a name the server binary does not read (the generated schema schemas/config.v1.json, or a name cited by its reading site)", name)
		}
	}

	// ── neither values file pins an image tag ──
	valuesDefault := readText(t, filepath.Join(helmChartDir, "values.yaml"))
	if !regexp.MustCompile(`(?m)^\s*tag:\s*""\s*$`).MatchString(valuesDefault) {
		t.Fatalf("values.yaml image.tag is not empty — the default tag is the chart's appVersion (a tag that exists at every release)")
	}
	tagRe := regexp.MustCompile(`(?m)^\s*tag:`)
	if tagRe.MatchString(readText(t, helmValuesProd)) {
		t.Fatalf("values.production.yaml pins an image tag — the file must not go stale: the tag is the chart's appVersion")
	}
}

func TestHelmChartCIJob(t *testing.T) {
	jobs := workflowJobs(t, ciWorkflowPath)
	job, ok := jobs["helm"]
	if !ok {
		t.Fatalf("ci.yaml carries no helm job — the chart's gate (openspec add-helm-chart)")
	}
	// The workflow laws: no `if`, no `needs`, no job-level `env:` (the
	// `runner` context exists at step level only), no job-level
	// `permissions` (the workflow's contents: read covers it).
	for _, banned := range []string{"if", "needs", "env", "permissions"} {
		if _, ok := job[banned]; ok {
			t.Fatalf("the helm job carries %s: — %s is not among the job's laws (the aggregator requires it on every event; the workflow's top-level permissions cover it)", banned, banned)
		}
	}
	if got, _ := job["runs-on"].(string); got != "ubuntu-latest" {
		t.Fatalf("helm runs-on = %v, want ubuntu-latest", got)
	}
	if got, ok := job["timeout-minutes"].(int); !ok || got != 10 {
		t.Fatalf("helm timeout-minutes = %v, want 10 (an explicit timeout)", got)
	}
	defaults, _ := job["defaults"].(map[string]any)
	run, _ := defaults["run"].(map[string]any)
	if got, _ := run["shell"].(string); got != "bash" {
		t.Fatalf("helm defaults.run.shell = %v, want bash", got)
	}

	steps := jobSteps(t, ciWorkflowPath, job)
	if len(steps) != 3 {
		t.Fatalf("the helm job carries %d steps, want 3: checkout, the pinned install, the script", len(steps))
	}
	// Step 0: the checkout, no credentials persisted.
	uses, _ := steps[0]["uses"].(string)
	if !strings.HasPrefix(uses, "actions/checkout@") {
		t.Fatalf("helm step 0 is %q, want the checkout", uses)
	}
	if !regexp.MustCompile(`@[0-9a-f]{40}$`).MatchString(uses) {
		t.Fatalf("helm checkout uses %q — every uses: is a commit SHA (its version comment travels in the file)", uses)
	}
	if got, _ := stepWith(steps[0])["persist-credentials"].(bool); !ok || got {
		t.Fatalf("helm checkout persists credentials (persist-credentials: false is the file's law)")
	}
	// Step 1: the pinned Helm install — the release tarball, the digest
	// recorded here, the nested archive unpacked with
	// --strip-components 1, and the version echoed.
	install := stepText(steps[1])
	if !strings.Contains(install, "get.helm.sh/helm-"+helmPinnedVersion+"-linux-amd64.tar.gz") {
		t.Fatalf("the install step does not name the pinned Helm %s tarball", helmPinnedVersion)
	}
	if !strings.Contains(install, helmDigestConst) {
		t.Fatalf("the install step does not carry the recorded sha256 digest")
	}
	if !strings.Contains(install, "sha256sum -c") {
		t.Fatalf("the install step does not verify the tarball (sha256sum -c, the just/sqlc pattern)")
	}
	if !strings.Contains(install, "--strip-components 1") || !strings.Contains(install, "linux-amd64/helm") {
		t.Fatalf("the install step unpacks the flat way — Helm's archive is NESTED (linux-amd64/helm): the sqlc step's form installs nothing")
	}
	if !strings.Contains(install, "helm version") {
		t.Fatalf("the install step does not echo helm version (the digest travels in its line)")
	}
	// Step 2: ONE script, nothing else of the product.
	script := stepText(steps[2])
	if !strings.Contains(script, "bash scripts/ci/helm-chart.sh deploy/helm/testorama") {
		t.Fatalf("helm step 2 is not the chart gate script: %q", strings.TrimSpace(script))
	}
	// Every uses in the job a SHA.
	for i, s := range steps {
		if u, ok := s["uses"].(string); ok && !regexp.MustCompile(`@[0-9a-f]{40}$`).MatchString(u) {
			t.Fatalf("helm step %d uses %q — every uses: is a commit SHA with its version comment", i, u)
		}
	}

	// The aggregator: needs carries helm, RES_HELM rides needs.helm.result,
	// and the first required loop names helm — required on every event.
	agg, ok := jobs["ci"]
	if !ok {
		t.Fatalf("ci.yaml carries no ci aggregator")
	}
	rawNeeds, _ := agg["needs"].([]any)
	hasHelm := false
	for _, n := range rawNeeds {
		if n == "helm" {
			hasHelm = true
		}
	}
	if !hasHelm {
		t.Fatalf("the ci aggregator's needs does not carry helm — a red chart must never merge")
	}
	aggSteps := jobSteps(t, ciWorkflowPath, agg)
	env := stepEnv(aggSteps[0])
	if got, _ := env["RES_HELM"].(string); got != "${{ needs.helm.result }}" {
		t.Fatalf("the aggregator's RES_HELM = %v, want needs.helm.result", got)
	}
	loops := 0
	for _, s := range aggSteps {
		runText, _ := s["run"].(string)
		if strings.Contains(runText, `"plan:$RES_PLAN"`) {
			loops++
			if !strings.Contains(runText, `"helm:$RES_HELM"`) {
				t.Fatalf("the aggregator's always-required loop does not name helm (its pairs: %q)", firstLoopPairs(runText))
			}
			if !strings.Contains(runText, `"ci-checks:$RES_CHECKS"`) {
				t.Fatalf("the aggregator's always-required loop lost ci-checks")
			}
		}
	}
	if loops == 0 {
		t.Fatalf("the aggregator's first required loop (plan, ci-checks) is gone")
	}
}

// firstLoopPairs returns the loop line for the failure message.
func firstLoopPairs(runText string) string {
	for _, line := range strings.Split(runText, "\n") {
		if strings.Contains(line, `"plan:$RES_PLAN"`) {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

func TestHelmChartReleaseGuard(t *testing.T) {
	jobs := workflowJobs(t, releaseWorkflowPath)
	guard, ok := jobs["tag-guard"]
	if !ok {
		t.Fatalf("release.yml carries no tag-guard job")
	}
	steps := jobSteps(t, releaseWorkflowPath, guard)
	shape := stepIndexOf(steps, "only vX.Y.Z")
	checkout := stepIndexOf(steps, "actions/checkout@")
	appVersion := stepIndexOf(steps, "Chart.yaml appVersion")
	heavy := stepIndexOf(steps, "heavy-json")
	for name, idx := range map[string]int{"the tag-shape guard": shape, "the checkout": checkout, "the appVersion step": appVersion, "the heavy-manifest read": heavy} {
		if idx < 0 {
			t.Fatalf("tag-guard's steps lack %s", name)
		}
	}
	if shape >= checkout || checkout >= appVersion || appVersion >= heavy {
		t.Fatalf("tag-guard's order is wrong: shape=%d checkout=%d appVersion=%d heavy=%d — the appVersion step sits AFTER the checkout and BEFORE the heavy-manifest read", shape, checkout, appVersion, heavy)
	}
	guardText := stepText(steps[appVersion])
	if !strings.Contains(guardText, `^appVersion: \"$GITHUB_REF_NAME\"$`) {
		t.Fatalf("the appVersion step does not compare the tag with the chart's line: %q", strings.TrimSpace(guardText))
	}
	if !strings.Contains(guardText, "::error::deploy/helm/testorama/Chart.yaml appVersion does not name") {
		t.Fatalf("the appVersion step's refusal does not name the file")
	}
}
