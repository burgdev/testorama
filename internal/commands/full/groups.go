// Group dispatch + two-level help (change add-cli-restructure): the CLI's
// commands group as test/defect/triage/set/admin; the root help is an
// overview (one line per command), and each group renders full detail —
// subcommands, every flag in pflag's aligned `-s, --long` form, real
// examples — through groupHelp(). Shared flags (the connection block) are
// deduplicated across subcommand entries so a group page reads as one
// surface, not five copies of --api-url.
//
// Help data is declared next to the flag constructors the parsers use, so
// the rendered help cannot drift from the actual flag surface.
package full

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/commands"
)

// subEntry is one subcommand line in a group's help page.
type subEntry struct {
	usage    string                  // full usage phrase after the binary
	short    string                  // one-liner for the subcommands list
	flagsFn  func(fs *pflag.FlagSet) // registers the subcommand's flags (nil = none)
	examples []string                // real invocations
}

// groupSpec is one command group's help page.
type groupSpec struct {
	name  string     // group word ("test")
	title string     // what the group is for
	usage []string   // usage lines (without the leading binary)
	subs  []subEntry // subcommand entries, in help order
}

// GroupHelpCmd prints a group's help page to stdout (exit 0 path): the
// page's write error is its return, so a page lost to a closed stdout
// fails the command instead of answering a silent success.
func GroupHelpCmd(g *groupSpec) error {
	return WriteGroupHelp(os.Stdout, g)
}

// --- group dispatchers --------------------------------------------------------

// TestGroup dispatches `testo test …`. Hidden extras: the singular
// spellings (`test run <id>`, `test case <name>`, `test result <id>`) and
// the explicit `list`/`detail` keywords.
func TestGroup(args []string) error {
	if len(args) == 0 || commands.WantsHelp(args) {
		return GroupHelpCmd(testGroupSpec)
	}
	rest := args[1:]
	switch args[0] {
	case "runs", "run":
		return runsGroupCmd(rest)
	case "cases", "case":
		return casesGroupCmd(rest)
	case "results", "result":
		return testoTestResultCmd(rest)
	case "properties":
		return testoPropertiesCmd(rest)
	default:
		return commands.GroupUnknownSubcommand("test", args[0])
	}
}

// runsGroupCmd routes [list]|<id>: `list` or a flag-only invocation is the
// list; any positional (the id) selects the detail runner. The probe uses
// BOTH runners' flagsets so detail-only flags (-r, --open) never read as
// positionals.
func runsGroupCmd(args []string) error {
	if len(args) == 0 {
		return testoTestRunsCmd(nil)
	}
	if commands.WantsHelp(args) {
		return GroupHelpCmd(testGroupSpec)
	}
	if !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "list":
			return testoTestRunsCmd(args[1:])
		case "detail":
			return testoTestRunCmd(args[1:])
		case "pin":
			return testoRunPinCmd(args[1:])
		case "unpin":
			return testoRunUnpinCmd(args[1:])
		default:
			return testoTestRunCmd(args)
		}
	}
	listFS := pflag.NewFlagSet("probe", pflag.ContinueOnError)
	runsListFlags(listFS)
	detailFS := pflag.NewFlagSet("probe", pflag.ContinueOnError)
	runsDetailFlags(detailFS)
	if groupHasPositional([]*pflag.FlagSet{listFS, detailFS}, args) {
		return testoTestRunCmd(args)
	}
	return testoTestRunsCmd(args)
}

// casesGroupCmd mirrors runsGroupCmd for cases.
func casesGroupCmd(args []string) error {
	if len(args) == 0 {
		return testoCasesCmd(nil)
	}
	if commands.WantsHelp(args) {
		return GroupHelpCmd(testGroupSpec)
	}
	if !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "list":
			return testoCasesCmd(args[1:])
		case "detail":
			return testoCaseCmd(args[1:])
		default:
			return testoCaseCmd(args)
		}
	}
	listFS := pflag.NewFlagSet("probe", pflag.ContinueOnError)
	casesListFlags(listFS)
	detailFS := pflag.NewFlagSet("probe", pflag.ContinueOnError)
	casesDetailFlags(detailFS)
	if groupHasPositional([]*pflag.FlagSet{listFS, detailFS}, args) {
		return testoCaseCmd(args)
	}
	return testoCasesCmd(args)
}

// DefectGroup dispatches `testo defect …`: bare, `list` or flag-only →
// the list; any positional (a defect id) → the detail runner.
func DefectGroup(args []string) error {
	if len(args) == 0 {
		return testoDefectsCmd(nil)
	}
	if commands.WantsHelp(args) {
		return GroupHelpCmd(defectGroupSpec)
	}
	if !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "list":
			return testoDefectsCmd(args[1:])
		case "detail":
			return testoDefectCmd(args[1:])
		default:
			return testoDefectCmd(args)
		}
	}
	listFS := pflag.NewFlagSet("probe", pflag.ContinueOnError)
	defectListFlags(listFS)
	if groupHasPositional([]*pflag.FlagSet{listFS}, args) {
		return testoDefectCmd(args)
	}
	return testoDefectsCmd(args)
}

// --- the five group specs ---------------------------------------------------

// testGroupSpec is the `test` group help page.
var testGroupSpec = &groupSpec{
	name:  "test",
	title: "reads and run lifecycle actions over the v1 API (test runs, cases, results, properties)",
	usage: []string{
		"testorama test runs [list] [flags]",
		"testorama test runs <id> [--results] [--failed-only] [--open] [flags]",
		"testorama test runs pin <run> [--reason text] [flags]",
		"testorama test runs unpin <run> [--reason text] [flags]",
		"testorama test cases [list] [flags]",
		"testorama test cases <name> [--history] [--window 30d] [flags]",
		"testorama test results <id> [--testrun ID] [flags]",
		"testorama test properties [--keys] [flags]",
	},
	subs: []subEntry{
		{
			usage:   "test runs [list]",
			short:   "list test runs with verdicts, counters and ages",
			flagsFn: func(fs *pflag.FlagSet) { runsListFlags(fs) },
			examples: []string{
				"testorama test runs --filter 'verdict==failed' -j",
				"testorama test runs list -l 10",
			},
		},
		{
			usage:   "test runs <id>",
			short:   "one test run; -r lists its results, -o prints/opens the report view",
			flagsFn: func(fs *pflag.FlagSet) { runsDetailFlags(fs) },
			examples: []string{
				"testorama test runs l7f3 --results --failed-only",
				"testorama test runs l7f3 --open",
			},
		},
		// THE RETENTION PIN (add-pin-to-cli-and-ui): the two-verb grammar
		// for the ladder's exemption flag — beside the run's other verbs
		// (its family), each with BOTH argument forms in its examples (the
		// display form resolves through the project's resolve route; the
		// full id passes as given)
		{
			usage:   "test runs pin <run>",
			short:   "keep a test run forever: exempt from the retention sweep and quota tiers",
			flagsFn: func(fs *pflag.FlagSet) { pinFlags(fs) },
			examples: []string{
				"testorama test runs pin RUN-2S4RW67 --reason 'release 1.2'",
				"testorama test runs pin 01JD6KPX7QVR2Y4WZN9MAB2CD3",
			},
		},
		{
			usage:   "test runs unpin <run>",
			short:   "stop keeping a test run forever: the retention ladder resumes at the next sweep",
			flagsFn: func(fs *pflag.FlagSet) { pinFlags(fs) },
			examples: []string{
				"testorama test runs unpin RUN-2S4RW67",
				"testorama test runs unpin 01JD6KPX7QVR2Y4WZN9MAB2CD3",
			},
		},
		{
			usage:   "test cases [list]",
			short:   "list cases with runs, flakiness, mutes and durations",
			flagsFn: func(fs *pflag.FlagSet) { casesListFlags(fs) },
			examples: []string{
				"testorama test cases --flaky --muted",
			},
		},
		{
			usage:   "test cases <name>",
			short:   "one case by name/full name/stable key/id; --history shows its results",
			flagsFn: func(fs *pflag.FlagSet) { casesDetailFlags(fs) },
			examples: []string{
				"testorama test cases 'acme.tests.Login' --history --window 7d",
			},
		},
		{
			usage:   "test results <id>",
			short:   "one result (single test occurrence) + the report deep-link",
			flagsFn: func(fs *pflag.FlagSet) { resultDetailFlags(fs) },
			examples: []string{
				"testorama test results r8k2 --testrun l7f3",
			},
		},
		{
			usage:   "test properties",
			short:   "discovered test run property keys (filter building)",
			flagsFn: func(fs *pflag.FlagSet) { propertiesFlags(fs) },
			examples: []string{
				"testorama test properties --keys",
			},
		},
	},
}

// defectGroupSpec is the `defect` group help page.
var defectGroupSpec = &groupSpec{
	name:  "defect",
	title: "failure aggregates (not a test-something — defects own their noun)",
	usage: []string{
		"testorama defect [list] [flags]",
		"testorama defect <id> [flags]",
	},
	subs: []subEntry{
		{
			usage:   "defect [list]",
			short:   "defect queues by state (-s) and category (-c)",
			flagsFn: func(fs *pflag.FlagSet) { defectListFlags(fs) },
			examples: []string{
				"testorama defect --state known",
				"testorama defect list --category test -j",
			},
		},
		{
			usage:   "defect <id>",
			short:   "one defect: case links, scopes, occurrences, policy mutes",
			flagsFn: func(fs *pflag.FlagSet) { defectDetailFlags(fs) },
			examples: []string{
				"testorama defect d41",
			},
		},
	},
}

// triageGroupSpec is the `triage` group help page.
var triageGroupSpec = &groupSpec{
	name:  "triage",
	title: "the suggestion queue and its actions",
	usage: []string{
		"testorama triage [queue] [flags]",
		"testorama triage confirm <id> [--note text] [flags]",
		"testorama triage dismiss <id> [--note text] [flags]",
		"testorama triage mute <case> --reason <text> [--until 7d] [flags]",
		"testorama triage unmute <case> [flags]",
	},
	subs: []subEntry{
		{
			usage:   "triage [queue]",
			short:   "the suggestion queue (failure-signature aggregates, scope links)",
			flagsFn: func(fs *pflag.FlagSet) { triageQueueFlags(fs) },
			examples: []string{
				"testorama triage --state all",
			},
		},
		{
			usage:   "triage confirm <id>",
			short:   "confirm a suggestion: creates the defect, links the case, applies policy mutes",
			flagsFn: func(fs *pflag.FlagSet) { triageConfirmFlags(fs) },
			examples: []string{
				"testorama triage confirm s9k3 --note 'confirmed bug'",
			},
		},
		{
			usage:   "triage dismiss <id>",
			short:   "drop a suggestion from the queue",
			flagsFn: func(fs *pflag.FlagSet) { triageConfirmFlags(fs) },
			examples: []string{
				"testorama triage dismiss s9k2",
			},
		},
		{
			usage:   "triage mute <case>",
			short:   "mute a case directly (--reason required, --until sets expiry)",
			flagsFn: func(fs *pflag.FlagSet) { muteFlags(fs) },
			examples: []string{
				"testorama triage mute 'acme.tests.FlakyWidget' --reason 'infra flake INFRA-41' --until 7d",
			},
		},
		{
			usage:   "triage unmute <case>",
			short:   "lift a case's mutes",
			flagsFn: func(fs *pflag.FlagSet) { unmuteFlags(fs) },
			examples: []string{
				"testorama triage unmute 'acme.tests.FlakyWidget'",
			},
		},
	},
}

// AllGroups maps the group word to its spec (help rendering + `help <group>`).
var AllGroups = map[string]*groupSpec{
	"test":   testGroupSpec,
	"defect": defectGroupSpec,
	"triage": triageGroupSpec,
	"set":    setGroupSpec,
	"admin":  adminGroupSpec,
}

// splitPositional is the reorder core over MULTIPLE flagsets (a group
// dispatcher probes with the union of its subcommands' flags): returns
// (flag tokens + their values, positionals) in order. A token unknown to
// every set is positional (it belongs to the wrapped command or is an
// id).
func splitPositional(sets []*pflag.FlagSet, args []string) (flags, pos []string) {
	lookup := func(name string) bool {
		for _, fs := range sets {
			if fs.Lookup(name) != nil {
				return true
			}
		}
		return len(name) == 1 && func() bool {
			for _, fs := range sets {
				if fs.ShorthandLookup(name) != nil {
					return true
				}
			}
			return false
		}()
	}
	boolFlag := func(name string) bool {
		for _, fs := range sets {
			f := fs.Lookup(name)
			if f == nil && len(name) == 1 { // ShorthandLookup PANICS on len>1
				f = fs.ShorthandLookup(name)
			}
			if f != nil {
				return f.NoOptDefVal != ""
			}
		}
		return false
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "--") && a != "---" {
			name := strings.TrimPrefix(a, "--")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				name = name[:eq]
			}
			if lookup(name) {
				flags = append(flags, a)
				if !strings.Contains(a, "=") && !boolFlag(name) && i+1 < len(args) {
					i++
					flags = append(flags, args[i])
				}
				continue
			}
		} else if strings.HasPrefix(a, "-") && a != "-" && len(a) > 1 {
			name := strings.TrimPrefix(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				name = name[:eq]
			}
			if lookup(name[:1]) {
				flags = append(flags, a)
				if len(name) == 1 && !strings.Contains(a, "=") && !boolFlag(name) && i+1 < len(args) {
					i++
					flags = append(flags, args[i])
				}
				continue
			}
		}
		pos = append(pos, a)
	}
	return flags, pos
}

// groupHasPositional reports whether args carry any positional token
// under the union of the given flagsets — how [list]|<id> groups decide
// between their two runners without parsing twice.
func groupHasPositional(sets []*pflag.FlagSet, args []string) bool {
	_, pos := splitPositional(sets, args)
	return len(pos) > 0
} // WriteGroupHelp renders one group's help page: overview line, usage
// block, per-subcommand flags (first occurrence wins — the shared
// connection flags render once) and examples. Plain text when piped; bold
// headers + accented command phrases on a TTY (same parity law as the
// root usage). The page is built in memory and written once: the write's
// error is returned (a CLI writing to a closed pipe exits with the error
// instead of silently losing the page).
func WriteGroupHelp(w io.Writer, g *groupSpec) error {
	u := cli.New(w)
	styled := u.Styled()
	head := func(s string) string {
		if styled {
			return u.Bold(s)
		}
		return s
	}
	cmdAccent := func(line string) string {
		if !styled {
			return line
		}
		// accent the leading command phrase (up to the first flag/bracket)
		trimmed := strings.TrimLeft(line, " ")
		indent := line[:len(line)-len(trimmed)]
		end := len(trimmed)
		for i := 0; i < len(trimmed); i++ {
			if trimmed[i] == '[' || trimmed[i] == '-' && i > 0 && trimmed[i-1] == ' ' {
				end = i
				break
			}
		}
		return indent + u.Accent(trimmed[:end]) + trimmed[end:]
	}

	var b strings.Builder
	fmt.Fprintf(&b, "testorama %s — %s\n\n", g.name, g.title)
	b.WriteString(head("usage:") + "\n")
	for _, line := range g.usage {
		b.WriteString(cmdAccent("  "+line) + "\n")
	}
	b.WriteString("\n")

	seen := map[string]bool{}
	flagSig := func(f *pflag.Flag) string {
		return f.Name + "\x00" + f.Shorthand + "\x00" + f.Usage + "\x00" + f.Value.Type()
	}
	first := true
	for _, sub := range g.subs {
		label := "subcommands:"
		if !first {
			label = ""
		}
		first = false
		if label != "" {
			b.WriteString(head(label) + "\n")
		}
		fmt.Fprintf(&b, "  %s\n", cmdAccent("testorama "+sub.usage))
		if sub.short != "" {
			fmt.Fprintf(&b, "      %s\n", sub.short)
		}
		if sub.flagsFn != nil {
			fs := pflag.NewFlagSet(sub.usage, pflag.ContinueOnError)
			sub.flagsFn(fs)
			// Render only flags not already shown by an earlier entry
			// (the shared connection block prints once per group page).
			subset := pflag.NewFlagSet(sub.usage, pflag.ContinueOnError)
			fs.VisitAll(func(f *pflag.Flag) {
				sig := flagSig(f)
				if seen[sig] {
					return
				}
				seen[sig] = true
				subset.AddFlag(f)
			})
			if subset.HasFlags() {
				for _, line := range strings.Split(strings.TrimRight(subset.FlagUsages(), "\n"), "\n") {
					b.WriteString("  " + line + "\n")
				}
			}
		}
		if len(sub.examples) > 0 {
			b.WriteString("\n")
			b.WriteString(head("examples:") + "\n")
			for _, e := range sub.examples {
				b.WriteString(cmdAccent("  "+e) + "\n")
			}
		}
		b.WriteString("\n")
	}
	_, err := io.WriteString(w, strings.TrimRight(b.String(), "\n")+"\n")
	return err
}
