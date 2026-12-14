// logging_test.go — task 3.1: the log format knob (json in a pipe, pretty
// forced), NO_COLOR stripping, and the level knob. SetupLogging accepts
// any io.Writer; these tests pass plain buffers (single-goroutine: the
// handler writes synchronously, reads happen after), so a pipe's
// write-blocking semantics never get in the way.
package commands

import (
	"bytes"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/cli"
)

// withEnv sets env vars for one callback and restores them after.
func withEnv(t *testing.T, kv map[string]string, fn func()) {
	t.Helper()
	saved := map[string]string{}
	for k, v := range kv {
		saved[k] = os.Getenv(k)
		if err := os.Setenv(k, v); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for k, v := range saved {
			_ = os.Setenv(k, v)
		}
	})
	fn()
}

// auto on a non-TTY writer = JSON (collectors get structured lines by
// default).
func TestSetupLoggingAutoJSONInPipe(t *testing.T) {
	withEnv(t, map[string]string{"TESTORAMA_LOG_FORMAT": "", "TESTORAMA_LOG_LEVEL": ""}, func() {
		var buf bytes.Buffer
		if format := SetupLogging(&buf); format != "json" {
			t.Fatalf("auto on a pipe: format = %q, want json", format)
		}
		slog.Info("hello", "component", "test")
		out := buf.String()
		if !strings.Contains(out, `"msg":"hello"`) || !strings.Contains(out, `"component":"test"`) {
			t.Fatalf("expected a JSON log line, got: %s", out)
		}
	})
}

// Explicit pretty is honored even on a pipe (plain text, same fields),
// and NO_COLOR keeps it escape-free.
func TestSetupLoggingPrettyForced(t *testing.T) {
	withEnv(t, map[string]string{"TESTORAMA_LOG_FORMAT": "pretty", "NO_COLOR": "1"}, func() {
		var buf bytes.Buffer
		if format := SetupLogging(&buf); format != "pretty" {
			t.Fatalf("forced pretty: format = %q, want pretty", format)
		}
		slog.Warn("careful", "testrun_id", "l1")
		out := buf.String()
		if !strings.Contains(out, "level=WARN") || !strings.Contains(out, "msg=careful") ||
			!strings.Contains(out, "testrun_id=l1") {
			t.Fatalf("expected text-handler line, got: %s", out)
		}
		if strings.Contains(out, "\x1b[") {
			t.Fatalf("NO_COLOR pretty output contains ANSI: %q", out)
		}
	})
}

// Level knob: debug hidden at info, visible at debug (JSON path).
func TestSetupLoggingLevelKnob(t *testing.T) {
	withEnv(t, map[string]string{"TESTORAMA_LOG_FORMAT": "json", "TESTORAMA_LOG_LEVEL": "info"}, func() {
		var buf bytes.Buffer
		SetupLogging(&buf)
		slog.Debug("hidden")
		if strings.Contains(buf.String(), "hidden") {
			t.Fatalf("debug leaked at info level: %s", buf.String())
		}
	})
	withEnv(t, map[string]string{"TESTORAMA_LOG_FORMAT": "json", "TESTORAMA_LOG_LEVEL": "debug"}, func() {
		var buf bytes.Buffer
		SetupLogging(&buf)
		slog.Debug("visible")
		if !strings.Contains(buf.String(), "visible") {
			t.Fatal("debug missing at debug level")
		}
	})
}

// parseLogLevel defaults to info on junk (fail-safe, not fail-loud: logs
// must keep flowing).
func TestParseLogLevel(t *testing.T) {
	for in, want := range map[string]slog.Level{
		"":       slog.LevelInfo,
		"debug":  slog.LevelDebug,
		"ERROR":  slog.LevelError,
		"warn":   slog.LevelWarn,
		"junk!!": slog.LevelInfo,
	} {
		if got := parseLogLevel(in); got != want {
			t.Fatalf("parseLogLevel(%q) = %v, want %v", in, got, want)
		}
	}
}

// The plain/styled gate the whole CLI shares: a non-TTY writer is never
// styled, and the plain table has no ANSI and no borders.
func TestCLIDegradesPlain(t *testing.T) {
	var buf bytes.Buffer
	ui := cli.New(&buf)
	if ui.Styled() {
		t.Fatal("non-TTY writer must not be styled")
	}
	ui.Header("title", "sub")
	ui.Table([]string{"a", "b"}, [][]string{{"1", "2"}, {"3", "4"}})
	out := buf.String()
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("plain UI emitted ANSI: %q", out)
	}
	for _, want := range []string{"title — sub", "a  b", "1  2", "3  4"} {
		if !strings.Contains(out, want) {
			t.Fatalf("plain table missing %q:\n%s", want, out)
		}
	}
}

// Counters line in plain mode stays the greppable key=value form.
func TestCLICountsLinePlain(t *testing.T) {
	ui := cli.New(&bytes.Buffer{})
	got := ui.CountsLine(cli.Counts{Passed: 2, Failed: 1, Total: 3})
	want := "passed=2 failed=1 broken=0 skipped=0 unknown=0 total=3 flaky=0"
	if got != want {
		t.Fatalf("CountsLine plain = %q, want %q", got, want)
	}
}

// Status words pass through untouched when not styled (byte-stable).
func TestCLIStatusPlain(t *testing.T) {
	ui := cli.New(&bytes.Buffer{})
	for _, s := range []string{"passed", "failed", "broken", "skipped", "unknown", "live", "finished"} {
		if got := ui.Status(s); got != s {
			t.Fatalf("Status(%q) = %q, want identity when plain", s, got)
		}
	}
}

// Pretty level tokens stay LITERAL (ERROR/WARN/INFO/DEBUG) on the plain
// path — `grep ERROR` must keep finding error lines; only the styled path
// adds color, never a different word (the old code rendered "failed"/
// "broken" instead of the level names).
func TestColorLevelKeepsLiteralWords(t *testing.T) {
	ui := cli.New(&bytes.Buffer{})
	for _, lv := range []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError} {
		if got := colorLevel(ui, lv); got != lv.String() {
			t.Fatalf("colorLevel(%v) = %q, want the literal token %q", lv, got, lv.String())
		}
	}
}
