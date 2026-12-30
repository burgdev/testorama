package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRegistryComplete(t *testing.T) {
	cmds := commands()
	if len(cmds) == 0 {
		t.Fatal("empty registry")
	}
	seen := map[string]bool{}
	for _, c := range cmds {
		if c.Name == "" || c.Help == "" || c.Usage == "" || c.Run == nil {
			t.Errorf("incomplete command %+v", c)
		}
		if seen[c.Name] {
			t.Errorf("duplicate command %q", c.Name)
		}
		seen[c.Name] = true
		// The reserved recipe names must NEVER be subcommands (the
		// no-cycle law).
		if _, reserved := reservedNames[c.Name]; reserved {
			t.Errorf("%q is a reserved recipe name, not a subcommand", c.Name)
		}
	}
	// The phase-1 surface from the proposal table, plus the four wrappers
	// (openspec add-compile-slot, R-C3), the spelling count gate
	// (fix-micro-2026-12-05-tools, R1) and the lane workspaces (openspec
	// lane-workspaces-workz, lot 2).
	for _, want := range []string{"setup", "lane", "check", "test", "build", "web", "docs",
		"demo", "examples", "report", "shots", "openapi", "release", "help",
		"lint", "sqlc", "visual", "audit-sheets", "typos"} {
		if !seen[want] {
			t.Errorf("command %q missing from the registry", want)
		}
	}
	// The wrappers' groups (R-C3): lint, visual and audit-sheets under
	// verify, sqlc under generate; the lane workspaces beside setup.
	for name, group := range map[string]string{"lint": "verify", "visual": "verify", "audit-sheets": "verify", "typos": "verify", "sqlc": "generate", "lane": "setup"} {
		c, ok := lookup(name)
		if !ok || c.Group != group {
			t.Errorf("command %q: group = %q, want %q", name, c.Group, group)
		}
	}
}

func TestLookup(t *testing.T) {
	if _, ok := lookup("check"); !ok {
		t.Fatal("check not found")
	}
	if _, ok := lookup("nope"); ok {
		t.Fatal("nope found?")
	}
}

func TestWriteMenu(t *testing.T) {
	var buf bytes.Buffer
	writeMenu(&buf)
	out := buf.String()
	for _, want := range []string{
		"Usage: dev <command>", "--quiet", "--json", "--dry-run", "--uncapped",
		"setup", "verify", "examples", "release",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("menu missing %q", want)
		}
	}
	// The common flags render BOTH forms (the pflag ruling).
	if !strings.Contains(out, "-q, --quiet") || !strings.Contains(out, "-n, --dry-run") {
		t.Error("menu must render long+short common flag forms")
	}
}

func TestClosestMatch(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"chek", "check"},     // edit distance 1
		{"check", "check"},    // exact
		{"examp", "examples"}, // unique prefix
		{"reprot", "report"},  // transposition-ish
		{"xyzzy", ""},         // no hint
		{"", ""},
	}
	for _, c := range cases {
		if got := closestMatch(c.in); got != c.want {
			t.Errorf("closestMatch(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestUnknownCommandReserved(t *testing.T) {
	err := unknownCommand("dev")
	if err == nil || !strings.Contains(err.Error(), "reserved recipe name") {
		t.Fatalf("reserved name must be called out: %v", err)
	}
	err = unknownCommand("chek")
	if err == nil || !strings.Contains(err.Error(), "did you mean `dev check`?") {
		t.Fatalf("closest-match hint missing: %v", err)
	}
}

func TestLevenshtein(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"check", "check", 0},
		{"chek", "check", 1},
		{"abc", "xyz", 3},
		{"", "ab", 2},
	}
	for _, c := range cases {
		if got := levenshtein(c.a, c.b); got != c.want {
			t.Errorf("levenshtein(%q,%q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
