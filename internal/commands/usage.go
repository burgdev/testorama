package commands

// usage.go — the shared CLI plumbing every command (fat or thin)
// dispatches through (openspec add-thin-client): the usage-error
// vocabulary (exit 2 vs exit 1), the help pre-check, pflag usage
// rendering, positional reordering and the connection-client factory.
// Extracted verbatim from the old package-main helpers so the command
// bodies moved into this package read unchanged.

import (
	"fmt"
	"strings"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
)

// UsageError marks usage problems (bad flags, missing required args): the
// process exits 2 instead of 1 so CI can tell "wrong invocation" from
// "command failed" (documented in the help footer).
type UsageError struct{ Err error }

func (u UsageError) Error() string { return u.Err.Error() }
func (u UsageError) Unwrap() error { return u.Err }

// UsageErr wraps a usage problem.
func UsageErr(format string, a ...any) error {
	return UsageError{fmt.Errorf(format, a...)}
}

// WantsHelp reports whether args are a bare help request (-h/--help first,
// or "help" alone) — checked before parsing so no command needs a --help
// flag polluting its flag table.
func WantsHelp(args []string) bool {
	if len(args) == 0 {
		return false
	}
	return args[0] == "-h" || args[0] == "--help" ||
		(args[0] == "help" && len(args) == 1)
}

// GroupUsageError marks an unknown subcommand inside a group: main prints
// the GROUP help (not the root overview) and exits 2 — the user was one
// level deep, so that is the relevant surface.
type GroupUsageError struct{ Group, Sub string }

func (e GroupUsageError) Error() string {
	return fmt.Sprintf("%s: unknown subcommand %q", e.Group, e.Sub)
}

func GroupUnknownSubcommand(group, sub string) error {
	return GroupUsageError{Group: group, Sub: sub}
}

func SubUsage(fs *pflag.FlagSet, usage string, examples ...string) func() {
	return func() {
		out := fs.Output()
		fmt.Fprintln(out, "usage: "+usage)
		if len(examples) > 0 {
			fmt.Fprintln(out, "")
			fmt.Fprintln(out, "examples:")
			for _, e := range examples {
				fmt.Fprintln(out, "  "+e)
			}
		}
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, fs.FlagUsages())
	}
}

// CliCounts adapts the wire counters for the shared rendering helper.
func CliCounts(c counts) cli.Counts {
	return cli.Counts{
		Passed: c.Passed, Failed: c.Failed, Broken: c.Broken,
		Skipped: c.Skipped, Unknown: c.Unknown, Total: c.Total, Flaky: c.Flaky,
	}
}

func ReorderPositionals(fs *pflag.FlagSet, args []string) []string {
	lookup := func(name string) bool {
		if fs.Lookup(name) != nil {
			return true
		}
		return len(name) == 1 && fs.ShorthandLookup(name) != nil
	}
	boolFlag := func(name string) bool {
		f := fs.Lookup(name)
		if f == nil {
			f = fs.ShorthandLookup(name)
		}
		return f != nil && f.NoOptDefVal != ""
	}
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			// keep the terminator: flags already moved ahead of it, so it
			// still lands after ours and before the child's argv
			pos = append(pos, "--")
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
				// known non-bool flag with a separate value: the value
				// rides along (never mistaken for a positional)
				if !strings.Contains(a, "=") && !boolFlag(name) && i+1 < len(args) {
					i++
					flags = append(flags, args[i])
				}
				continue
			}
		} else if strings.HasPrefix(a, "-") && a != "-" && len(a) > 1 {
			// shorthand cluster: known when the FIRST letter is a known
			// shorthand (pflag consumes the cluster as flag + inline value)
			name := strings.TrimPrefix(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				name = name[:eq]
			}
			if lookup(name[:1]) {
				flags = append(flags, a)
				// separate value only when the cluster is a lone shorthand
				// of a non-bool flag (-f x, not -fx / -f=x)
				if len(name) == 1 && !strings.Contains(a, "=") && !boolFlag(name) && i+1 < len(args) {
					i++
					flags = append(flags, args[i])
				}
				continue
			}
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

// Prepend builds argv prefixes for the hidden aliases: Prepend(rest,
// "runs", "detail") turns `testrun l7f --json` into the group argv
// [runs detail l7f --json].
func Prepend(rest []string, head ...string) []string {
	out := make([]string, 0, len(head)+len(rest))
	out = append(out, head...)
	return append(out, rest...)
}

// SplitConfigFlag extracts the persistent --config flag (either
// "--config=path" or "--config path") from anywhere in the argument
// vector BEFORE the `--` terminator and returns the remaining args in
// order. A --config without a value is an error. Everything from a `--`
// terminator on is verbatim subcommand argv — a wrapped command's own
// `--config` flag is never ours to strip (`run -- myapp --config
// prod.toml` must hand the child its flag).
func SplitConfigFlag(args []string) (rest []string, path string, err error) {
	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		switch {
		case args[i] == "--config":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("--config needs a file path")
			}
			i++
			path = args[i]
		case strings.HasPrefix(args[i], "--config="):
			path = strings.TrimPrefix(args[i], "--config=")
			if path == "" {
				return nil, "", fmt.Errorf("--config needs a file path")
			}
		default:
			rest = append(rest, args[i])
		}
	}
	return rest, path, nil
}
