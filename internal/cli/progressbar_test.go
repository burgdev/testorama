package cli

// progressbar_test.go — the bar's own contract (openspec
// add-upload-progress): the gate's truth table, the frame sequence the
// upload lanes drive, the ^J-safe single-line invariant, and the
// narrow-terminal degradation. Deterministic by construction: the
// ticker is stopped before the first assertion and the clock is
// injected, so only the tested calls ever paint.

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestParseProgressMode(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
		ok   bool
	}{
		{"auto", ProgressAuto, true},
		{"on", ProgressOn, true},
		{"off", ProgressOff, true},
		{" ON ", ProgressOn, true},    // case + whitespace tolerant
		{"auto ", ProgressAuto, true}, // trailing space tolerated
		{"yes", "", false},
		{"", "", false},
	} {
		got, err := ParseProgressMode(tc.in)
		if tc.ok != (err == nil) || got != tc.want {
			t.Errorf("ParseProgressMode(%q) = %q, %v; want %q, ok=%v", tc.in, got, err, tc.want, tc.ok)
		}
	}
}

func TestRunningUnderCI(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  map[string]string
		want bool
	}{
		{"local shell", nil, false},
		{"generic CI", map[string]string{"CI": "true"}, true},
		{"CI explicitly false stays local", map[string]string{"CI": "false"}, false},
		{"github", map[string]string{"GITHUB_ACTIONS": "true"}, true},
		{"gitlab", map[string]string{"GITLAB_CI": "true"}, true},
		{"jenkins", map[string]string{"JENKINS_URL": "http://ci"}, true},
		{"teamcity", map[string]string{"TEAMCITY_VERSION": "2024.1"}, true},
		{"buildkite", map[string]string{"BUILDKITE": "1"}, true},
		{"azure", map[string]string{"TF_BUILD": "true"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			getenv := func(string) string { return "" }
			if len(tc.env) > 0 {
				getenv = func(k string) string { return tc.env[k] }
			}
			if got := runningUnderCI(getenv); got != tc.want {
				t.Fatalf("runningUnderCI = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestProgressGate pins the spec's gate law: auto needs the TTY pair
// and no CI; json and quiet never render; verbose+ keeps today's
// per-batch lines; on forces past the terminal checks but never past
// the machine lanes.
func TestProgressGate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mode   string
		level  Level
		format string
		auto   bool
		want   bool
	}{
		{"auto open", ProgressAuto, LevelInfo, "text", true, true},
		{"auto closed (pipe)", ProgressAuto, LevelInfo, "text", false, false},
		{"auto quiet hides", ProgressAuto, LevelWarn, "text", true, false},
		{"auto verbose keeps lines", ProgressAuto, LevelVerbose, "text", true, false},
		{"auto json is machine", ProgressAuto, LevelInfo, "json", true, false},
		{"on forces past pipe", ProgressOn, LevelInfo, "text", false, true},
		{"on still respects quiet", ProgressOn, LevelWarn, "text", false, false},
		{"on still respects json", ProgressOn, LevelInfo, "json", false, false},
		{"off never", ProgressOff, LevelInfo, "text", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ProgressGate(tc.mode, tc.level, tc.format, tc.auto); got != tc.want {
				t.Fatalf("ProgressGate(%s,%s,%s,%v) = %v, want %v",
					tc.mode, tc.level, tc.format, tc.auto, got, tc.want)
			}
		})
	}
}

func TestWriterIsTerminal(t *testing.T) {
	if WriterIsTerminal(&bytes.Buffer{}) {
		t.Fatal("a buffer is never a terminal")
	}
	if WriterIsTerminal(nil) {
		t.Fatal("nil is never a terminal")
	}
	// A pipe's write end is not a character device (the captureOutput
	// shape the pin tests rely on).
	r, w, err := os.Pipe()
	if err != nil {
		t.Skip("no pipe available:", err)
	}
	defer r.Close()
	defer w.Close()
	if WriterIsTerminal(w) {
		t.Fatal("a pipe must not read as a terminal")
	}
}

// newTestBar builds a deterministic bar: ticker stopped (only the
// tested calls paint), zero throttle, injected clock at start+dur,
// fixed width.
func newTestBar(buf *bytes.Buffer, dur time.Duration, width int) *ProgressBar {
	b := NewProgressBar(buf)
	b.stopTicker()
	b.every = 0
	b.width = width
	start := b.start
	b.now = func() time.Time { return start.Add(dur) }
	return b
}

// TestProgressBarFrameSequence drives the full single-shot lane shape:
// discovery spinner → prepared totals → in-flight upload frames →
// landed completion → the finish summary + report link. Every frame is
// ONE \r-led line with no newline (^J-safe: a stray newline can only
// move the frame down, never scroll a frame per redraw).
func TestProgressBarFrameSequence(t *testing.T) {
	var buf bytes.Buffer
	b := newTestBar(&buf, 34*time.Second, 120)

	b.Phase("discovering files")
	b.Found(1234)
	b.Totals(1234, 100<<20)
	b.InflightStart()
	b.InflightAdd(50 << 20)
	b.Landed(1234, 100<<20)
	b.Finish("http://srv/testruns/tr-1/report/")

	want := "\r\x1b[2K⠋ discovering files · 34s" +
		"\r\x1b[2K⠙ discovering files — 1,234 found · 34s" +
		"\r\x1b[2K⠹ uploading 1,234 files (100.0 MiB) · 34s" +
		"\r\x1b[2K↷ uploading 50.0/100.0 MiB · 0/1,234 files · 34s · 1.5 MiB/s" +
		"\r\x1b[2K↷ uploading 100.0/100.0 MiB · 1,234/1,234 files · 34s · 2.9 MiB/s" +
		"\r\x1b[2K↷ uploaded 1,234 files (100.0 MiB) in 34s" + "\n" +
		"report → http://srv/testruns/tr-1/report/" + "\n"
	if got := buf.String(); got != want {
		t.Fatalf("frame sequence mismatch:\ngot:  %q\nwant: %q", got, want)
	}
	for _, frame := range []string{"\r\x1b[2K⠋", "\r\x1b[2K↷"} {
		if !bytes.Contains([]byte(buf.String()), []byte(frame)) {
			t.Fatalf("missing frame %q", frame)
		}
	}
}

// TestProgressBarUnknownTotalsSpinner: no Totals ever land (streaming
// watch) — the frame stays a spinner-lane cumulative line with no
// invented denominators.
func TestProgressBarUnknownTotalsSpinner(t *testing.T) {
	var buf bytes.Buffer
	b := newTestBar(&buf, 34*time.Second, 120)
	b.Landed(3, 3072)
	b.Finish("")
	want := "\r\x1b[2K↷ uploading 3.0 KiB · 3 files · 34s · 90 B/s" +
		"\r\x1b[2K↷ uploaded 3 files (3.0 KiB) in 34s\n"
	if got := buf.String(); got != want {
		t.Fatalf("unknown-totals frames:\ngot:  %q\nwant: %q", got, want)
	}
}

// TestProgressBarHiddenUntilSomethingToShow: a bar with no phase, no
// totals and no landed batch stays silent (the streaming watch idle
// stretch), then one Note prints WITHOUT a lift (nothing on screen).
func TestProgressBarHiddenUntilSomethingToShow(t *testing.T) {
	var buf bytes.Buffer
	b := newTestBar(&buf, time.Second, 120)
	b.render() // the ticker's call shape: nothing to show yet
	if buf.Len() != 0 {
		t.Fatalf("bar painted before it had anything to show: %q", buf.String())
	}
	b.Note("plain line")
	if got, want := buf.String(), "plain line\n"; got != want {
		t.Fatalf("Note without an active frame = %q, want %q", got, want)
	}
}

// TestProgressBarNoteLifts: while a frame is active, a Note lifts it
// and lands the line — nothing glues onto the frame.
func TestProgressBarNoteLifts(t *testing.T) {
	var buf bytes.Buffer
	b := newTestBar(&buf, 5*time.Second, 120)
	b.Phase("discovering files")
	buf.Reset()
	b.Note("event %s", "line")
	if got, want := buf.String(), "\r\x1b[2Kevent line\n"; got != want {
		t.Fatalf("Note lift = %q, want %q", got, want)
	}
	// After the lift the lane repaints normally on the next feed.
	buf.Reset()
	b.Found(7)
	if !bytes.Contains(buf.Bytes(), []byte("7 found")) {
		t.Fatalf("no repaint after lift: %q", buf.String())
	}
}

// TestProgressBarEndIsTheBroom: End clears the frame and silences the
// lane (no finish summary, no further paints).
func TestProgressBarEndIsTheBroom(t *testing.T) {
	var buf bytes.Buffer
	b := newTestBar(&buf, 5*time.Second, 120)
	b.Phase("discovering files")
	b.End()
	buf.Reset()
	b.Found(9)
	b.Finish("http://x/")
	if buf.Len() != 0 {
		t.Fatalf("lane painted after End: %q", buf.String())
	}
}

// TestProgressBarNarrowDegrades: a 40-column terminal drops segments
// right-to-left (rate, elapsed, files) before the byte counters — the
// frame never wraps.
func TestProgressBarNarrowDegrades(t *testing.T) {
	var buf bytes.Buffer
	b := newTestBar(&buf, 34*time.Second, 40)
	b.Totals(1234, 100<<20)
	b.InflightAdd(50 << 20)
	got := buf.String()
	want := "\r\x1b[2K↷ uploading 50.0/100.0 MiB"
	if !bytes.HasSuffix([]byte(got), []byte(want)) {
		t.Fatalf("narrow frame = %q, want suffix %q", got, want)
	}
}

// TestProgressBarFinishNothingLanded: a zero-landing finish prints no
// summary (the zero-batch resume path's own notice carried the story).
func TestProgressBarFinishNothingLanded(t *testing.T) {
	var buf bytes.Buffer
	b := newTestBar(&buf, 5*time.Second, 120)
	b.Totals(10, 10<<20)
	b.Finish("http://x/")
	got := buf.String()
	if !bytes.HasSuffix([]byte(got), []byte("\r\x1b[2K")) {
		t.Fatalf("finish must end with the lift, got %q", got)
	}
	if bytes.Contains([]byte(got), []byte("uploaded")) || bytes.Contains([]byte(got), []byte("report")) {
		t.Fatalf("nothing-landed finish printed a summary: %q", got)
	}
}

// TestProgressBarThrottleCoalesces: within the throttle window only
// the first frame paints; the state still lands (the next window's
// frame carries it).
func TestProgressBarThrottleCoalesces(t *testing.T) {
	var buf bytes.Buffer
	b := NewProgressBar(&buf)
	b.stopTicker()
	b.width = 120
	start := b.start
	now := start
	b.now = func() time.Time { return now }
	b.every = 80 * time.Millisecond

	b.Phase("discovering files") // paints (lastAt = now)
	buf.Reset()
	b.Found(5) // within the window: suppressed
	if buf.Len() != 0 {
		t.Fatalf("throttled frame painted: %q", buf.String())
	}
	now = now.Add(100 * time.Millisecond)
	b.Found(6) // window elapsed: paints with the newest state
	if !bytes.Contains(buf.Bytes(), []byte("6 found")) {
		t.Fatalf("post-window frame missing newest state: %q", buf.String())
	}
}

func TestCommaCount(t *testing.T) {
	for in, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 19600: "19,600", 1234567: "1,234,567"} {
		if got := commaCount(in); got != want {
			t.Errorf("commaCount(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatBytes(t *testing.T) {
	for in, want := range map[int64]string{
		512:       "512 B",
		3072:      "3.0 KiB",
		50 << 20:  "50.0 MiB",
		100 << 20: "100.0 MiB",
		5 << 30:   "5.0 GiB",
	} {
		if got := formatBytes(in); got != want {
			t.Errorf("formatBytes(%d) = %q, want %q", in, got, want)
		}
	}
}
