package main

// wait_own_server_test.go — A LISTENER WITHOUT A PID IS READ AGAIN
// (openspec fix-micro-2026-12-29-docs-and-gates, item 5). `ss` can list a
// just-bound socket before it has matched it to a process; the wait refused
// that as a stranger. The probe replaces `ss` and `curl` with stand-ins, so
// the race is staged and never waited for.
//
// THE NAMED MUTANTS: no second read reds the late-pid cell; a second read
// with no bound reds the never-a-pid cell; a second read for a listener that
// names a stranger's pid reds the stranger cell.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const waitOwnServerScript = "../../scripts/wait-own-server.sh"

// TestWaitOwnServerReadsAPidlessListenerAgain runs the wait against a
// stand-in `ss` whose answer changes with the number of reads. The recorded
// "server" is this test's own process.
func TestWaitOwnServerReadsAPidlessListenerAgain(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("bash is not on PATH (%v)", err)
	}
	self, err := os.Readlink("/proc/self/exe")
	if err != nil {
		t.Skipf("no /proc: the wait reads it (%v)", err)
	}
	pid := os.Getpid()
	const port = "18999"
	bare := "LISTEN 0 4096 127.0.0.1:" + port + " 0.0.0.0:*"
	owned := func(p int) string { return fmt.Sprintf(`%s users:(("server",pid=%d,fd=3))`, bare, p) }
	for _, cell := range []struct {
		name        string
		first, then string // ss's line for the first three reads, then after
		ready       bool
		says        string
		reads       int
	}{
		{"the pid is matched late", bare, owned(pid), true, "", 4},
		{"no pid is ever matched", bare, bare, false, "another user's process", 9},
		{"a stranger with a pid is refused at once", owned(pid + 1), owned(pid + 1), false, "not by this recipe's server", 1},
	} {
		t.Run(cell.name, func(t *testing.T) {
			dir := t.TempDir()
			count := filepath.Join(dir, "reads")
			write := func(name, body string, mode os.FileMode) {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(body), mode); err != nil {
					t.Fatal(err)
				}
			}
			write("first", cell.first+"\n", 0o600)
			write("then", cell.then+"\n", 0o600)
			write("pid", strconv.Itoa(pid)+"\n", 0o600)
			write("ss", "#!/bin/sh\nd=$(dirname \"$0\")\necho >>\"$d/reads\"\n"+
				"if [ \"$(wc -l <\"$d/reads\")\" -le 3 ]; then cat \"$d/first\"; else cat \"$d/then\"; fi\n", 0o700)
			write("curl", "#!/bin/sh\nexit 0\n", 0o700)
			cmd := exec.Command(bash, waitOwnServerScript, filepath.Join(dir, "pid"), self, port) //nolint:gosec // G204: the repository's own script over the test's scratch files
			cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			if (err == nil) != cell.ready {
				t.Fatalf("ready = %v, want %v: %v\n%s", err == nil, cell.ready, err, out)
			}
			if !strings.Contains(string(out), cell.says) {
				t.Fatalf("the refusal does not say %q:\n%s", cell.says, out)
			}
			raw, err := os.ReadFile(count) //nolint:gosec // G304: the test's own scratch file
			if err != nil {
				t.Fatal(err)
			}
			if reads := strings.Count(string(raw), "\n"); reads != cell.reads {
				t.Fatalf("ss was read %d times, want %d\n%s", reads, cell.reads, out)
			}
		})
	}
}
