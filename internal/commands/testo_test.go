// testo_test.go — unit tests for ReorderPositionals (the shared
// positional-reordering shim, pflag-based since add-cli-restructure):
// positionals may precede flags ("test runs l7f --json" parses like "test
// runs --json l7f"), the `--` separator is PRESERVED in the reordered
// output so the wrapped command's argv rides through byte-identical
// (flags after -- are never parsed by us — the pinned core contract of
// `run -- <command...>`), unknown dash-tokens AFTER the terminator are
// positionals (they belong to the wrapped command, not to us), and the
// curated SHORTHAND forms (-j, -t value, -tvalue, -t=value) all count as
// known flags. The table pins the quirks too: "--title --" swallows the
// separator as the flag's value (mirroring pflag's own parse semantics)
// and a value-less flag at the end rides through for pflag.Parse to
// reject with a usage error.
package commands

import (
	"testing"
	"time"

	"github.com/spf13/pflag"
)

// testFlagSet mirrors the testo run surface (bool flags, string flags,
// duration flags — the three shapes ReorderPositionals must tell apart),
// with the curated short forms (-a, -t, -j) so the shorthand paths are
// exercised like production.
func testFlagSet() *pflag.FlagSet {
	fs := pflag.NewFlagSet("testo run", pflag.ContinueOnError)
	fs.StringP("title", "t", "", "test run title")
	fs.StringP("api-url", "a", "", "server base URL")
	fs.BoolP("json", "j", false, "machine output")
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
			name: "the terminator is PRESERVED; child dash-tokens ride verbatim after it",
			in:   []string{"--json", "--", "uv", "run", "-m", "pytest", "-x"},
			want: []string{"--json", "--", "uv", "run", "-m", "pytest", "-x"},
		},
		{
			name: "flags before the terminator move up; the terminator itself is kept",
			in:   []string{"-vv", "--json", "--", "pytest"},
			want: []string{"--json", "-vv", "--", "pytest"},
		},
		{
			name: "everything after the first -- is positional, verbatim",
			in:   []string{"--title", "t", "--", "bash", "-c", "echo --json"},
			want: []string{"--title", "t", "--", "bash", "-c", "echo --json"},
		},
		{
			name: "terminator first: the whole tail is the child's argv",
			in:   []string{"--", "true", "--verbose"},
			want: []string{"--", "true", "--verbose"},
		},
		{
			name: "a second -- is part of the child argv, not ours",
			in:   []string{"--json", "--", "echo", "--"},
			want: []string{"--json", "--", "echo", "--"},
		},
		{
			name: "known flag = value form does not swallow the next token",
			in:   []string{"--title=nightly", "--", "pytest"},
			want: []string{"--title=nightly", "--", "pytest"},
		},
		{
			name: "known non-bool flag takes the next token as its value",
			in:   []string{"--debounce", "1s", "run", "--json"},
			want: []string{"--debounce", "1s", "--json", "run"},
		},
		{
			name: "bare dash is a positional (stdin convention)",
			in:   []string{"--json", "-", "--", "cat"},
			want: []string{"--json", "-", "--", "cat"},
		},
		{
			// The documented quirk: pflag itself also consumes "--" as
			// --title's value here, so the reorder matches native Parse
			// semantics — the command survives, the title becomes "--".
			// Pinned so a future change is a conscious one.
			name: "title with -- value swallows the separator (pflag semantics)",
			in:   []string{"--title", "--", "echo", "hi"},
			want: []string{"--title", "--", "echo", "hi"},
		},
		{
			// No value left to swallow: the flag rides through untouched
			// and pflag.Parse rejects it with "flag needs an argument".
			name: "value-less non-bool flag at the end rides through",
			in:   []string{"--json", "--title"},
			want: []string{"--json", "--title"},
		},
		{
			name: "shorthand bool rides as a flag",
			in:   []string{"l7f3", "-j"},
			want: []string{"-j", "l7f3"},
		},
		{
			name: "shorthand with separate value consumes it",
			in:   []string{"l7f3", "-t", "nightly", "-j"},
			want: []string{"-t", "nightly", "-j", "l7f3"},
		},
		{
			name: "shorthand with inline value does not swallow the next token",
			in:   []string{"-tnightly", "--", "pytest"},
			want: []string{"-tnightly", "--", "pytest"},
		},
		{
			name: "shorthand = value form does not swallow the next token",
			in:   []string{"-t=nightly", "--", "pytest"},
			want: []string{"-t=nightly", "--", "pytest"},
		},
		{
			name: "unknown shorthand cluster after the terminator is a positional",
			in:   []string{"-j", "--", "pytest", "-vvv"},
			want: []string{"-j", "--", "pytest", "-vvv"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReorderPositionals(testFlagSet(), tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("ReorderPositionals(%q) = %q, want %q", tc.in, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("ReorderPositionals(%q) = %q, want %q", tc.in, got, tc.want)
				}
			}
		})
	}
}

// The parse semantics END TO END. THE CORE CONTRACT (review finding):
// everything after the preserved `--` is the child's argv, byte-identical
// — even tokens that SPELL our own flags are never parsed by us, so
// `run -- true --verbose` works and `run -- pytest --title foo` cannot
// steal our --title for the wrapper. Plus the two documented quirks:
// "--title --" yields title="--" with the command intact, and a trailing
// value-less flag is a usage error (exit 2), never a swallowed positional.
func TestReorderPositionalsParseSemantics(t *testing.T) {
	// THE pinned case: child argv after -- is verbatim, unknown flags
	// (-x, -m) and all.
	fs := testFlagSet()
	args := ReorderPositionals(fs, []string{"--json", "--", "uv", "run", "-m", "pytest", "-x"})
	if err := fs.Parse(args); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if fs.Lookup("json").Value.String() != "true" {
		t.Fatal("--json before the terminator must still parse")
	}
	if got := fs.Args(); len(got) != 5 || got[0] != "uv" || got[4] != "-x" {
		t.Fatalf("child argv after parse = %q, want [uv run -m pytest -x] (verbatim)", got)
	}

	// The adversarial twin: the child uses OUR flag spellings — they must
	// reach the child untouched, and OUR values must stay unset.
	fsAdversarial := testFlagSet()
	argsAdv := ReorderPositionals(fsAdversarial, []string{"--", "true", "--title", "foo", "--json"})
	if err := fsAdversarial.Parse(argsAdv); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if fsAdversarial.Lookup("title").Value.String() != "" {
		t.Fatalf("--title after the terminator was STOLEN by the wrapper: %q",
			fsAdversarial.Lookup("title").Value.String())
	}
	if fsAdversarial.Lookup("json").Value.String() != "false" {
		t.Fatal("--json after the terminator was parsed by the wrapper")
	}
	if got := fsAdversarial.Args(); len(got) != 4 || got[0] != "true" || got[1] != "--title" || got[2] != "foo" || got[3] != "--json" {
		t.Fatalf("child argv = %q, want [true --title foo --json] byte-identical", got)
	}

	fs2 := testFlagSet()
	args2 := ReorderPositionals(fs2, []string{"--title", "--", "echo", "hi"})
	if err := fs2.Parse(args2); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if fs2.Lookup("title").Value.String() != "--" {
		t.Fatalf("title = %q, want the swallowed separator (pflag semantics)", fs2.Lookup("title").Value.String())
	}
	if got := fs2.Args(); len(got) != 2 || got[0] != "echo" || got[1] != "hi" {
		t.Fatalf("command after parse = %q, want [echo hi]", got)
	}

	fs3 := testFlagSet()
	args3 := ReorderPositionals(fs3, []string{"--json", "--title"})
	if err := fs3.Parse(args3); err == nil {
		t.Fatal("trailing value-less flag must fail pflag.Parse (usage error)")
	}
}

// TestShortLongParseEquivalence pins the curated short-form table end to
// end: -t and --title, -j and --json parse identically on one flagset.
func TestShortLongParseEquivalence(t *testing.T) {
	short := testFlagSet()
	if err := short.Parse([]string{"-t", "nightly", "-j", "-a", "http://x"}); err != nil {
		t.Fatalf("short parse: %v", err)
	}
	long := testFlagSet()
	if err := long.Parse([]string{"--title", "nightly", "--json", "--api-url", "http://x"}); err != nil {
		t.Fatalf("long parse: %v", err)
	}
	for _, name := range []string{"title", "json", "api-url"} {
		if short.Lookup(name).Value.String() != long.Lookup(name).Value.String() {
			t.Fatalf("%s: short %q != long %q", name,
				short.Lookup(name).Value.String(), long.Lookup(name).Value.String())
		}
	}
}
