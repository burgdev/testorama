// ui_level_test.go — the verbosity + stream-split pins for the UI
// (change add-cli-verbosity): results on the results writer (stdout in
// production, always shown), narration (Header/Meta/Note) on the
// narration writer (stderr) gated by the level ladder, contract lines on
// the narration writer at EVERY level, and the legacy single-writer
// constructor keeping its bytes (tests everywhere rely on it).
package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestUINarrationStreamSplit(t *testing.T) {
	var out, logw bytes.Buffer
	ui := NewNarrated(&out, &logw, LevelInfo)
	ui.Header("test runs", "project acme")
	ui.Meta("%d rows", 3)
	ui.Line("result row 1")
	ui.Table([]string{"a"}, [][]string{{"1"}})
	if strings.Contains(logw.String(), "result row") || strings.Contains(logw.String(), "a ") {
		t.Fatalf("results leaked to the narration writer:\n%s", logw.String())
	}
	if !strings.Contains(logw.String(), "test runs — project acme") || !strings.Contains(logw.String(), "3 rows") {
		t.Fatalf("narration missing from the narration writer:\n%s", logw.String())
	}
	if !strings.Contains(out.String(), "result row 1") {
		t.Fatalf("results missing from the results writer:\n%s", out.String())
	}
}

func TestUILevelGating(t *testing.T) {
	// quiet: headers/meta hidden, results + contract lines stay.
	var out, logw bytes.Buffer
	ui := NewNarrated(&out, &logw, LevelWarn)
	ui.Header("title", "")
	ui.Meta("meta")
	ui.Note(LevelVerbose, "verbose note")
	ui.Line("data row")
	ui.Contract("exit code 0 after 1s")
	if logw.String() != "exit code 0 after 1s\n" {
		t.Fatalf("quiet narration lane wrong: %q", logw.String())
	}
	if !strings.Contains(out.String(), "data row") {
		t.Fatal("results gated at quiet — data must always print")
	}
	// verbose: Note(LevelVerbose) renders.
	logw.Reset()
	ui.SetLevel(LevelVerbose)
	ui.Note(LevelVerbose, "verbose note")
	if !strings.Contains(logw.String(), "verbose note") {
		t.Fatalf("verbose note missing at verbose: %q", logw.String())
	}
	// error floor: only contract lines.
	logw.Reset()
	ui.SetLevel(LevelError)
	ui.Note(LevelWarn, "a warning")
	ui.Contract("finish testrunId=TR")
	if logw.String() != "finish testrunId=TR\n" {
		t.Fatalf("error-floor lane wrong: %q", logw.String())
	}
}

func TestUILegacySingleWriter(t *testing.T) {
	// New(w) keeps the pre-verbosity contract: everything on w, level
	// info — every direct constructor (tests above all) is unchanged.
	var buf bytes.Buffer
	ui := New(&buf)
	ui.Header("title", "sub")
	ui.Meta("meta line")
	ui.Line("row")
	if !strings.Contains(buf.String(), "title — sub") ||
		!strings.Contains(buf.String(), "meta line") ||
		!strings.Contains(buf.String(), "row") {
		t.Fatalf("legacy single-writer UI changed bytes: %q", buf.String())
	}
	if ui.Level() != LevelInfo {
		t.Fatalf("legacy UI level = %v, want info", ui.Level())
	}
	// The zero-value level (hand-built structs) also reads as info.
	var a, b bytes.Buffer
	if got := NewNarrated(&a, &b, Level(0)).Level(); got != LevelInfo {
		t.Fatalf("zero level = %v, want info (unset default)", got)
	}
}

func TestUIAtGate(t *testing.T) {
	ui := NewNarrated(&bytes.Buffer{}, &bytes.Buffer{}, LevelDebug)
	if !ui.At(LevelDebug) || ui.At(LevelTrace) {
		t.Fatal("At() gate wrong for debug level")
	}
}
