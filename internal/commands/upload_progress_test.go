package commands

// upload_progress_test.go — the add-upload-progress contract pins:
//
//   - THE REDIRECT PIN: pipes (and CI, and --format json) keep today's
//     output byte-identical — the goldens below were captured from the
//     pre-change code and are asserted verbatim against the new tree
//     (the examples recipes' `watch --once --format json > *.jsonl`
//     redirect depends on it);
//   - the forced lane: --progress=on renders the bar through the real
//     Upload/Watch flow (frames, summary, report link) even into a
//     pipe — the wiring is exercised end-to-end, in-process;
//   - the flag grammar: an unknown --progress value is a usage error.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/testutil/cienv"
)

// pinResults writes three tiny result files (deterministic content).
func pinResults(t *testing.T, prefix string) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"ra-result.json", "rb-result.json", "rc-result.json"} {
		body := `{"name":"t` + strings.TrimSuffix(strings.TrimPrefix(name, prefix+"r"), "-result.json") + `","status":"passed","labels":{}}`
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// pinVerb resets the process-wide verbosity accumulator (a prior
// test's -v would leak into these pins — the byte-identity contract
// is defined at the DEFAULT info level) and restores it after.
func pinVerb(t *testing.T) {
	t.Helper()
	cienv.Scrub(t)
	ResetVerbosity()
	t.Cleanup(ResetVerbosity)
}

// TestUploadProgressRedirectPinUploadText: the dir lane's TEXT output
// under pipes is byte-identical with the pre-bar code (golden captured
// from the tree before the change landed).
func TestUploadProgressRedirectPinUploadText(t *testing.T) {
	pinVerb(t)
	f := newFakeExecutorServer(t)
	root := pinResults(t, "")
	out, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "acme",
			"--testrun-ref", "pin#1", "--results-dir", root,
			"--retries", "1",
		})
	})
	if out != "" {
		t.Fatalf("stdout must stay empty in text mode, got %q", out)
	}
	want := "testorama upload: project acme (from flag or env)\n" +
		"uploaded batch b-1\n" +
		"testrun tr-1 (ci#1) finished/unknown — passed=0 failed=0 broken=0 skipped=0 unknown=0 total=0 flaky=0\n"
	if errOut != want {
		t.Fatalf("redirect pin broke — stderr:\ngot:  %q\nwant: %q", errOut, want)
	}
}

// TestUploadProgressRedirectPinWatchJSON: the examples recipe lane
// (`testorama watch --once --format json > run.jsonl`) stays
// byte-identical modulo timestamps — the machine contract the recipes
// grep for testrunId.
func TestUploadProgressRedirectPinWatchJSON(t *testing.T) {
	pinVerb(t)
	f := newFakeExecutorServer(t)
	root := pinResults(t, "")
	ref := "pin-" + t.Name()
	out, errOut := captureOutput(t, func() error {
		return Watch([]string{
			"--api-url", f.srv.URL, "--project", "acme",
			"--testrun-ref", ref, "--results-dir", root,
			"--once", "--format", "json",
		})
	})
	if errOut != "" {
		t.Fatalf("json lane's stderr must stay empty, got %q", errOut)
	}
	want := `{"event":"project","project":"acme","source":"flag or env","ts":T}` + "\n" +
		`{"event":"testrun","externalRef":"` + ref + `","lifecycle":"live","testrunId":"tr-1","ts":T}` + "\n" +
		`{"batchId":"b-1","counters":{"passed":0,"failed":0,"broken":0,"skipped":0,"unknown":0,"total":0,"flaky":0},"event":"batch","files":3,"lifecycle":"live","ts":T,"verdict":"unknown","via":"batch"}` + "\n" +
		`{"counters":{"passed":0,"failed":0,"broken":0,"skipped":0,"unknown":0,"total":0,"flaky":0},"event":"finish","lifecycle":"live","testrunId":"tr-1","ts":T,"verdict":"unknown"}` + "\n"
	got := regexp.MustCompile(`"ts":\d+`).ReplaceAllString(out, `"ts":T`)
	if got != want {
		t.Fatalf("redirect pin broke — jsonl:\ngot:  %q\nwant: %q", got, want)
	}
}

// TestUploadProgressRedirectPinWatchText: the watch text lane under
// pipes keeps its event lines byte-identical (per-batch narration
// stays verbose-class — nothing new may appear at info).
func TestUploadProgressRedirectPinWatchText(t *testing.T) {
	pinVerb(t)
	f := newFakeExecutorServer(t)
	root := pinResults(t, "")
	ref := "pin-" + t.Name()
	out, errOut := captureOutput(t, func() error {
		return Watch([]string{
			"--api-url", f.srv.URL, "--project", "acme",
			"--testrun-ref", ref, "--results-dir", root,
			"--once",
		})
	})
	if out != "" {
		t.Fatalf("stdout must stay empty in text mode, got %q", out)
	}
	want := "testorama watch: project project=acme source=flag or env\n" +
		"testorama watch: testrun testrunId=tr-1 externalRef=" + ref + " lifecycle=live\n" +
		"testorama watch: finish testrunId=tr-1 lifecycle=live verdict=unknown counters=passed=0 failed=0 broken=0 skipped=0 unknown=0 total=0 flaky=0\n"
	if errOut != want {
		t.Fatalf("redirect pin broke — stderr:\ngot:  %q\nwant: %q", errOut, want)
	}
}

// TestUploadProgressBarForcedOn: --progress=on exercises the whole bar
// lane through the real Upload flow (into pipes — explicit demand):
// in-place frames land, the spinner-era "uploaded batch" line is
// replaced by the bar's summary + report link, and today's outcome
// contract line still prints after them.
func TestUploadProgressBarForcedOn(t *testing.T) {
	pinVerb(t)
	f := newFakeExecutorServer(t)
	root := pinResults(t, "")
	_, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "acme",
			"--testrun-ref", "bar#1", "--results-dir", root,
			"--retries", "1", "--progress", "on",
		})
	})
	for _, want := range []string{
		"\r\x1b[2K",            // at least one in-place frame painted
		"↷ uploaded 3 files (", // the finish summary
		"report → ",            // the report link
		"/testruns/tr-1/report/",
		"testrun tr-1 (ci#1) finished/unknown", // the outcome contract line
	} {
		if !strings.Contains(errOut, want) {
			t.Errorf("forced-on upload stderr missing %q:\n%s", want, errOut)
		}
	}
	if strings.Contains(errOut, "uploaded batch b-1") {
		t.Errorf("the spinner-era line must not print while the bar owns the row:\n%s", errOut)
	}
}

// TestWatchProgressBarForcedOn: the watch --once lane through the bar
// (streaming watch exercises the same feeds): frames, summary, report
// link, and the finish event line beneath them.
func TestWatchProgressBarForcedOn(t *testing.T) {
	pinVerb(t)
	f := newFakeExecutorServer(t)
	root := pinResults(t, "")
	_, errOut := captureOutput(t, func() error {
		return Watch([]string{
			"--api-url", f.srv.URL, "--project", "acme",
			"--testrun-ref", "bar-" + t.Name(), "--results-dir", root,
			"--once", "--progress", "on",
		})
	})
	for _, want := range []string{
		"\r\x1b[2K",
		"↷ uploaded 3 files (",
		"report → ",
		"/testruns/tr-1/report/",
		"testorama watch: finish testrunId=tr-1",
	} {
		if !strings.Contains(errOut, want) {
			t.Errorf("forced-on watch stderr missing %q:\n%s", want, errOut)
		}
	}
}

// TestUploadProgressFlagGrammar: unknown values are usage-class errors
// naming the grammar; both commands share it.
func TestUploadProgressFlagGrammar(t *testing.T) {
	cienv.Scrub(t)
	for _, cmd := range []struct {
		name string
		fn   func([]string) error
	}{
		{"upload", Upload},
		{"watch", Watch},
	} {
		var err error
		if cmd.name == "watch" {
			// watch's required-flag check fires first; satisfy it so the
			// grammar error is the one that surfaces.
			err = cmd.fn([]string{"--progress", "maybe", "--testrun-ref", "x", "--results-dir", t.TempDir()})
		} else {
			err = cmd.fn([]string{"--progress", "maybe"})
		}
		if err == nil || !strings.Contains(err.Error(), "unknown progress mode") {
			t.Errorf("%s --progress maybe: got %v, want the usage error", cmd.name, err)
		}
	}
}
