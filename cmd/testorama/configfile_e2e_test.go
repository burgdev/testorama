// configfile_e2e_test.go — integration tests for the global config file
// (change add-config-file): the persistent --config flag, the file-aware
// subcommands (migrate, doctor, serve), env-beats-file on a real boot,
// and the export → file → clean-boot round-trip, all against the real
// binary spawned like an operator would run it.
package main

import (
	"fmt"
	"github.com/burgdev/testorama/internal/commands"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	cmd := e2eCommand(bin, append([]string{"--config", cfgPath}, args...)...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestE2EConfigFileCleanBoot drives the whole story: one file, no env —
// migrate and doctor run through it, serve boots on it, doctor reports
// it, and env still overrides the file on a real boot.
func TestE2EConfigFileCleanBoot(t *testing.T) {
	bin := testoramaBin(t)
	tmp := t.TempDir()
	cfgPath := configFileFixture(t, tmp, "127.0.0.1:0")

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

	// serve boots on the file alone (no TESTORAMA_* env at all) via atomic :0.
	var logs syncBuf
	// The server's cleanup is the helper's (design 6.1): the group is ended
	// and the one Wait observed. Each server takes its own, so the last
	// registered runs first, as before.
	p := newE2EProc(bin, "--config", cfgPath, "serve")
	p.cmd.Stdout = &logs
	p.cmd.Stderr = &logs
	p.start(t)
	base := waitForServeBanner(t, &logs, p.exited)
	waitE2EHealth(t, base, "", &logs, p.exited)

	// env beats the file on a real boot: write a second config whose [server].addr
	// equals server 1's still-bound address (so obeying the file would fail
	// EADDRINUSE), override with TESTORAMA_ADDR=127.0.0.1:0, and assert a distinct URL.
	tmp2 := t.TempDir()
	overrideCfg := configFileFixture(t, tmp2, strings.TrimPrefix(base, "http://"))
	var logs2 syncBuf
	p2 := newE2EProc(bin, "--config", overrideCfg, "serve")
	p2.cmd.Env = append(e2eBaseEnv(), "TESTORAMA_ADDR=127.0.0.1:0")
	p2.cmd.Stdout = &logs2
	p2.cmd.Stderr = &logs2
	p2.start(t)
	base2 := waitForServeBanner(t, &logs2, p2.exited)
	if base2 == base {
		t.Fatalf("TESTORAMA_ADDR override bound the same URL %s as server 1", base2)
	}
	waitE2EHealth(t, base2, "", &logs2, p2.exited)
}

// TestE2EConfigExportRoundTrip: export --format toml output boots as a
// config file verbatim — the operator's snapshot/restore path.
func TestE2EConfigExportRoundTrip(t *testing.T) {
	bin := testoramaBin(t)
	tmp := t.TempDir()
	cfgPath := configFileFixture(t, tmp, "127.0.0.1:0")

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
	var logs syncBuf
	// The server's cleanup is the helper's (design 6.1): the group is ended
	// and the one Wait observed.
	p := newE2EProc(bin, "--config", exported, "serve")
	p.cmd.Stdout = &logs
	p.cmd.Stderr = &logs
	p.start(t)
	base := waitForServeBanner(t, &logs, p.exited)
	waitE2EHealth(t, base, "", &logs, p.exited)
}
