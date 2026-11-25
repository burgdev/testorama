package main

// corpus.go — the named 50k-result generator corpus: synthetic failures
// derived from the frozen normalizer fixtures' shapes
// (internal/triage/testdata/fingerprints.json — the group inputs as
// seeds, the fixtures' own noise styles as the variation operators).
// Deterministic for the recorded seed, so every arm and every rerun
// processes the identical corpus.

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
)

// fixtureGroup mirrors one group of the frozen fixtures.
type fixtureGroup struct {
	Name      string         `json:"name"`
	Lang      string         `json:"lang"`
	StableKey string         `json:"stable_key"`
	Status    string         `json:"status"`
	Inputs    []fixtureInput `json:"inputs"`
}

type fixtureInput struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

type fixturesFile struct {
	Groups []fixtureGroup `json:"groups"`
}

// corpusResult is the failure projection the host passes to the
// script's key() — one JSON string per result (strings in/out).
type corpusResult struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	Trace      string `json:"trace"`
	DurationMs int    `json:"durationMs"`
}

const corpusSeed = 20261125

var projectRoots = []string{"/repo", "/build/agent-7", "/home/ci/workspace", "/srv/jenkins-42"}
var vendorFrames = []string{
	"    at Object.run (/repo/node_modules/playwright/index.js:%d)",
	"    at async run (/other/project/node_modules/@playwright/test/lib/runTest.js:%d)",
	"  File \"/usr/lib/python3.11/site-packages/_pytest/runner.py\", line %d, in run",
	"  File \"/venv/lib/python3.11/site-packages/pluggy/_callers.py\", line %d",
	"    at java.base/java.util.ArrayList.forEach(ArrayList.java:%d)",
	"    at org.junit.platform.commons.util.ReflectionUtils.invokeMethod(ReflectionUtils.java:%d)",
	"    at sun.reflect.DelegatingMethodAccessorImpl.invoke(DelegatingMethodAccessorImpl.java:%d)",
	"    at kotlin.jvm.internal.Intrinsics.assert(Intrinsics.java:%d)",
	"\t/home/gouser/go/pkg/mod/github.com/stretchr/testify@v1.9.0/assert/assertions.go:%d",
	"\t/usr/local/go/src/testing/testing.go:%d",
	"  at scala.collection.immutable.List.foreach(List.scala:%d)",
	"  4: core::panicking::panic_fmt\n             at ./src/rust/panic.rs:%d:9",
	"   at Microsoft.NETCore.App/Console.WriteLine(Console.cs:%d)",
	"   at Dart.runBinary (dart:core/runtime/lib/integers.dart:%d)",
}

var errorTypes = []string{"AssertionError", "ConnectionError", "TimeoutError", "RuntimeException", "PanicError", "NUnit.AssertionException"}

// findFixtures locates the frozen fixtures by walking up from the
// working directory (the bench runs from internal/script/bench via
// the just recipe; repo-root invocations work too).
func findFixtures() (string, error) {
	for dir, err := os.Getwd(); err == nil; dir = filepath.Dir(dir) {
		p := filepath.Join(dir, "internal", "triage", "testdata", "fingerprints.json")
		if _, serr := os.Stat(p); serr == nil {
			return p, nil
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	return "", fmt.Errorf("fixtures not found: walk up from %s for internal/triage/testdata/fingerprints.json", mustCwd())
}

func mustCwd() string {
	wd, _ := os.Getwd()
	return wd
}

// generateCorpus synthesizes n failure JSONs from the fixtures'
// shapes. ~1% heavy results (long traces toward the 16KB input cap)
// keep the p99 tail honest.
func generateCorpus(n int) ([]string, []fixtureGroup, error) {
	fxPath, err := findFixtures()
	if err != nil {
		return nil, nil, err
	}
	raw, err := os.ReadFile(fxPath)
	if err != nil {
		return nil, nil, err
	}
	var fx fixturesFile
	if err := json.Unmarshal(raw, &fx); err != nil {
		return nil, nil, fmt.Errorf("fixtures %s: %w", fxPath, err)
	}
	groups := fx.Groups
	if len(groups) == 0 {
		return nil, nil, fmt.Errorf("fixtures %s: no groups", fxPath)
	}

	rng := rand.New(rand.NewSource(corpusSeed))
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		g := groups[i%len(groups)]
		in := g.Inputs[rng.Intn(len(g.Inputs))]
		heavy := i%128 == 0 // the ~1% tail
		msg := mutateMessage(rng, in.Message, heavy)
		trace := mutateTrace(rng, in.Trace, heavy)
		res := corpusResult{
			Name:       fmt.Sprintf("%s-v%d", g.StableKey, i/len(groups)%97),
			Status:     g.Status,
			Message:    msg,
			Trace:      trace,
			DurationMs: 5 + rng.Intn(30000),
		}
		b, err := json.Marshal(res)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, string(b))
	}
	return out, groups, nil
}

// mutateMessage applies the fixtures' own noise styles: fresh
// numbers, uuids, timestamps, hex, durations, quote flips, retry
// lines.
func mutateMessage(rng *rand.Rand, msg string, heavy bool) string {
	msg = varyNumbers(rng, msg)
	msg = varyUUIDs(rng, msg)
	msg = varyTimestamps(rng, msg)
	msg = varyHex(rng, msg)
	if rng.Intn(4) == 0 {
		msg += fmt.Sprintf("\nretry %d of %d after %dms", 1+rng.Intn(3), 5, 300+rng.Intn(9000))
	}
	if heavy {
		msg += fmt.Sprintf("\nadditional context: session %s attempt %d token %s", randHex(rng, 24), rng.Intn(9999), randHex(rng, 32))
	}
	return msg
}

// mutateTrace varies line numbers, project roots, vendor spellings
// and interleaves third-party frames (only DefaultExclude dropping
// can hold the key steady — same as the fixtures' own design).
func mutateTrace(rng *rand.Rand, trace string, heavy bool) string {
	root := projectRoots[rng.Intn(len(projectRoots))]
	trace = varyLineNumbers(rng, trace)
	trace = varyNumbers(rng, trace)
	trace = varyHex(rng, trace)
	trace = varyProjectRoots(trace, root)
	n := 1 + rng.Intn(2)
	for i := 0; i < n; i++ {
		vf := vendorFrames[rng.Intn(len(vendorFrames))]
		trace += "\n" + fmt.Sprintf(vf, 100+rng.Intn(51234))
	}
	if heavy {
		for len(trace) < 12000 {
			vf := vendorFrames[rng.Intn(len(vendorFrames))]
			trace += "\n" + fmt.Sprintf(vf, 100+rng.Intn(51234))
			trace += "\n    at Project.work (" + root + "/src/main.go:" + fmt.Sprint(100+rng.Intn(4000)) + ")"
		}
	}
	return trace
}

func varyNumbers(rng *rand.Rand, s string) string {
	out := make([]byte, 0, len(s))
	i := 0
	for i < len(s) {
		c := s[i]
		if c >= '0' && c <= '9' {
			j := i
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			width := j - i
			v := rng.Intn(1 << uint(min(width*3, 30)))
			out = append(out, []byte(fmt.Sprintf("%0*d", width, v))...)
			i = j
		} else {
			out = append(out, c)
			i++
		}
	}
	return string(out)
}

func varyUUIDs(rng *rand.Rand, s string) string {
	out := []byte(s)
	i := 0
	for i+36 <= len(out) {
		if isUUIDAt(out, i) {
			copy(out[i:i+36], randUUID(rng))
			i += 36
		} else {
			i++
		}
	}
	return string(out)
}

func isUUIDAt(b []byte, i int) bool {
	for k, c := range b[i : i+36] {
		switch k {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}

func randUUID(rng *rand.Rand) []byte {
	hex := "0123456789abcdef"
	u := make([]byte, 36)
	for k := range u {
		switch k {
		case 8, 13, 18, 23:
			u[k] = '-'
		default:
			u[k] = hex[rng.Intn(16)]
		}
	}
	return u
}

func varyTimestamps(rng *rand.Rand, s string) string {
	out := []byte(s)
	// epoch-ms style (13 digits starting 1[6-9])
	for i := 0; i+13 <= len(out); i++ {
		if out[i] == '1' && out[i+1] >= '6' && out[i+1] <= '9' && allDigits(out[i:i+13]) {
			copy(out[i:i+13], []byte(fmt.Sprintf("%013d", 1700000000000+rng.Int63n(999999999999))))
			i += 12
		}
	}
	return string(out)
}

func varyHex(rng *rand.Rand, s string) string {
	out := []byte(s)
	i := 0
	for i+16 <= len(out) {
		j := i
		for j < len(out) && isHexByte(out[j]) {
			j++
		}
		if j-i >= 16 { // long bare hex runs: hashes, ids
			copy(out[i:j], randHex(rng, j-i))
		}
		if j > i {
			i = j
		} else {
			i++
		}
	}
	return string(out)
}

func randHex(rng *rand.Rand, n int) []byte {
	const hex = "0123456789abcdef"
	b := make([]byte, n)
	for k := range b {
		b[k] = hex[rng.Intn(16)]
	}
	return b
}

func isHexByte(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')
}

func varyLineNumbers(rng *rand.Rand, s string) string {
	// ".go:123", ".py:456", ".js:78" tails: keep the shape, roll the number
	out := []byte(s)
	for i := 0; i < len(out); i++ {
		if out[i] == ':' && i > 0 && isAlnum(out[i-1]) {
			j := i + 1
			for j < len(out) && out[j] >= '0' && out[j] <= '9' {
				j++
			}
			if j > i+1 {
				width := j - i - 1
				v := rng.Intn(1 << uint(min(width*3, 30)))
				copy(out[i+1:j], []byte(fmt.Sprintf("%0*d", width, v)))
				i = j
			}
		}
	}
	return string(out)
}

func varyProjectRoots(s, root string) string {
	reps := []struct{ from, to string }{
		{"/repo", root}, {"/other/project", root}, {"/home/ci/workspace", root},
	}
	for _, r := range reps {
		s = replaceAll(s, r.from, r.to)
	}
	return s
}

func replaceAll(s, from, to string) string {
	out := ""
	for {
		i := indexOf(s, from)
		if i < 0 {
			return out + s
		}
		out += s[:i] + to
		s = s[i+len(from):]
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func allDigits(b []byte) bool {
	for _, c := range b {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func isAlnum(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.'
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
