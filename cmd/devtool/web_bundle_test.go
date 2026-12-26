package main

// web_bundle_test.go — the pins of THE BUNDLE-ONLY BUILD (openspec
// fix-micro-2026-12-26-type-check-once): the implementer checks types,
// whoever builds an already checked commit bundles only. The pins read
// the text of the script, the recipes and the evidence-pair scripts, so
// they need no node_modules and run wherever the Go tests do. The web
// gate around the recipe is web_gate_test.go's.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// webScripts reads the scripts of web/package.json.
func webScripts(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "web", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(b, &pkg); err != nil {
		t.Fatal(err)
	}
	return pkg.Scripts
}

// TestTheBundleScriptRunsNoTypeCheck: build:bundle is the bundler alone,
// and build and check keep the wrapper. THE NAMED MUTANTS: the wrapper
// (or vue-tsc) put in front of build:bundle; the wrapper dropped from
// build; check no longer the wrapper.
func TestTheBundleScriptRunsNoTypeCheck(t *testing.T) {
	t.Parallel()
	const wrapper, bundle = "node scripts/type-check.mjs", "vite build"
	scripts := webScripts(t)
	for name, want := range map[string]string{
		"build:bundle": bundle,
		"build":        wrapper + " && " + bundle,
		"check":        wrapper,
	} {
		if got := scripts[name]; got != want {
			t.Errorf("web/package.json script %q = %q, want %q", name, got, want)
		}
	}
	// A lifecycle script would run beside it.
	for _, hook := range []string{"prebuild:bundle", "postbuild:bundle"} {
		if got, ok := scripts[hook]; ok {
			t.Errorf("web/package.json has %q (%q): the bundle-only build is one command", hook, got)
		}
	}
}

// justRecipe returns a root justfile recipe: the dependencies on its
// header line, and its body without the comment lines.
func justRecipe(t *testing.T, name string) (deps, body string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "justfile"))
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	in := false
	for _, line := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(line, name+":"); ok {
			deps, in = strings.TrimSpace(rest), true
			continue
		}
		if !in {
			continue
		}
		if !strings.HasPrefix(line, "    ") {
			break
		}
		if trimmed := strings.TrimSpace(line); !strings.HasPrefix(trimmed, "#") {
			lines = append(lines, trimmed)
		}
	}
	if !in {
		t.Fatalf("the justfile has no recipe %s", name)
	}
	return deps, strings.Join(lines, "\n")
}

// TestTheBundleRecipeInstallsAndChecksNothing: `just _web-bundle` accepts
// a linked node_modules, installs nothing, checks no types, and still
// embeds the app and builds the binary. THE NAMED MUTANTS: the guard that
// refuses a link as the dependency; an install in the steps; `run build`
// in place of `run build:bundle`; the embed or the go build dropped.
func TestTheBundleRecipeInstallsAndChecksNothing(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"_web-bundle", "_web-bundle-steps"} {
		if deps, _ := justRecipe(t, name); deps != "_web-check-linked-modules" {
			t.Errorf("%s depends on %q, want _web-check-linked-modules (a clone with a linked node_modules builds)", name, deps)
		}
	}
	// `just web bundle` is the dispatcher's arm to the recipe.
	_, dispatch := justRecipe(t, `web what="" *rest`)
	if !regexp.MustCompile(`(?m)^bundle\)\s+exec just _web-bundle ;;$`).MatchString(dispatch) {
		t.Errorf("`just web bundle` does not run _web-bundle:\n%s", dispatch)
	}
	_, body := justRecipe(t, "_web-bundle-steps")
	for _, want := range []string{
		"bash scripts/gen-web-buildinfo.sh",
		"cd web && pnpm run build:bundle && bash scripts/gen-embed.sh",
		"-o bin/testorama ./cmd/testorama",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("_web-bundle-steps lacks %q:\n%s", want, body)
		}
	}
	if m := regexp.MustCompile(`pnpm (install|i)\b|pnpm run (build|check)(\s|$)|vue-tsc|type-check|_web-(build|types|test)|web (build|types|test)\b`).FindString(body); m != "" {
		t.Errorf("_web-bundle-steps installs or checks types (%q):\n%s", m, body)
	}
}

// TestTheEvidencePairScriptsBundleOnly: each pair build builds a side
// with the command of build:bundle, named directly (a before clone may
// predate the script), and neither builds with the check nor checks. THE
// NAMED MUTANT: one script back on `pnpm run build`.
func TestTheEvidencePairScriptsBundleOnly(t *testing.T) {
	t.Parallel()
	bundle := "cd web && pnpm exec " + webScripts(t)["build:bundle"] + " && bash scripts/gen-embed.sh"
	checked := regexp.MustCompile(`pnpm (run )?(build|check)\b|vue-tsc|type-check\.mjs`)
	for _, name := range []string{
		"scripts/declared-pair.sh",
		"scripts/git-link-evidence-pair.sh",
		"scripts/packs-evidence-pair.sh",
		"scripts/projects-repo-key-pair.sh",
		"web/tests/journey/viewer-cookie-recipe.sh",
	} {
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		var code []string
		for _, line := range strings.Split(string(b), "\n") {
			if trimmed := strings.TrimSpace(line); !strings.HasPrefix(trimmed, "#") {
				code = append(code, trimmed)
			}
		}
		all := strings.Join(code, "\n")
		if !strings.Contains(all, bundle) {
			t.Errorf("%s does not build with %q", name, bundle)
		}
		if m := checked.FindString(all); m != "" {
			t.Errorf("%s builds with the type check or checks types (%q)", name, m)
		}
	}
}
