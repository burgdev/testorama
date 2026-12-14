// verbosity_test.go — the global grammar pins (change add-cli-verbosity):
// the -v count ladder, the full precedence matrix (flags > env > default),
// the global-segment splitter, pflag cluster parsing (-vv, -qv, --verbose=2),
// the run --verbose == -v alias equivalence, per-level event rendering for
// the shared progress lane, and the json-lane neutrality pin.
package commands

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
)

// verbCase resets the accumulator + env for one resolution case.
func verbCase(t *testing.T, env map[string]string, fn func()) {
	t.Helper()
	ResetVerbosity()
	withEnv(t, env, fn)
	ResetVerbosity()
}

// parseVerbosity builds a run-shaped flag set, registers the grammar and
// parses args (fail-fast), leaving the accumulator primed for Resolve.
func parseVerbosity(t *testing.T, args ...string) {
	t.Helper()
	fs := pflag.NewFlagSet("run", pflag.ContinueOnError)
	RegisterVerbosityFlags(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatalf("parse %v: %v", args, err)
	}
}

func TestCountLevelLadder(t *testing.T) {
	for n, want := range map[int]cli.Level{
		-1: cli.LevelInfo, 0: cli.LevelInfo,
		1: cli.LevelVerbose,
		2: cli.LevelDebug,
		3: cli.LevelTrace, 7: cli.LevelTrace, // clamps past trace
	} {
		if got := cli.CountLevel(n); got != want {
			t.Fatalf("CountLevel(%d) = %v, want %v", n, got, want)
		}
	}
}

func TestParseLevelNames(t *testing.T) {
	for in, want := range map[string]cli.Level{
		"error": cli.LevelError, "ERROR": cli.LevelError,
		"warn": cli.LevelWarn, "warning": cli.LevelWarn,
		"info": cli.LevelInfo, "verbose": cli.LevelVerbose,
		"debug": cli.LevelDebug, "trace": cli.LevelTrace,
	} {
		got, ok := cli.ParseLevel(in)
		if !ok || got != want {
			t.Fatalf("ParseLevel(%q) = %v,%v want %v,true", in, got, ok, want)
		}
	}
	if got, ok := cli.ParseLevel("junk"); ok || got != cli.LevelInfo {
		t.Fatalf("ParseLevel(junk) = %v,%v want info,false", got, ok)
	}
}

// TestVerbosityPrecedenceMatrix walks the whole chain:
// --log-level > -v count > -q > TESTORAMA_LOG_LEVEL > TESTORAMA_VERBOSE >
// default(info).
func TestVerbosityPrecedenceMatrix(t *testing.T) {
	cases := []struct {
		name string
		args []string
		env  map[string]string
		want cli.Level
	}{
		{"default", nil, nil, cli.LevelInfo},
		{"q alone", []string{"-q"}, nil, cli.LevelWarn},
		{"single v", []string{"-v"}, nil, cli.LevelVerbose},
		{"double v", []string{"-vv"}, nil, cli.LevelDebug},
		{"triple v", []string{"-vvv"}, nil, cli.LevelTrace},
		{"v beats q", []string{"-q", "-v"}, nil, cli.LevelVerbose},
		{"log-level beats v count", []string{"--log-level", "error", "-vvv"}, nil, cli.LevelError},
		{"log-level beats q", []string{"--log-level", "debug", "-q"}, nil, cli.LevelDebug},
		{"q beats env level", []string{"-q"}, map[string]string{"TESTORAMA_LOG_LEVEL": "debug"}, cli.LevelWarn},
		{"env level alone", nil, map[string]string{"TESTORAMA_LOG_LEVEL": "debug"}, cli.LevelDebug},
		{"env verbose count", nil, map[string]string{"TESTORAMA_VERBOSE": "2"}, cli.LevelDebug},
		{"env verbose truthy", nil, map[string]string{"TESTORAMA_VERBOSE": "true"}, cli.LevelVerbose},
		{"env level beats env count", nil, map[string]string{"TESTORAMA_LOG_LEVEL": "warn", "TESTORAMA_VERBOSE": "3"}, cli.LevelWarn},
		{"flags beat both envs", []string{"-v"}, map[string]string{"TESTORAMA_LOG_LEVEL": "error", "TESTORAMA_VERBOSE": "1"}, cli.LevelVerbose},
		{"junk env level degrades", nil, map[string]string{"TESTORAMA_LOG_LEVEL": "junk"}, cli.LevelInfo},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := tc.env
			if env == nil {
				env = map[string]string{"TESTORAMA_LOG_LEVEL": "", "TESTORAMA_VERBOSE": ""}
			}
			verbCase(t, env, func() {
				parseVerbosity(t, tc.args...)
				if got := ResolveVerbosity(); got != tc.want {
					t.Fatalf("args %v env %v: level = %v, want %v", tc.args, tc.env, got, tc.want)
				}
			})
		})
	}
}

// TestVerbosityFlagForms: every spelling of the same word resolves alike.
func TestVerbosityFlagForms(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want cli.Level
	}{
		{[]string{"-v"}, cli.LevelVerbose},
		{[]string{"--verbose"}, cli.LevelVerbose},
		{[]string{"-v", "-v"}, cli.LevelDebug},
		{[]string{"-vv"}, cli.LevelDebug},
		{[]string{"-v", "-vv"}, cli.LevelTrace}, // cumulative
		{[]string{"--verbose=2"}, cli.LevelDebug},
		{[]string{"-v=2"}, cli.LevelDebug},
		{[]string{"-qv"}, cli.LevelVerbose}, // cluster: quiet + verbose
		{[]string{"--quiet"}, cli.LevelWarn},
		{[]string{"--quiet=false"}, cli.LevelInfo},
		{[]string{"--verbose=0"}, cli.LevelInfo},
		{[]string{"--log-level", "trace"}, cli.LevelTrace},
		{[]string{"--log-level=warn"}, cli.LevelWarn},
	} {
		verbCase(t, nil, func() {
			parseVerbosity(t, tc.args...)
			if got := ResolveVerbosity(); got != tc.want {
				t.Fatalf("args %v: level = %v, want %v", tc.args, got, tc.want)
			}
		})
	}
}

// TestVerbosityFlagRejectsJunk: bogus values are usage errors, not silently
// swallowed levels.
func TestVerbosityFlagRejectsJunk(t *testing.T) {
	for _, args := range [][]string{
		{"--log-level", "loud"}, {"--log-level"}, {"--verbose=lots"}, {"--quiet=maybe"},
	} {
		verbCase(t, nil, func() {
			fs := pflag.NewFlagSet("run", pflag.ContinueOnError)
			RegisterVerbosityFlags(fs)
			if err := fs.Parse(args); err == nil {
				t.Fatalf("parse %v: expected an error", args)
			}
		})
	}
}

// TestRunVerboseAliasEquivalence: `run --verbose` and `run -v` are the same
// word — identical level AND identical rendering (the legacy spelling is
// the global flag, not a per-command escape hatch).
func TestRunVerboseAliasEquivalence(t *testing.T) {
	render := func(args []string) (string, cli.Level) {
		var buf bytes.Buffer
		var lvl cli.Level
		verbCase(t, nil, func() {
			parseVerbosity(t, args...)
			lvl = ResolveVerbosity()
			pg := &progress{format: "text", w: &buf, tw: &buf, level: lvl, prefix: "testorama run"}
			pg.event("batch", "files", 3)
			pg.event("heartbeat", "at", int64(1))
		})
		return buf.String(), lvl
	}
	longOut, longLvl := render([]string{"--verbose"})
	shortOut, shortLvl := render([]string{"-v"})
	if longLvl != cli.LevelVerbose || shortLvl != cli.LevelVerbose {
		t.Fatalf("levels: --verbose=%v -v=%v, want verbose both", longLvl, shortLvl)
	}
	if longOut != shortOut || !strings.Contains(longOut, "testorama run: batch files=3") {
		t.Fatalf("rendering drifted:\n--verbose: %q\n-v:        %q", longOut, shortOut)
	}
	// And the env spelling matches too.
	verbCase(t, map[string]string{"TESTORAMA_VERBOSE": "1"}, func() {
		if got := ResolveVerbosity(); got != cli.LevelVerbose {
			t.Fatalf("TESTORAMA_VERBOSE=1 → %v, want verbose", got)
		}
	})
}

// TestSplitVerbosityFlags: the global segment strip in front of the
// subcommand — clusters, =forms, the -- terminator, unknown passthrough.
func TestSplitVerbosityFlags(t *testing.T) {
	verbCase(t, nil, func() {
		rest, err := SplitVerbosityFlags([]string{"-q", "test", "runs", "list"})
		if err != nil || len(rest) != 3 || rest[0] != "test" {
			t.Fatalf("strip -q: rest=%v err=%v", rest, err)
		}
		if got := ResolveVerbosity(); got != cli.LevelWarn {
			t.Fatalf("level after -q strip = %v", got)
		}
	})
	verbCase(t, nil, func() {
		rest, err := SplitVerbosityFlags([]string{"-vv", "--log-level", "warn", "run"})
		if err != nil || len(rest) != 1 || rest[0] != "run" {
			t.Fatalf("strip -vv --log-level: rest=%v err=%v", rest, err)
		}
		if got := ResolveVerbosity(); got != cli.LevelWarn { // log-level wins
			t.Fatalf("level = %v, want warn (log-level beats -vv)", got)
		}
	})
	verbCase(t, nil, func() {
		// Everything from -- on is the wrapped command's argv, verbatim.
		rest, err := SplitVerbosityFlags([]string{"-v", "run", "--", "pytest", "-vvv", "--verbose"})
		if err != nil {
			t.Fatalf("terminator case: %v", err)
		}
		want := []string{"run", "--", "pytest", "-vvv", "--verbose"}
		if strings.Join(rest, "\x00") != strings.Join(want, "\x00") {
			t.Fatalf("child argv not verbatim: %v", rest)
		}
	})
	verbCase(t, nil, func() {
		// Unknown flags pass through to the dispatcher.
		rest, err := SplitVerbosityFlags([]string{"-x", "run"})
		if err != nil || len(rest) != 2 {
			t.Fatalf("unknown flag passthrough: rest=%v err=%v", rest, err)
		}
	})
	verbCase(t, nil, func() {
		if _, err := SplitVerbosityFlags([]string{"--log-level"}); err == nil {
			t.Fatal("--log-level without a value must error")
		}
	})
}

// TestProgressLevelRenderingTable: the per-level event rendering for the
// shared progress lane (run/watch/upload alike). Contract lines survive
// every level; warn/error always print; batch/heartbeat need -v; tus
// byte-level needs -vv.
func TestProgressLevelRenderingTable(t *testing.T) {
	events := func(p *progress) {
		p.event("project", "project", "acme", "source", "flag")
		p.event("batch", "files", 12)
		p.event("heartbeat", "at", int64(7))
		p.event("tus", "file", "a.bin", "offset", int64(1), "total", int64(9))
		p.event("warn", "message", "watch out")
		p.event("error", "message", "boom")
		p.event("finish", "testrunId", "TR", "verdict", "passed")
		p.event("exit", "exitCode", 0)
	}
	for _, tc := range []struct {
		level cli.Level
		want  []string
	}{
		{cli.LevelError, []string{"error message=boom", "finish testrunId=TR", "exit exitCode=0"}},
		{cli.LevelWarn, []string{"warn message=watch out", "error message=boom", "finish testrunId=TR", "exit exitCode=0"}},
		{cli.LevelInfo, []string{"project project=acme", "warn message=watch out", "error message=boom", "finish testrunId=TR", "exit exitCode=0"}},
		{cli.LevelVerbose, []string{"project project=acme", "batch files=12", "heartbeat at=7", "warn message=watch out", "error message=boom", "finish testrunId=TR", "exit exitCode=0"}},
		{cli.LevelDebug, []string{"project project=acme", "batch files=12", "heartbeat at=7", "tus file=a.bin", "warn message=watch out", "error message=boom", "finish testrunId=TR", "exit exitCode=0"}},
		{cli.LevelTrace, []string{"project project=acme", "batch files=12", "heartbeat at=7", "tus file=a.bin", "warn message=watch out", "error message=boom", "finish testrunId=TR", "exit exitCode=0"}},
	} {
		var buf bytes.Buffer
		p := &progress{format: "text", w: &buf, tw: &buf, level: tc.level, prefix: "testorama run"}
		events(p)
		out := buf.String()
		for _, want := range tc.want {
			if !strings.Contains(out, "testorama run: "+want) {
				t.Fatalf("level %v: missing %q in:\n%s", tc.level, want, out)
			}
		}
		got := strings.Count(out, "testorama run: ")
		if got != len(tc.want) {
			t.Fatalf("level %v: %d lines printed, want exactly %d:\n%s", tc.level, got, len(tc.want), out)
		}
	}
}

// TestProgressJSONLevelNeutrality: the json lane is the machine contract —
// the ladder NEVER changes it (timestamps aside).
func TestProgressJSONLevelNeutrality(t *testing.T) {
	run := func(level cli.Level) string {
		var buf bytes.Buffer
		p := &progress{format: "json", w: &buf, tw: &buf, level: level, prefix: "x"}
		p.event("batch", "files", 5, "batchId", "B")
		p.event("heartbeat", "at", int64(9))
		p.event("warn", "message", "w")
		p.event("finish", "testrunId", "TR")
		out := regexp.MustCompile(`"ts":\d+`).ReplaceAllString(buf.String(), `"ts":0`)
		// every line still one valid json object
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			var obj map[string]any
			if err := json.Unmarshal([]byte(line), &obj); err != nil {
				t.Fatalf("bad json line at %v: %q: %v", level, line, err)
			}
		}
		return out
	}
	if run(cli.LevelError) != run(cli.LevelTrace) {
		t.Fatal("json lane changed with the level — the machine contract is not neutral")
	}
}

// TestProgressTextLaneStreamSplit: text lines land on tw (stderr in
// production), json on w — never mixed.
func TestProgressTextLaneStreamSplit(t *testing.T) {
	var out, errBuf bytes.Buffer
	p := &progress{format: "text", w: &out, tw: &errBuf, level: cli.LevelVerbose, prefix: "x"}
	p.event("batch", "files", 1)
	if errBuf.String() == "" || out.String() != "" {
		t.Fatalf("text line not on the narration writer: stdout=%q stderr=%q", out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	p = &progress{format: "json", w: &out, tw: &errBuf, level: cli.LevelVerbose, prefix: "x"}
	p.event("batch", "files", 1)
	if out.String() == "" || errBuf.String() != "" {
		t.Fatalf("json line not on the machine writer: stdout=%q stderr=%q", out.String(), errBuf.String())
	}
}

// TestSlogRelevelAfterFlags: the shared handler level moves with the flags
// (serve -v flips the server's logs live).
func TestSlogRelevelAfterFlags(t *testing.T) {
	verbCase(t, nil, func() {
		if slogLevel.Level() != slog.LevelInfo {
			t.Fatalf("default slog level = %v, want info", slogLevel.Level())
		}
		parseVerbosity(t, "-vv")
		if slogLevel.Level() != slog.LevelDebug {
			t.Fatalf("after -vv slog level = %v, want debug", slogLevel.Level())
		}
		parseVerbosity(t, "--log-level", "error")
		if slogLevel.Level() != slog.LevelError {
			t.Fatalf("after --log-level error slog level = %v, want error", slogLevel.Level())
		}
	})
}

// TestJunkEnvDegradeNoticePrintsOnce (review fix): ResolveVerbosity runs
// per Debugf/Tracef/NewUI/retry tick — `TESTORAMA_LOG_LEVEL=junk testo
// watch` with retries resolved it dozens of times and spammed the degrade
// notice on every one. The notice fires exactly once per reset chain.
func TestJunkEnvDegradeNoticePrintsOnce(t *testing.T) {
	verbCase(t, map[string]string{"TESTORAMA_LOG_LEVEL": "junk", "TESTORAMA_VERBOSE": ""}, func() {
		var buf bytes.Buffer
		SetDebugOutput(&buf)
		defer SetDebugOutput(os.Stderr)
		for i := 0; i < 50; i++ {
			if got := ResolveVerbosity(); got != cli.LevelInfo {
				t.Fatalf("resolve #%d = %v, want info (junk degrades)", i, got)
			}
		}
		if n := strings.Count(buf.String(), "unknown TESTORAMA_LOG_LEVEL"); n != 1 {
			t.Fatalf("degrade notice printed %d times across 50 resolves, want exactly once:\n%s", n, buf.String())
		}
	})
}

// rtFunc adapts one function to http.RoundTripper (test base transports).
type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// readSpy counts reads through a seekable *os.File request body — pins
// that DebugTransport's 4 KB trace peek never runs below trace.
type readSpy struct {
	*os.File
	reads int
}

func (s *readSpy) Read(p []byte) (int, error) {
	s.reads++
	return s.File.Read(p)
}

// midFileBody opens a two-part file and positions it after the header:
// the body a caller hands over mid-stream (resume paths, section
// uploads) — DebugTransport must hand the base transport EXACTLY the
// remaining bytes, never reposition it.
func midFileBody(t *testing.T) (body *readSpy, payload string) {
	t.Helper()
	payload = "PAYLOAD-0123456789"
	p := filepath.Join(t.TempDir(), "body.bin")
	if err := os.WriteFile(p, append([]byte("HEADER!!"), []byte(payload)...), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p) //nolint:gosec // G304: the test's own path, a child of t.TempDir() (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if _, err := f.Seek(int64(len("HEADER!!")), io.SeekStart); err != nil {
		t.Fatal(err)
	}
	return &readSpy{File: f}, payload
}

// TestDebugTransportTracePeekPreservesMidFileBody (review fix): the old
// peek rewound with Seek(0, SeekStart) — only correct for bodies that
// start at 0. At trace, a body positioned mid-file must reach the base
// transport unchanged (base sees the payload, not header+payload).
func TestDebugTransportTracePeekPreservesMidFileBody(t *testing.T) {
	verbCase(t, map[string]string{"TESTORAMA_LOG_LEVEL": "", "TESTORAMA_VERBOSE": ""}, func() {
		parseVerbosity(t, "-vvv")
		body, payload := midFileBody(t)
		var buf bytes.Buffer
		SetDebugOutput(&buf)
		defer SetDebugOutput(os.Stderr)

		var baseSaw []byte
		base := rtFunc(func(r *http.Request) (*http.Response, error) {
			baseSaw, _ = io.ReadAll(r.Body)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(nil))}, nil
		})
		req, err := http.NewRequest("POST", "http://test.local/api/v1/x", body)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := (DebugTransport{Base: base}).RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if string(baseSaw) != payload {
			t.Fatalf("base transport saw %q, want exactly the mid-file payload %q — the peek rewound the body", baseSaw, payload)
		}
		for _, want := range []string{"> POST /api/v1/x", payload} {
			if !strings.Contains(buf.String(), want) {
				t.Fatalf("trace lane missing %q in:\n%s", want, buf.String())
			}
		}
	})
}

// TestDebugTransportNoBodyPeekBelowTrace (review fix): Tracef no-ops
// below trace, but the old peek still read up to 4 KB and rewound on
// EVERY request. Below trace the body must be untouched (zero reads)
// and the debug lane silent.
func TestDebugTransportNoBodyPeekBelowTrace(t *testing.T) {
	verbCase(t, map[string]string{"TESTORAMA_LOG_LEVEL": "", "TESTORAMA_VERBOSE": ""}, func() {
		if got := ResolveVerbosity(); got != cli.LevelInfo {
			t.Fatalf("level = %v, want default info", got)
		}
		body, _ := midFileBody(t)
		var buf bytes.Buffer
		SetDebugOutput(&buf)
		defer SetDebugOutput(os.Stderr)

		base := rtFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(nil))}, nil // never touches the body
		})
		req, err := http.NewRequest("POST", "http://test.local/api/v1/x", body)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := (DebugTransport{Base: base}).RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if body.reads != 0 {
			t.Fatalf("request body read %d times below trace — the peek must be gated on trace", body.reads)
		}
		if buf.String() != "" {
			t.Fatalf("debug lane wrote below trace:\n%s", buf.String())
		}
	})
}
