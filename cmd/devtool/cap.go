// cap.go — THE COMPILE BUDGET (openspec add-compile-slot, design
// R-C2; the owner's ruling of 2026-12-03): the devtool caps every
// delegate's compile at four workers by default, and --uncapped removes
// the cap, the caller's own exports included.
//
// What the cap means (design R-C2): `-p 4` bounds the go command's
// concurrent ACTIONS (compiles, links, vets, the test binaries go test
// runs) to four; GOMAXPROCS=4 is read by every Go process the recipe
// starts (the go command, each compile and link, the test binaries, so
// t.Parallel fans out at four). GOMAXPROCS=4 alone already implies
// -p 4; -p=4 stays for a caller who raised GOMAXPROCS. Node (vue-tsc,
// vite) is bound by neither: the justfile's compile slot is its only
// bound — and the web gates cap the vitest pool by their own knob
// (TESTORAMA_WEB_WORKERS, scripts/web-workers.sh: fix-micro-2026-12-05-tools,
// R2), which --uncapped does not lift. The Go recipes set no cap of
// their own.
package main

import (
	"os"
	"slices"
	"strings"
)

// capWorkers is the default width, for both variables.
const capWorkers = "4"

// compileCap is what one child's environment gets for the budget: the
// entries SET (appended after the inherited environment: os/exec keeps
// the last entry of a name, so a set entry overrides the caller's) and
// the names REMOVED (--uncapped; execOpts.UnsetEnv, since os/exec has
// no removal form).
type compileCap struct {
	Set   []string // NAME=value, GOFLAGS before GOMAXPROCS (the label's order)
	Unset []string // names
}

// compileCapFor resolves the budget against the caller's environment,
// variable by variable (design R-C2's per-variable merge):
//
//	capped:   GOMAXPROCS=4 unless GOMAXPROCS is set (an empty value is
//	          unset: the Go runtime ignores it); -p=4 appended to the
//	          caller's GOFLAGS unless it already holds a -p entry (the
//	          caller's other flags are kept).
//	uncapped: GOMAXPROCS removed; every -p entry stripped from GOFLAGS
//	          (GOFLAGS removed too when nothing remains).
func compileCapFor(env []string, uncapped bool) compileCap {
	gomaxprocs, _ := envValue(env, "GOMAXPROCS")
	goflags, _ := envValue(env, "GOFLAGS")
	entries := strings.Fields(goflags)
	rest := make([]string, 0, len(entries))
	hasP := false
	for _, e := range entries {
		if isGoFlagP(e) {
			hasP = true
			continue
		}
		rest = append(rest, e)
	}
	if uncapped {
		c := compileCap{Unset: []string{"GOMAXPROCS"}}
		switch {
		case !hasP:
		case len(rest) == 0:
			c.Unset = append(c.Unset, "GOFLAGS")
		default:
			c.Set = []string{"GOFLAGS=" + strings.Join(rest, " ")}
		}
		return c
	}
	var c compileCap
	if !hasP {
		c.Set = append(c.Set, "GOFLAGS="+strings.Join(append(rest, "-p="+capWorkers), " "))
	}
	if gomaxprocs == "" {
		c.Set = append(c.Set, "GOMAXPROCS="+capWorkers)
	}
	return c
}

// isGoFlagP reports whether a GOFLAGS entry sets -p, in either spelling
// the go command reads (-p=4, --p=4; a bare -p is the flag too). The
// name is what precedes the first `=`, so -pkgdir=x is not -p.
func isGoFlagP(entry string) bool {
	if !strings.HasPrefix(entry, "-") {
		return false
	}
	name := strings.TrimLeft(entry, "-")
	if i := strings.Index(name, "="); i >= 0 {
		name = name[:i]
	}
	return name == "p"
}

// envName is an environment entry's name (the entry itself when it
// carries no `=`).
func envName(kv string) string {
	if i := strings.Index(kv, "="); i >= 0 {
		return kv[:i]
	}
	return kv
}

// envValue is the last value of name in env (the one os/exec keeps), and
// whether the name is there at all.
func envValue(env []string, name string) (string, bool) {
	value, ok := "", false
	for _, kv := range env {
		if envName(kv) == name {
			value, ok = strings.TrimPrefix(kv, name+"="), true
		}
	}
	return value, ok
}

// withoutEnv removes every entry whose name is in names.
func withoutEnv(env []string, names ...string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if !slices.Contains(names, envName(kv)) {
			out = append(out, kv)
		}
	}
	return out
}

// compileCap is the budget under the command's flags, resolved against
// the devtool's own environment (what the child would inherit).
func (o commonOpts) compileCap() compileCap { return compileCapFor(os.Environ(), o.Uncapped) }

// apply merges the budget into exec options: the cap's entries first,
// the options' own Env after them (a plan's explicit setting wins, the
// last entry being the one os/exec keeps), the removals joined.
func (c compileCap) apply(eo execOpts) execOpts {
	if len(c.Set) > 0 {
		eo.Env = append(slices.Clone(c.Set), eo.Env...)
	}
	eo.UnsetEnv = append(eo.UnsetEnv, c.Unset...)
	return eo
}
