// registry.go — the command registry: one table mapping name → runner
// + flags + help + group (the design's single source for dispatch AND
// `dev help`). The reserved recipe names (dev / devtool / dev-build)
// are OURS — the justfile entries that reach us — and are rejected as
// subcommands so the delegation can never cycle.
package main

import (
	"context"
)

// Command is one devtool subcommand.
type Command struct {
	Name  string
	Group string // menu group (setup | verify | build | web | docs | demo | examples | generate | release)
	Help  string // one-line help for the menu
	Usage string // usage line (args + flags) for `dev help <name>`
	Run   func(ctx context.Context, args []string) error
}

// reservedNames are the justfile recipes that REACH the devtool
// (`just dev`, `just devtool`, `just dev-build`). They can never be
// subcommands: dev → just dev → dev dev → … would cycle.
var reservedNames = map[string]string{
	"dev":       "the recipe you are already inside (`just dev <command>`)",
	"devtool":   "alias recipe for `just dev` (`just devtool <command>`)",
	"dev-build": "builds the ./devtool binary (`just dev-build`)",
}

// groupOrder is the menu's group order (mirrors the justfile's groups).
var groupOrder = []string{"setup", "verify", "build", "web", "docs", "demo", "examples", "generate", "release"}

// commands builds the registry in menu order.
func commands() []Command {
	return []Command{
		{Name: "setup", Group: "setup",
			Help:  "toolchain checks (go, node, pnpm, scanners)",
			Usage: "dev setup",
			Run:   runSetup},
		{Name: "lane", Group: "setup",
			Help:  "the lanes (the master's): new | provision | box | seeds | release | show | pr",
			Usage: "dev lane <new|provision|release|show> <change|path> [<base>] [<box>] | box <change> <minutes> | seeds | pr <open|approve|merge|disarm> <change> ...",
			Run:   runLane},
		{Name: "check", Group: "verify",
			Help:  "the verify tiers (default: lane — the PR gate)",
			Usage: "dev check [-t tier] [--pkgs a,b]   tier: fast | lane | full | committed",
			Run:   runCheck},
		{Name: "test", Group: "verify",
			Help:  "focused test runner (just testf)",
			Usage: "dev test <Focus> [pkg...]",
			Run:   runTest},
		{Name: "lint", Group: "verify",
			Help:  "the void-directive guard, then golangci-lint (just lint)",
			Usage: "dev lint",
			Run:   runLint},
		{Name: "visual", Group: "verify",
			Help:  "the visual regression suite (just visual; update = refresh the baselines)",
			Usage: "dev visual [update]",
			Run:   runVisual},
		{Name: "audit-sheets", Group: "verify",
			Help:  "the cross-surface sheets composite, on demand (just audit-sheets)",
			Usage: "dev audit-sheets [run] [args...]",
			Run:   runAuditSheets},
		{Name: "typos", Group: "verify",
			Help:  "the spelling count gate: the advisory's engine over the tree, against the dictionary's recorded count (just typos)",
			Usage: "dev typos",
			Run:   runTypos},
		{Name: "build", Group: "build",
			Help:  "build the server (dev default; --release; --os GOOS)",
			Usage: "dev build [--release] [--os GOOS]",
			Run:   runBuild},
		{Name: "web", Group: "web",
			Help:  "the web gates: build | bundle | test | lint | vitest | types | e2e | journey",
			Usage: "dev web <gate>",
			Run:   runWeb},
		{Name: "docs", Group: "docs",
			Help:  "the docs site: build | serve | serve-prod | …",
			Usage: "dev docs <action>",
			Run:   runDocs},
		{Name: "demo", Group: "demo",
			Help:  "the demo tour: serve | tests | live | all | stop | restart | rebuild | clean",
			Usage: "dev demo <action> [runs]",
			Run:   runDemo},
		{Name: "examples", Group: "examples",
			Help:  "the example gallery — large/huge NATIVE (series + runs loops)",
			Usage: "dev examples <shape> [n] [-s NAME] [-r N] [--seed N] [-- gen-flags]",
			Run:   runExamples},
		{Name: "report", Group: "examples",
			Help:  "the clickable links for an uploaded testrun (by ref)",
			Usage: "dev report <runref>",
			Run:   runReport},
		{Name: "shots", Group: "docs",
			Help:  "the guide screenshot sweep (needs the demo server)",
			Usage: "dev shots",
			Run:   runShots},
		{Name: "openapi", Group: "generate",
			Help:  "regenerate api/openapi-v1.json",
			Usage: "dev openapi",
			Run:   runOpenAPI},
		{Name: "sqlc", Group: "generate",
			Help:  "regenerate internal/db/queries from sqlc.yaml (diff = the committed-tree pin)",
			Usage: "dev sqlc [diff]",
			Run:   runSqlc},
		{Name: "release", Group: "release",
			Help:  "Tier-3 verify battery; --cut <level> = the version cut",
			Usage: "dev release [--cut major|minor|patch]",
			Run:   runRelease},
		{Name: "help", Group: "",
			Help:  "this menu (dev help <command>: one command)",
			Usage: "dev help [command]",
			Run:   runHelp},
	}
}

// lookup finds a command by exact name.
func lookup(name string) (Command, bool) {
	for _, c := range commands() {
		if c.Name == name {
			return c, true
		}
	}
	return Command{}, false
}
