// testo_test.go — unit tests for reorderPositionals (the shared
// positional-reordering shim): positionals may precede flags ("testrun l7
// --json" parses like "testrun --json l7"), the `--` separator must keep
// the wrapped command intact, and unknown dash-tokens are positionals
// (they belong to the wrapped command, not to us). The table pins the
// quirks too: "--title --" swallows the separator as the flag's value
// (mirroring the flag package's own behavior) and a value-less flag at
// the end rides through for flag.Parse to reject with a usage error.
package main

import (
	"flag"
	"testing"
	"time"
)

// testFlagSet mirrors the testo run surface (bool flags, string flags,
// duration flags — the three shapes reorderPositionals must tell apart).
func testFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("testo run", flag.ContinueOnError)
	fs.String("title", "", "testrun title")
	fs.String("api-url", "", "server base URL")
	fs.Bool("json", false, "machine output")
	fs.Duration("debounce", 500*time.Millisecond, "quiet window")
	return fs
}

func TestReorderPositionals(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "positional first moves after flags",
			in:   []string{"l7f3", "--json", "--title", "nightly"},
			want: []string{"--json", "--title", "nightly", "l7f3"},
		},
		{
			name: "unknown dash tokens are positionals (wrapped command args)",
			in:   []string{"--json", "--", "uv", "run", "-m", "pytest", "-x"},
			want: []string{"--json", "uv", "run", "-m", "pytest", "-x"},
		},
		{
			name: "the -- terminates flag scanning; args after it ride verbatim",
			in:   []string{"-vv", "--json", "--", "pytest"},
			want: []string{"--json", "-vv", "pytest"},
		},
		{
			name: "everything after the first -- is positional, verbatim",
			in:   []string{"--title", "t", "--", "bash", "-c", "echo --json"},
			want: []string{"--title", "t", "bash", "-c", "echo --json"},
		},
		{
			name: "known flag = value form does not swallow the next token",
			in:   []string{"--title=nightly", "--", "pytest"},
			want: []string{"--title=nightly", "pytest"},
		},
		{
			name: "known non-bool flag takes the next token as its value",
			in:   []string{"--debounce", "1s", "run", "--json"},
			want: []string{"--debounce", "1s", "--json", "run"},
		},
		{
			name: "bare dash is a positional (stdin convention)",
			in:   []string{"--json", "-", "--", "cat"},
			want: []string{"--json", "-", "cat"},
		},
		{
			// The documented quirk: the flag package itself also consumes
			// "--" as --title's value here, so the reorder matches native
			// Parse semantics — the command survives, the title becomes
			// "--". Pinned so a future change is a conscious one.
			name: "title with -- value swallows the separator (flag-pkg semantics)",
			in:   []string{"--title", "--", "echo", "hi"},
			want: []string{"--title", "--", "echo", "hi"},
		},
		{
			// No value left to swallow: the flag rides through untouched
			// and flag.Parse rejects it with "flag needs an argument".
			name: "value-less non-bool flag at the end rides through",
			in:   []string{"--json", "--title"},
			want: []string{"--json", "--title"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := reorderPositionals(testFlagSet(), tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("reorderPositionals(%q) = %q, want %q", tc.in, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("reorderPositionals(%q) = %q, want %q", tc.in, got, tc.want)
				}
			}
		})
	}
}

// The two quirks above behave as documented END TO END: "--title --"
// yields title="--" with the command intact, and a trailing value-less
// flag is a usage error (exit 2), never a swallowed positional.
func TestReorderPositionalsParseSemantics(t *testing.T) {
	fs := testFlagSet()
	args := reorderPositionals(fs, []string{"--title", "--", "echo", "hi"})
	if err := fs.Parse(args); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if fs.Lookup("title").Value.String() != "--" {
		t.Fatalf("title = %q, want the swallowed separator (flag-pkg semantics)", fs.Lookup("title").Value.String())
	}
	if got := fs.Args(); len(got) != 2 || got[0] != "echo" || got[1] != "hi" {
		t.Fatalf("command after parse = %q, want [echo hi]", got)
	}

	fs2 := testFlagSet()
	args2 := reorderPositionals(fs2, []string{"--json", "--title"})
	if err := fs2.Parse(args2); err == nil {
		t.Fatal("trailing value-less flag must fail flag.Parse (usage error)")
	}
}
