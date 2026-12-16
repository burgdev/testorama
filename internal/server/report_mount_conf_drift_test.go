// report_mount_conf_drift_test.go — P3 of openspec fix-awesome-trace-popup:
// the mount's one policy and one guard are the Go server's. The report
// mounts (/testruns/…) pass the proxy conf's server-owned-planes block
// untouched: no add_header Content-Security-Policy and no injected script
// (no sub_filter, no inline <script>) — the mount's policy is the header
// routes_reports.go's serveShell writes, and its guard is the shell's own
// window.open script that ShellHTML writes (openspec design §1). The two
// other confs stay what they are: the static variant's nginx-default.conf
// mirrors uiBaseCSP on the SPA's locations alone (its report mounts live on
// the API origin, never on this image), and the split-mode api-edge.conf is
// a plain proxy.
//
// A drift guard (no mutant): a policy or a script appearing on the mount's
// location, a policy leaving the SPA's locations, or a location renamed
// out from under this read reds here.
package server_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// readRepoFile reads a file by its repo-relative path (internal/server →
// repo root is ../..).
func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return string(b)
}

// nginxLocationBody returns the body of the `location <header> {` block
// whose header text is exactly `header` (from its `{` to its matching
// `}`), comments included.
func nginxLocationBody(t *testing.T, conf, header string) string {
	t.Helper()
	i := strings.Index(conf, header+" {")
	if i < 0 {
		t.Fatalf("no `location %s {` block in the conf", header)
	}
	rest := conf[i+len(header)+2:]
	depth := 1
	for j := 0; j < len(rest); j++ {
		switch rest[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return rest[:j]
			}
		}
	}
	t.Fatalf("location %s never closes", header)
	return ""
}

// assertNoPolicyNoScript asserts a block adds no Content-Security-Policy
// and injects no script.
func assertNoPolicyNoScript(t *testing.T, where, body string) {
	t.Helper()
	for _, banned := range []string{"Content-Security-Policy", "sub_filter", "<script"} {
		if strings.Contains(body, banned) {
			t.Errorf("%s carries %q — the Go header and the shell's own guard are the mount's one policy and one guard", where, banned)
		}
	}
}

// TestReportMountConfOnePolicyOneGuard (P3): the proxy conf's
// server-owned-planes block (the /api, /testruns and /files prefixes — the
// report mounts ride it) is policy-free and script-free, while the SPA's
// two locations carry the policy; the static variant's conf emits its
// policy on the SPA's locations only; the API edge emits none.
func TestReportMountConfOnePolicyOneGuard(t *testing.T) {
	t.Parallel()

	proxy := readRepoFile(t, "docker/nginx-proxy.conf")
	mount := "location ~ ^/(api|testruns|files)/"
	mountBody := nginxLocationBody(t, proxy, mount)
	if !strings.Contains(mountBody, "proxy_pass") {
		t.Errorf("%s no longer proxies to the server", mount)
	}
	assertNoPolicyNoScript(t, "docker/nginx-proxy.conf "+mount, mountBody)
	// The SPA's locations are where the proxy conf's policy lives.
	spaPolicy := 0
	for _, loc := range []string{"location = /index.html", "location /"} {
		if strings.Contains(nginxLocationBody(t, proxy, loc), "Content-Security-Policy") {
			spaPolicy++
		}
	}
	if spaPolicy != 2 {
		t.Errorf("docker/nginx-proxy.conf: the SPA's two locations carrying the policy = %d, want 2", spaPolicy)
	}

	// The static variant: every policy line sits in one of the SPA's two
	// locations — and the conf proxies nothing (the report mounts live on
	// the API origin).
	def := readRepoFile(t, "docker/nginx-default.conf")
	inSPA := 0
	for _, loc := range []string{"location = /index.html", "location /"} {
		inSPA += strings.Count(nginxLocationBody(t, def, loc), "Content-Security-Policy")
	}
	if total := strings.Count(def, "Content-Security-Policy"); total != inSPA {
		t.Errorf("docker/nginx-default.conf: %d policy lines, %d of them on the SPA's locations — a policy left the SPA's locations", total, inSPA)
	}
	if inSPA != 2 {
		t.Errorf("docker/nginx-default.conf: the SPA's two locations carrying the policy = %d, want 2", inSPA)
	}
	if strings.Contains(def, "proxy_pass") || strings.Contains(def, "/testruns/") {
		t.Error("docker/nginx-default.conf proxies a server-owned plane: its report mounts live on the API origin")
	}

	// The split-mode API edge: a plain proxy to the server — no policy of
	// its own (the server's header passes), no injected script.
	edge := readRepoFile(t, "examples/config/ui-split/api-edge.conf")
	if !strings.Contains(edge, "proxy_pass") {
		t.Error("examples/config/ui-split/api-edge.conf no longer proxies to the server")
	}
	assertNoPolicyNoScript(t, "examples/config/ui-split/api-edge.conf", edge)
}
