// trace.go — deterministic, realistic go-style failure traces. The
// failed/broken shapes our fingerprint pipeline eats: goroutine headers,
// project frames under /home/ci/testorama (the signature backbone),
// module-cache vendored frames (excluded from signatures), testing/
// runtime tails (excluded), repeated raise chains (a helper re-raises
// the same error up the stack), and varied depths. Nothing here is
// lorem ipsum — every frame has package, file, line and pc offset.
package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// traceKind picks the failure family's trace shape.
type traceKind int

const (
	traceAssertion traceKind = iota // testify-style failed assertion
	tracePanic                      // runtime panic (nil deref, index, interface)
	traceSetup                      // setup/boot cascade (broken)
)

const (
	ciRoot   = "/home/ci/testorama"
	modCache = "/home/ci/go/pkg/mod"
	goRoot   = "/usr/local/go/src"
	repoPkg  = "github.com/burgdev/testorama"
)

// vendoredFrame is a third-party frame rendered from the module cache.
type vendoredFrame struct {
	mod  string // module path without version
	fn   string // rendered function
	file string // file path under the module root
}

// vendored frames the fixture stacks between project frames — real
// dependency shapes (browser automation, assertions, containers).
var vendoredFrames = []vendoredFrame{
	{mod: "github.com/playwright/playwright-go", fn: "(*Page).Click", file: "page.go"},
	{mod: "github.com/playwright/playwright-go", fn: "(*FrameLocator).Locator", file: "frameloader.go"},
	{mod: "github.com/stretchr/testify/assert", fn: "Equal", file: "assertions.go"},
	{mod: "github.com/stretchr/testify/require", fn: "NoError", file: "require.go"},
	{mod: "github.com/testcontainers/testcontainers-go", fn: "(*DockerContainer).Start", file: "docker.go"},
	{mod: "github.com/jackc/pgx/v5", fn: "(*Conn).Query", file: "conn.go"},
}

// jitterKind selects the per-run drift. THE JITTER RULE (spec):
// numeric jitter is allowed anywhere (the normalizer erases numbers);
// structural jitter only BETWEEN the top-3 and bottom-3 surviving
// frames — never the anchor frames the fingerprint keys on.
type jitterKind int

const (
	jitterNumeric jitterKind = iota
	jitterStructural
)

type traceJitter struct {
	kind  jitterKind
	frame int // numeric: which rendered frame line; structural: swap position
	delta int // numeric only: ± small
}

// buildTrace renders one trace. msg is the failure message; suitePkg and
// testName anchor the project frames; every number (goroutine id, pc
// offsets, addresses, lines) is drawn from the seeded rng — which for
// series fixtures is a per-case identity rng, so the trace is stable
// run-over-run, with jitter applied from the per-run rng afterwards.
func buildTrace(rng *rand.Rand, kind traceKind, msg, suitePkg, testName string, jit *traceJitter) string {
	t := &traceCtx{rng: rng, jit: jit}
	var b strings.Builder
	gid := 1 + rng.IntN(2048)
	switch kind {
	case traceAssertion:
		buildAssertionTrace(t, &b, msg, suitePkg, testName)
	case tracePanic:
		fmt.Fprintf(&b, "panic: %s\n", msg)
		if strings.Contains(msg, "nil pointer") {
			fmt.Fprintf(&b, "[signal SIGSEGV: segmentation violation code=0x1 addr=0x%d pc=0x%x]\n",
				rng.IntN(0x98)+0x20, 0xc0004a00+rng.IntN(0xffff))
		}
		fmt.Fprintf(&b, "\ngoroutine %d [running]:\n", gid)
		buildPanicFrames(t, &b, suitePkg, testName)
	case traceSetup:
		fmt.Fprintf(&b, "panic: %s\n", msg)
		fmt.Fprintf(&b, "\ngoroutine %d [running]:\n", gid)
		buildSetupFrames(t, &b, suitePkg)
	}
	return b.String()
}

// traceCtx threads the jitter through the frame renderers.
type traceCtx struct {
	rng  *rand.Rand
	jit  *traceJitter
	line int // rendered frame-line counter
}

// buildAssertionTrace renders the testify shape: Error/Trace/Test keys,
// the trace a raise chain (helper re-raising the same assertion — the
// same file appearing twice with advancing lines).
func buildAssertionTrace(t *traceCtx, b *strings.Builder, msg, suitePkg, testName string) {
	rng := t.rng
	line := 120 + rng.IntN(380)
	helperLine := 40 + rng.IntN(160)
	// FRAMES FIRST (the testify order): the Error Trace block anchors
	// the fingerprint on the raise-chain frames, not on the message —
	// message-first would key every assertion on its message.
	fmt.Fprintf(b, "Error Trace:\n")
	t.traceLine(b, fmt.Sprintf("\t%s/internal/%s/scenario_test.go:%d", ciRoot, suitePkg, line))
	t.traceLine(b, fmt.Sprintf("\t%s/internal/%s/helpers_test.go:%d", ciRoot, suitePkg, helperLine))
	t.traceLine(b, fmt.Sprintf("\t%s/internal/harness/assertions.go:%d", ciRoot, 60+rng.IntN(200)))
	// The repeated raise: the same case file re-raised one frame up.
	t.traceLine(b, fmt.Sprintf("\t%s/internal/%s/scenario_test.go:%d", ciRoot, suitePkg, line-rng.IntN(3)-1))
	fmt.Fprintf(b, "Error:       %s\n", msg)
	fmt.Fprintf(b, "    expected: a value equal to the fixture golden\n")
	fmt.Fprintf(b, "    actual  : divergent (see diff attachment)\n")
	fmt.Fprintf(b, "Test:        %s\n", testName)
	fmt.Fprintf(b, "Time:        2026-11-21T%02d:%02d:%02d+01:00\n",
		9+rng.IntN(9), rng.IntN(60), rng.IntN(60))
}

// traceLine writes one trace line, applying the numeric jitter when
// this is the chosen frame: ONLY the first :<digits> run shifts — the
// pc-offset tail (" +0x1c8") and everything after the number survive,
// so the normalizer's view of the frame keeps its exact shape (the
// fingerprint holds, the bytes drift).
func (t *traceCtx) traceLine(b *strings.Builder, line string) {
	if t.jit != nil && t.jit.frame == t.line {
		line = nudgeLineNumber(line, t.jit.delta)
	}
	t.line++
	fmt.Fprintln(b, line)
}

// nudgeLineNumber adds delta to the line number of the first
// ":<digits>" run, rewriting ONLY the digits in place.
func nudgeLineNumber(line string, delta int) string {
	start := -1
	for i := 0; i < len(line); i++ {
		if line[i] == ':' && i+1 < len(line) && isDigit(line[i+1]) {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return line
	}
	end := start
	for end < len(line) && isDigit(line[end]) {
		end++
	}
	if n := atoi(line[start:end]) + delta; n >= 0 {
		return line[:start] + itoa(n) + line[end:]
	}
	return line
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// frame renders one goroutine stack frame pair (jitter-aware: the
// frame's file:line gets the nudge when it is the chosen one).
func (t *traceCtx) frame(b *strings.Builder, fn, path string, line, phase int) {
	t.traceLine(b, fmt.Sprintf("%s\n\t%s:%d +0x%x", fn, path, line, phase))
}

// runtimeTail frames: the excluded tail every real goroutine trace
// ends with (the fingerprint normalizer drops these — that is the point
// of shipping them).
func (t *traceCtx) recRuntimeTail(testName string) []frameRec {
	return []frameRec{
		{
			fn:   fmt.Sprintf("testing.tRunner(0xc000%x, 0x%x)", 0x123000+t.rng.IntN(0xfff), 0x5f3a20+t.rng.IntN(0xfff)),
			path: goRoot + "/testing/testing.go", line: 1690 + t.rng.IntN(20), phase: 0xcf,
		},
		{fn: "runtime.goexit()", path: goRoot + "/runtime/asm_amd64.s", line: 1650 + t.rng.IntN(40), phase: 0x1},
	}
}

func (t *traceCtx) recProjFrame(pkg, fn, file string, line int) frameRec {
	rng := t.rng
	args := "0xc0001e2b40"
	if rng.IntN(3) > 0 {
		args = fmt.Sprintf("0xc000%x, 0x%x", 0x1e2000+rng.IntN(0xffff), 0x5f3000+rng.IntN(0xffff))
	}
	return frameRec{
		fn:   fmt.Sprintf("%s/internal/%s.%s(%s)", repoPkg, pkg, fn, args),
		path: ciRoot + "/internal/" + pkg + "/" + file,
		line: line, phase: 0x40 + rng.IntN(0x1d0),
	}
}

func (t *traceCtx) recVendFrame(v vendoredFrame) frameRec {
	rng := t.rng
	ver := fmt.Sprintf("v0.%d.0", 4200+rng.IntN(800))
	return frameRec{
		fn:   fmt.Sprintf("%s@%s.%s", v.mod, ver, v.fn),
		path: fmt.Sprintf("%s/%s@%s/%s", modCache, v.mod, ver, v.file),
		line: 100 + rng.IntN(900), phase: 0x1f + rng.IntN(0x1c0),
	}
}

// frameRec is one collected stack frame before rendering.
type frameRec struct {
	fn, path string
	line     int
	phase    int
}

// surviving reports whether the frame SURVIVES the fingerprint
// normalizer: module-cache (vendored) and toolchain-tail frames are
// excluded from signatures, so they are neither anchors nor jitter
// candidates.
func (f frameRec) surviving() bool {
	return !strings.HasPrefix(f.path, modCache) && !strings.HasPrefix(f.path, goRoot)
}

// buildPanicFrames: case frame → vendored → harness frames → repeat
// raise → runtime tail. Depth varies 5-12 frames. Frames are COLLECTED
// first so structural jitter can swap adjacent MIDDLE frames (strictly
// between the top-3 and bottom-3 surviving anchors), then rendered.
func buildPanicFrames(t *traceCtx, b *strings.Builder, suitePkg, testName string) {
	rng := t.rng
	depth := 5 + rng.IntN(7)
	var frames []frameRec
	mk := func() frameRec {
		switch {
		case len(frames) == 0: // the failing case itself
			return t.recProjFrame(suitePkg, "(*Scenario)."+testName, snake(suitePkg)+"_test.go", 90+rng.IntN(300))
		case rng.IntN(3) == 0:
			return t.recVendFrame(vendoredFrames[rng.IntN(len(vendoredFrames))])
		default:
			return t.recProjFrame("harness", pickHarnessFn(rng), pickHarnessFile(rng), 40+rng.IntN(400))
		}
	}
	for i := 0; i < depth; i++ {
		frames = append(frames, mk())
	}
	// The raise chain: the same harness frame re-raised one line later.
	line := 80 + rng.IntN(300)
	frames = append(frames, t.recProjFrame("harness", "(*Suite).RunStep", "suite.go", line))
	frames = append(frames, t.recProjFrame("harness", "(*Suite).RunStep", "suite.go", line+1+rng.IntN(3)))
	frames = append(frames, t.recRuntimeTail(testName)...)
	// Structural jitter: swap two ADJACENT frames strictly INSIDE the
	// middle band of SURVIVING frames. Vendored (module-cache) and
	// toolchain-tail frames normalize away — the anchor windows count
	// surviving lines, not list positions — so the band is built over
	// survivors only, leaving the top-3 and bottom-3 anchors untouched
	// (a swap inside an anchor window would drift the fingerprint).
	if t.jit != nil && t.jit.kind == jitterStructural {
		var survivors []int
		for i, f := range frames {
			if f.surviving() {
				survivors = append(survivors, i)
			}
		}
		// Need 3 top + 3 bottom anchors plus at least one swappable
		// adjacent pair between them.
		if len(survivors) >= 8 {
			band := survivors[3 : len(survivors)-3]
			var pairs []int
			for k := 0; k+1 < len(band); k++ {
				if band[k+1] == band[k]+1 {
					pairs = append(pairs, band[k])
				}
			}
			if len(pairs) > 0 {
				pos := pairs[t.jit.frame%len(pairs)]
				frames[pos], frames[pos+1] = frames[pos+1], frames[pos]
			}
		}
	}
	for _, f := range frames {
		t.frame(b, f.fn, f.path, f.line, f.phase)
	}
}

// buildSetupFrames: the boot cascade — harness boot panics through the
// container/ Dial layer, the panic builtin in the middle, then the
// runner frames.
func buildSetupFrames(t *traceCtx, b *strings.Builder, suitePkg string) {
	frames := []frameRec{
		t.recProjFrame("harness", "(*Harness).Boot.func1", "boot.go", 60+t.rng.IntN(120)),
		{
			fn:   fmt.Sprintf("panic({0x%x, 0x%x})", 0x5f3000+t.rng.IntN(0xffff), 0xc0001000+t.rng.IntN(0xffff)),
			path: goRoot + "/runtime/panic.go", line: 770, phase: 0x132,
		},
		t.recProjFrame("harness", "(*Harness).Boot", "boot.go", 88+t.rng.IntN(60)),
		t.recVendFrame(vendoredFrames[4]), // testcontainers
		t.recProjFrame(suitePkg, "TestMain", "main_test.go", 30+t.rng.IntN(60)),
	}
	frames = append(frames, t.recRuntimeTail("TestMain")...)
	for _, f := range frames {
		t.frame(b, f.fn, f.path, f.line, f.phase)
	}
}

var harnessFns = []string{
	"(*Runner).Dispatch", "WaitFor", "(*Fixture).Load", "AssertGolden",
	"(*Shard).Lease", "CaptureTraffic", "DrainQueue", "RetryStep",
}
var harnessFiles = []string{"runner.go", "wait.go", "fixture.go", "golden.go", "shard.go", "traffic.go", "queue.go", "retry.go"}

func pickHarnessFn(rng *rand.Rand) string   { return harnessFns[rng.IntN(len(harnessFns))] }
func pickHarnessFile(rng *rand.Rand) string { return harnessFiles[rng.IntN(len(harnessFiles))] }

// atoi/itoa: tiny helpers so the jitter's line nudge stays allocation
// light (strconv would be fine; these avoid the import for two calls).
func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func itoa(n int) string { return fmt.Sprintf("%d", n) }
