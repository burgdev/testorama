// help.go — the generated menu (`dev help`) and the unknown-command
// closest-match hint.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
)

// osStdout is os.Stdout (indirection point for tests).
func osStdout() *os.File { return os.Stdout }

// writeMenu renders the grouped command menu (the registry IS the
// source; new commands appear by existing in the table).
func writeMenu(w io.Writer) {
	fmt.Fprintln(w, "dev — the Testorama dev tool (one entry; just recipes under the hood)")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Usage: dev <command> [args] [-- passthrough]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Common flags (every command):")
	fmt.Fprintln(w, "  -q, --quiet      tails only (suppress streaming output)")
	fmt.Fprintln(w, "      --json       structured result: {ok, duration, tail, links}")
	fmt.Fprintln(w, "  -n, --dry-run    print the underlying command, run nothing")
	fmt.Fprintln(w, "      --uncapped   no compile cap: drop GOMAXPROCS and every -p from GOFLAGS")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Compile budget: every command runs at four workers (GOMAXPROCS=4 unless set;")
	fmt.Fprintln(w, "GOFLAGS gains -p=4 unless it holds a -p); the dry run and the dev: → line show it.")
	fmt.Fprintln(w, "GOFLAGS gains -trimpath too, unless it holds one, under --uncapped as well:")
	fmt.Fprintln(w, "every clone on the machine shares one set of compiled packages.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Commands:")
	cmds := commands()
	for _, g := range groupOrder {
		var lines []string
		for _, c := range cmds {
			if c.Group == g {
				lines = append(lines, fmt.Sprintf("  %-12s %s", c.Name, c.Help))
			}
		}
		if len(lines) == 0 {
			continue
		}
		if g != "" {
			fmt.Fprintf(w, "%s:\n", g)
		}
		for _, ln := range lines {
			fmt.Fprintln(w, ln)
		}
	}
	// The ungrouped tail (help itself), visually separated.
	ungrouped := false
	for _, c := range cmds {
		if c.Group == "" {
			if !ungrouped {
				fmt.Fprintln(w, "")
				ungrouped = true
			}
			fmt.Fprintf(w, "  %-12s %s\n", c.Name, c.Help)
		}
	}
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Entries: just dev <anything> · just devtool <anything> · just dev-build")
	fmt.Fprintln(w, "Recipe passthrough after -- reaches the underlying generator (dev examples huge -- -flat).")
}

// writeCommandHelp renders one command's usage + its flag set.
func writeCommandHelp(w io.Writer, c Command) {
	fmt.Fprintf(w, "Usage: %s\n\n  %s\n", c.Usage, c.Help)
	if c.Group != "" {
		fmt.Fprintf(w, "  group: %s\n", c.Group)
	}
	fmt.Fprintln(w, "  common flags: -q/--quiet, --json, -n/--dry-run, --uncapped")
}

// runHelp is the `dev help` command.
func runHelp(ctx context.Context, args []string) error {
	if len(args) == 0 {
		writeMenu(osStdout())
		return nil
	}
	c, ok := lookup(args[0])
	if !ok {
		return unknownCommand(args[0])
	}
	writeCommandHelp(osStdout(), c)
	return nil
}

// unknownCommand builds the did-you-mean error (message only; main
// prints the menu after it).
func unknownCommand(name string) error {
	hint := ""
	if match := closestMatch(name); match != "" {
		hint = fmt.Sprintf(" — did you mean `dev %s`?", match)
	}
	if r, ok := reservedNames[name]; ok {
		return usageErrf("dev %s: a reserved recipe name (%s), not a subcommand", name, r)
	}
	return usageErrf("unknown command %q%s", name, hint)
}

// closestMatch resolves a typo to a command: exact (trivial), a unique
// prefix, then the minimal Levenshtein distance ≤ 2. Empty = no hint.
func closestMatch(name string) string {
	cmds := commands()
	// Unique prefix.
	var prefix string
	for _, c := range cmds {
		if strings.HasPrefix(c.Name, name) {
			if prefix != "" {
				prefix = "" // ambiguous
				break
			}
			prefix = c.Name
		}
	}
	if prefix != "" {
		return prefix
	}
	best, bestD := "", 3 // distances above 2 are noise
	for _, c := range cmds {
		if d := levenshtein(name, c.Name); d < bestD {
			best, bestD = c.Name, d
		}
	}
	return best
}

// levenshtein is the classic edit distance (lowercase names compared).
func levenshtein(a, b string) int {
	a, b = strings.ToLower(a), strings.ToLower(b)
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := 0; j <= len(b); j++ {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min3(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}
