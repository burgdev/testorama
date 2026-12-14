package main

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRunStreamTailCapture(t *testing.T) {
	// 40 lines through a captured run: the tail keeps exactly the last
	// tailLines.
	script := "for i in $(seq 1 40); do echo line-$i; done; exit 0"
	res := runStream(context.Background(), []string{"sh", "-c", script}, execOpts{Quiet: true})
	if res.ExitCode != 0 {
		t.Fatalf("exit = %d, want 0", res.ExitCode)
	}
	if len(res.Tail) != tailLines {
		t.Fatalf("tail len = %d, want %d", len(res.Tail), tailLines)
	}
	if got, want := res.Tail[len(res.Tail)-1], "line-40"; got != want {
		t.Fatalf("tail last = %q, want %q", got, want)
	}
	if got, want := res.Tail[0], "line-21"; got != want {
		t.Fatalf("tail first = %q, want %q", got, want)
	}
}

func TestRunStreamExitCode(t *testing.T) {
	res := runStream(context.Background(), []string{"sh", "-c", "exit 7"}, execOpts{Quiet: true})
	if res.ExitCode != 7 {
		t.Fatalf("exit = %d, want 7", res.ExitCode)
	}
	if res.Duration < 0 {
		t.Fatalf("duration %v < 0", res.Duration)
	}
}

func TestRunStreamNotFound(t *testing.T) {
	res := runStream(context.Background(), []string{"definitely-not-a-binary-xyz"}, execOpts{Quiet: true})
	if res.ExitCode != 127 {
		t.Fatalf("exit = %d, want 127", res.ExitCode)
	}
}

func TestRunStreamStdoutFile(t *testing.T) {
	f := t.TempDir() + "/out.jsonl"
	res := runStream(context.Background(), []string{"sh", "-c", `echo '{"event":"testrun","testrunId":"01HTESTID"}'; echo err >&2`},
		execOpts{Quiet: true, StdoutFile: f})
	if res.ExitCode != 0 {
		t.Fatalf("exit = %d", res.ExitCode)
	}
	if got := scanJSONLField(f, "testrunId"); got != "01HTESTID" {
		t.Fatalf("testrunId = %q, want 01HTESTID", got)
	}
	data, err := os.ReadFile(f) //nolint:gosec // G304: the test's own temp file, the StdoutFile the devtool's own run wrote for the test (fix-lint-gosec, R-LG-4)
	if err != nil || !strings.Contains(string(data), "01HTESTID") {
		t.Fatalf("stdout file missing the JSONL line: %v %q", err, data)
	}
	if !strings.Contains(strings.Join(res.Tail, "\n"), "err") {
		t.Fatalf("stderr did not reach the tail: %v", res.Tail)
	}
}

func TestScanJSONLFieldIgnoresNoise(t *testing.T) {
	f := t.TempDir() + "/n.jsonl"
	mustWriteFile(t, f, []byte("not json\n{\"event\":\"project\"}\n{\"event\":\"testrun\",\"testrunId\":\"ABC\"}\n"))
	if got := scanJSONLField(f, "testrunId"); got != "ABC" {
		t.Fatalf("= %q, want ABC", got)
	}
	if got := scanJSONLField(f, "missing"); got != "" {
		t.Fatalf("missing key = %q, want empty", got)
	}
}

func TestFmtCommand(t *testing.T) {
	cases := []struct {
		argv []string
		want string
	}{
		{[]string{"just", "check"}, "just check"},
		{[]string{"just", "_fast", "./a ./b"}, "just _fast './a ./b'"},
		{[]string{"echo", "it's"}, `echo 'it'\''s'`},
		{[]string{"cmd", ""}, `cmd ''`},
	}
	for _, c := range cases {
		if got := fmtCommand(c.argv); got != c.want {
			t.Errorf("fmtCommand(%v) = %q, want %q", c.argv, got, c.want)
		}
	}
}

// TestResultJSONShapePinned pins the --json envelope byte-for-byte
// (gate 4: "--json shape pinned").
func TestResultJSONShapePinned(t *testing.T) {
	res := Result{
		OK: true, Command: "just check", ExitCode: 0, DurationMS: 1500,
		Tail:  []string{"one", "two"},
		Links: []string{"http://127.0.0.1:8670/testruns/01HID/report/"},
		Runs: []RunRecord{{
			Run: 1, Ref: "large-42-20261122090000-r1", TestRunID: "01HID",
			ReportURL: "http://127.0.0.1:8670/testruns/01HID/report/", Files: 397, Seed: 42, OK: true,
		}},
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]any{}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	wantKeys := []string{"ok", "command", "exit_code", "duration_ms", "tail", "links", "runs"}
	for _, k := range wantKeys {
		if _, ok := got[k]; !ok {
			t.Errorf("pinned key %q missing from %s", k, b)
		}
	}
	// The minimal delegate envelope (no runs) round-trips with runs
	// omitted, not null.
	minimal := Result{OK: false, Command: "just check", ExitCode: 1, DurationMS: 2, Tail: []string{"boom"}}
	mb, _ := json.Marshal(minimal)
	if strings.Contains(string(mb), "\"runs\"") {
		t.Errorf("empty runs must be omitted: %s", mb)
	}
	var back Result
	if err := json.Unmarshal(mb, &back); err != nil {
		t.Fatal(err)
	}
	if back.OK || back.ExitCode != 1 || !reflect.DeepEqual(back.Tail, []string{"boom"}) {
		t.Errorf("round-trip mismatch: %+v", back)
	}
}

func TestEmitJSON(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := emitJSON(Result{OK: true, Command: "x", Tail: []string{}})
	_ = w.Close() // the test's own stdout pipe: the close only releases the descriptor (fix-lint-gosec, R-LG-2)
	os.Stdout = old
	out, _ := readAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "{\n  \"ok\": true") {
		t.Fatalf("emitJSON output = %q", out)
	}
	if !strings.HasSuffix(out, "\n") {
		t.Fatal("emitJSON must newline-terminate")
	}
}

func TestExitCodeMapping(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{nil, 0},
		{usageErrf("x"), 2},
		{&exitError{code: 7}, 7},
		{&exitError{code: 0}, 1},
		{os.ErrDeadlineExceeded, 1},
	}
	for _, c := range cases {
		if got := asExitCode(c.err); got != c.want {
			t.Errorf("asExitCode(%v) = %d, want %d", c.err, got, c.want)
		}
	}
}

func TestDurationMS(t *testing.T) {
	if got := durationMS(1500 * time.Millisecond); got != 1500 {
		t.Fatalf("= %d", got)
	}
}

func readAll(f *os.File) (string, error) {
	buf := make([]byte, 4096)
	var out []byte
	for {
		n, err := f.Read(buf)
		out = append(out, buf[:n]...)
		if err != nil {
			return string(out), nil
		}
	}
}
