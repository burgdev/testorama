// configfile_e2e_test.go — integration tests for the global config file
// (change add-config-file): the persistent --config flag, the file-aware
// subcommands (migrate, doctor, serve), env-beats-file on a real boot,
// and the export → file → clean-boot round-trip, all against the real
// binary spawned like an operator would run it.
package main

import (
	"fmt"
	"github.com/burgdev/testorama/internal/commands"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestSplitConfigFlag pins the persistent-flag extraction: any position,
// both spellings, loud failure on a missing path.
func TestSplitConfigFlag(t *testing.T) {
	cases := []struct {
		name, in string
		wantRest []string
		wantPath string
	}{
		{"before subcommand", "--config /a.toml serve --addr :1", []string{"serve", "--addr", ":1"}, "/a.toml"},
		{"equals form", "serve --config=/b.toml", []string{"serve"}, "/b.toml"},
		{"after flags", "serve --addr :1 --config /c.toml", []string{"serve", "--addr", ":1"}, "/c.toml"},
		{"no flag", "doctor", []string{"doctor"}, ""},
		{"two flags", "--config /d.toml migrate --config /d.toml", []string{"migrate"}, "/d.toml"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rest, path, err := commands.SplitConfigFlag(strings.Fields(tc.in))
			if err != nil {
				t.Fatalf("commands.SplitConfigFlag: %v", err)
			}
			if path != tc.wantPath || strings.Join(rest, " ") != strings.Join(tc.wantRest, " ") {
				t.Fatalf("got rest=%v path=%q, want rest=%v path=%q", rest, path, tc.wantRest, tc.wantPath)
			}
		})
	}
	if _, _, err := commands.SplitConfigFlag([]string{"--config"}); err == nil {
		t.Fatal("dangling --config accepted")
	}
	if _, _, err := commands.SplitConfigFlag([]string{"--config="}); err == nil {
		t.Fatal("empty --config= accepted")
	}
}

// configFileFixture writes a bootable testorama.toml (auth none,
// loopback bind, scratch sqlite/fs, disk-cap 1 so host disk state
// can't fail the boot — same policy as startE2EServer).
func configFileFixture(t *testing.T, dir, addr string) string {
	t.Helper()
	path := filepath.Join(dir, "testorama.toml")
	content := fmt.Sprintf(`
# fixture: everything a clean boot needs, no env required
[server]
addr = %q
roles = "all"

[db]
url = "sqlite://%s"

[storage]
url = "fs://%s"
disk_cap = 1.0

[auth]
mode = "none"

[ingest]
auto_create_projects = true
heartbeat_timeout = "15m"

[jobs]
sweep_interval = "30s"
`, addr, filepath.Join(dir, "db.sqlite"), filepath.Join(dir, "objects"))
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// runConfigCmd runs the binary with --config and returns combined
// output + exit status (a real operator invocation).
func runConfigCmd(t *testing.T, bin, cfgPath string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"--config", cfgPath}, args...)...) //nolint:gosec // G204: the suite's own binary under test (testoramaBin) with the test's own scratch config path and the callers' constant arguments (fix-lint-gosec, R-LG-6)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// waitHealthy polls /api/v1/health until 200 (startE2EServer budget).
func waitHealthy(t *testing.T, base string, logs fmt.Stringer) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/api/v1/health")
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if logs != nil {
		t.Fatalf("server never became healthy; logs:\n%s", logs.String())
	}
	t.Fatalf("server at %s never became healthy", base)
}

// TestE2EConfigFileCleanBoot drives the whole story: one file, no env —
// migrate and doctor run through it, serve boots on it, doctor reports
// it, and env still overrides the file on a real boot.
func TestE2EConfigFileCleanBoot(t *testing.T) {
	bin := testoramaBin(t)
	tmp := t.TempDir()
	port := freePort(t)
	cfgPath := configFileFixture(t, tmp, "127.0.0.1:"+strconv.Itoa(port))

	// migrate is file-aware (db.url from the file, not the default).
	if out, err := runConfigCmd(t, bin, cfgPath, "migrate"); err != nil {
		t.Fatalf("migrate via --config: %v\n%s", err, out)
	}

	// doctor runs on the file and reports which file was loaded.
	out, err := runConfigCmd(t, bin, cfgPath, "doctor")
	if err != nil {
		t.Fatalf("doctor via --config: %v\n%s", err, out)
	}
	if !strings.Contains(out, "config file") || !strings.Contains(out, "explicit") || !strings.Contains(out, cfgPath) {
		t.Fatalf("doctor does not report the loaded file:\n%s", out)
	}
	if !strings.Contains(out, "all checks passed") {
		t.Fatalf("doctor found failing checks:\n%s", out)
	}

	// serve boots on the file alone (no TESTORAMA_* env at all).
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	var logs strings.Builder
	// The server's cleanup is the helper's (design 6.1; at HEAD: the terminate
	// signal and one unbounded Wait): the group is ended and the one Wait
	// observed. Each server takes its own, so the last registered runs first,
	// as before.
	p := newE2EProc(bin, "--config", cfgPath, "serve")
	p.cmd.Stdout = &logs
	p.cmd.Stderr = &logs
	p.start(t)
	waitHealthy(t, base, &logs)

	// env beats the file on a real boot: same file, different port.
	port2 := freePort(t)
	var logs2 strings.Builder
	p2 := newE2EProc(bin, "--config", cfgPath, "serve")
	p2.cmd.Env = append(os.Environ(), "TESTORAMA_ADDR=127.0.0.1:"+strconv.Itoa(port2))
	p2.cmd.Stdout = &logs2
	p2.cmd.Stderr = &logs2
	p2.start(t)
	waitHealthy(t, "http://127.0.0.1:"+strconv.Itoa(port2), &logs2)
}

// TestE2EConfigExportRoundTrip: export --format toml output boots as a
// config file verbatim — the operator's snapshot/restore path.
func TestE2EConfigExportRoundTrip(t *testing.T) {
	bin := testoramaBin(t)
	tmp := t.TempDir()
	port := freePort(t)
	cfgPath := configFileFixture(t, tmp, "127.0.0.1:"+strconv.Itoa(port))

	if out, err := runConfigCmd(t, bin, cfgPath, "migrate"); err != nil {
		t.Fatalf("migrate: %v\n%s", err, out)
	}
	out, err := runConfigCmd(t, bin, cfgPath, "config", "export", "--format", "toml")
	if err != nil {
		t.Fatalf("config export --format toml: %v\n%s", err, out)
	}
	if !strings.Contains(out, "TESTORAMA_ADMIN_TOKEN") {
		t.Fatalf("export lacks the secret env placeholder:\n%s", out)
	}
	exported := filepath.Join(tmp, "exported.toml")
	if err := os.WriteFile(exported, []byte(out), 0o600); err != nil {
		t.Fatal(err)
	}

	// The exported file boots clean — same db, so migrations carry over.
	var logs strings.Builder
	// The server's cleanup is the helper's (design 6.1; at HEAD: the terminate
	// signal and one unbounded Wait): the group is ended and the one Wait
	// observed.
	p := newE2EProc(bin, "--config", exported, "serve")
	p.cmd.Stdout = &logs
	p.cmd.Stderr = &logs
	p.start(t)
	waitHealthy(t, "http://127.0.0.1:"+strconv.Itoa(port), &logs)
}
