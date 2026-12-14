package triage

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The normalizer's own fixture suite (spec 12: "This is the knob that
// decides auto-match quality — it owns a config surface and its own test
// fixtures"). testdata/fingerprints.json carries multi-language failure
// signatures; these tests pin the conservative contract: same root cause
// under noise → same fingerprint; different root cause / case / status →
// different fingerprint (over-split beats over-merge).
type fpInput struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

type fpGroup struct {
	Name      string    `json:"name"`
	Lang      string    `json:"lang"`
	StableKey string    `json:"stable_key"`
	Status    string    `json:"status"`
	Inputs    []fpInput `json:"inputs"`
}

type fpDistinct struct {
	Comment    string  `json:"comment"`
	StableKey  string  `json:"stable_key"`
	StableKeyB string  `json:"stable_key_b"`
	Status     string  `json:"status"`
	StatusB    string  `json:"status_b"`
	A          fpInput `json:"a"`
	B          fpInput `json:"b"`
}

type fpConfigCase struct {
	Comment      string   `json:"comment"`
	TraceLines   int      `json:"trace_lines"`
	MessageLines int      `json:"message_lines"`
	Exclude      []string `json:"exclude"`
	StableKey    string   `json:"stable_key"`
	Status       string   `json:"status"`
	A            fpInput  `json:"a"`
	B            fpInput  `json:"b"`
	Match        bool     `json:"match"`
}

type fpFixtures struct {
	Groups        []fpGroup      `json:"groups"`
	DistinctPairs []fpDistinct   `json:"distinct_pairs"`
	CasePairs     []fpDistinct   `json:"case_pairs"`
	ConfigCases   []fpConfigCase `json:"config_cases"`
}

func loadFixtures(t *testing.T) fpFixtures {
	t.Helper()
	raw, err := os.ReadFile("testdata/fingerprints.json")
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}
	var f fpFixtures
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("parse fixtures: %v", err)
	}
	return f
}

func TestFingerprintSameGroupSameHash(t *testing.T) {
	f := loadFixtures(t)
	if len(f.Groups) < 6 {
		t.Fatalf("fixture suite shrank: %d groups (want the multi-language set)", len(f.Groups))
	}
	cfg := DefaultSettings().Fingerprint
	for _, g := range f.Groups {
		want := Fingerprint(cfg, g.StableKey, g.Status, g.Inputs[0].Message, g.Inputs[0].Trace)
		if want == "" {
			t.Fatalf("%s: empty fingerprint", g.Name)
		}
		for i, in := range g.Inputs[1:] {
			got := Fingerprint(cfg, g.StableKey, g.Status, in.Message, in.Trace)
			if got != want {
				t.Errorf("%s [%s]: input %d produced %s, want %s\n  message: %q\n  trace:\n%s",
					g.Name, g.Lang, i+1, got, want, in.Message, in.Trace)
			}
		}
	}
}

func TestFingerprintDistinctPairsDiffer(t *testing.T) {
	f := loadFixtures(t)
	cfg := DefaultSettings().Fingerprint
	for _, d := range f.DistinctPairs {
		keyB, statusB := d.StableKeyB, d.StatusB
		if keyB == "" {
			keyB = d.StableKey
		}
		if statusB == "" {
			statusB = d.Status
		}
		a := Fingerprint(cfg, d.StableKey, d.Status, d.A.Message, d.A.Trace)
		b := Fingerprint(cfg, keyB, statusB, d.B.Message, d.B.Trace)
		if a == b {
			t.Errorf("%s: fingerprints identical (%s) but the pair must split", d.Comment, a)
		}
	}
}

// TestFingerprintCaseScoping pins ruling 1 (add-triage-fingerprint-
// scope): the case stable key LEAVES the hash by default (the owner:
// "Do not use test cases in the fingerprint") — the same failure
// shape across cases is ONE defect — and the case_scoped knob restores
// the historical per-case split for deployments that want it. The two
// formulas' hashes are disjoint (v1/v2 domain tags), so a flip can
// never collide rows across formulas.
func TestFingerprintCaseScoping(t *testing.T) {
	f := loadFixtures(t)
	if len(f.CasePairs) == 0 {
		t.Fatal("fixture suite lost its case_pairs (the case-scoping law needs them)")
	}
	def := DefaultSettings().Fingerprint
	scoped := def
	scoped.CaseScoped = true
	for _, d := range f.CasePairs {
		keyB := d.StableKeyB
		if keyB == "" {
			keyB = d.StableKey + "-other"
		}
		a, b := Fingerprint(def, d.StableKey, d.Status, d.A.Message, d.A.Trace),
			Fingerprint(def, keyB, d.Status, d.B.Message, d.B.Trace)
		if a != b {
			t.Errorf("%s: unscoped default split the pair (%s vs %s) but the stable key must not enter the hash", d.Comment, a, b)
		}
		sa, sb := Fingerprint(scoped, d.StableKey, d.Status, d.A.Message, d.A.Trace),
			Fingerprint(scoped, keyB, d.Status, d.B.Message, d.B.Trace)
		if sa == sb {
			t.Errorf("%s: case_scoped=true merged the pair (%s) but the historical law is one defect per case+signature", d.Comment, sa)
		}
		if sa == a || sb == b {
			t.Errorf("%s: scoped and unscoped hashes overlap — the domain tags must keep the formulas disjoint", d.Comment)
		}
	}
}

func TestFingerprintConfigKnobs(t *testing.T) {
	f := loadFixtures(t)
	for _, c := range f.ConfigCases {
		cfg := FingerprintConfig{TraceLines: c.TraceLines, MessageLines: c.MessageLines}
		if len(c.Exclude) > 0 {
			var pats []*regexp.Regexp
			for _, p := range c.Exclude {
				re, err := regexp.Compile(p)
				if err != nil {
					t.Fatalf("%s: bad exclude pattern %q: %v", c.Comment, p, err)
				}
				pats = append(pats, re)
			}
			cfg.Exclude = pats
		}
		a := Fingerprint(cfg, c.StableKey, c.Status, c.A.Message, c.A.Trace)
		b := Fingerprint(cfg, c.StableKey, c.Status, c.B.Message, c.B.Trace)
		if (a == b) != c.Match {
			t.Errorf("%s: match=%v want %v (a=%s b=%s)", c.Comment, a == b, c.Match, a, b)
		}
	}
}

func TestSignatureDedupesRepeatedFrames(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	trace := "at own.A (a.ts:1)\nat own.A (a.ts:1)\nat own.A (a.ts:1)\nat own.B (b.ts:2)\nat own.C (c.ts:3)\nat own.D (d.ts:4)\nat own.E (e.ts:5)"
	sig := Signature(cfg, "failed", "boom", trace)
	// status + message + first N distinct frames — repetition never burns the budget
	if len(sig) != 2+cfg.lines() {
		t.Fatalf("signature length %d, want %d (%v)", len(sig), 2+cfg.lines(), sig)
	}
	last := sig[len(sig)-1]
	if !strings.Contains(last, "own.c") {
		t.Fatalf("third distinct frame should cap the signature, got %q", last)
	}
}

func TestSignatureEmptyTraceAndMessage(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	sig := Signature(cfg, "failed", "", "\n\n  \n")
	if len(sig) != 2 || sig[0] != "failed" || sig[1] != "" {
		t.Fatalf("empty-input signature = %v", sig)
	}
	a := Fingerprint(cfg, "k", "failed", "", "")
	b := Fingerprint(cfg, "k", "failed", "", "")
	if a != b || a == "" {
		t.Fatalf("empty-input fingerprint unstable: %q vs %q", a, b)
	}
}

func TestDefaultExcludeDropsVendorFrames(t *testing.T) {
	for _, line := range []string{
		"at Object.run (/repo/node_modules/playwright/index.js:881)",
		"File \"/usr/lib/python3.11/site-packages/requests/sessions.py\", line 701",
		"at java.base/jdk.internal.reflect.DirectMethodHandleAccessor.invoke(X.java:103)",
		"goroutine 42 [running]:",
	} {
		if !isExcluded(DefaultSettings().Fingerprint, line) {
			t.Errorf("default exclude missed vendor frame: %q", line)
		}
	}
	for _, line := range []string{
		"at ShopTests.checkout (shop.spec.ts:42)",
		"at com.acme.shop.CartTest.checkoutTotal(CartTest.java:88)",
		"testorama/shop.TestPay(0xc0000a6010)",
	} {
		if isExcluded(DefaultSettings().Fingerprint, line) {
			t.Errorf("default exclude dropped a project frame: %q", line)
		}
	}
}

// TestDefaultExcludeFamilyTable pins every shipped vendor-frame family:
// each drop line must be excluded, each survive line must stay in the
// signature. The survive rows are the conservative contract — a pattern
// that catches them false-merges project defects.
func TestDefaultExcludeFamilyTable(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	for _, tc := range []struct {
		family string
		line   string
		drop   bool
	}{
		// Rust: cargo registry cache, /rustc/ sysroot mirror, and
		// std/core/alloc crate roots at frame start.
		{"rust", "   0: std::panicking::begin_panic_handler", true},
		{"rust", "std::backtrace::Backtrace::create", true},
		{"rust", "   1: core::ops::function::FnOnce::call_once", true},
		{"rust", "   2: alloc::vec::Vec<T>::push", true},
		{"rust", "             at /rustc/90c541806f23a127c39d2750b24afeff0daafa65/library/std/src/panicking.rs:652:5", true},
		{"rust", "             at /home/runner/.cargo/registry/src/index.crates.io-6f17d22bba15001f/tokio-1.38.0/src/runtime/park.rs:167", true},
		{"rust", "   0: serial::worker::poll", false},
		{"rust", "myapp::core::engine::run at src/main.rs:12", false}, // mid-path ::core:: is a project namespace — that is why the pattern is anchored
		{"rust", "core_storage::index::rebuild", false},
		{"rust", "   1: <alloc::string::String as core::fmt::Display>::fmt", false}, // kept: over-split-safe

		// Swift/ObjC: Xcode toolchain, Apple system dylibs, XCTest.
		{"swift", "frame #1: 0x0000000104092000 XCTestCore`-[XCTestCase invokeTest] + 0", true},
		{"swift", "frame #2: 0x00000001023aa000 ShopTestsKit`specialized static XCTest.XCTAssertEqual<A, B>(_:_:_:file:line:) + 340", true},
		{"swift", "  31  libsystem_kernel.dylib    0x182f9a000 0x182f96000 + 16384 __pthread_kill", true},
		{"swift", "  8   CoreFoundation  0x180b2ab90 /Applications/Xcode.app/Contents/Developer/Platforms/MacOSX.platform/Developer/SDKs/MacOSX15.0.sdk/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", true},
		{"swift", "/Applications/Xcode.app/Contents/Developer/Toolchains/XcodeDefault.xctoolchain/usr/lib/swift/macosx/libswiftCore.dylib", true},
		{"swift", "/Library/Developer/CommandLineTools/usr/lib/clang/15.0.0/lib/darwin/libclang_rt.asan_osx_dynamic.dylib", true},
		{"swift", "frame #0: 0x0000000102d6f7b0 SearchTestsKit`SearchTests.testSearch() + 216 at /Users/dev/app/Tests/SearchTests.swift:55", false},
		{"swift", "  3   ShopPackageTests  0x0000000102d6f7b0 0x102d6a000 + 219616 specialized ShopTests.testSearch() (ShopTests.swift:55) in .build/debug/ShopPackageTests.xctest", false}, // SPM .build is the project's own artifact
		{"swift", "MyXCTestCaseTests`MyXCTestCaseTests.testFoo() + 216", false},

		// Dart/Flutter: SDK packages, dart: core libs, pub cache
		// (Unix + Windows spellings).
		{"dart", "#1      _runMain.<anonymous closure> (dart:ui/hooks.dart:301:11)", true},
		{"dart", "#4      _rootRun (dart:async/zone.dart:1398:13)", true},
		{"dart", "#2      expect (package:flutter_test/src/expect.dart:142:9)", true},
		{"dart", "package:flutter/src/widgets/framework.dart:2624:12", true},
		{"dart", "/home/runner/.pub-cache/hosted/pub.dev/http-1.2.0/lib/http.dart 42", true},
		{"dart", "C:\\Users\\runner\\AppData\\Local\\Pub\\Cache\\hosted\\pub.dev\\http-1.2.0\\lib\\http.dart", true},
		{"dart", "#0      ShopTests.checkout (package:shop/src/checkout_test.dart:42:9)", false}, // .dart:<digits> must not read as dart:
		{"dart", "#2      dartShop.checkout (package:dart_shop/src/shop.dart:9:2)", false},

		// Scala/JVM: anchored stdlib frames, scalatest, sbt caches.
		{"scala", "at scala.Predef$.assert(Predef.scala:277)", true},
		{"scala", "\tat scala.runtime.java8.JFunction0$mcV$sp.apply(JFunction0$mcV$sp.scala:12)", true},
		{"scala", "at org.scalatest.OutcomeOf$class.outcomeOf(OutcomeOf.scala:85)", true},
		{"scala", "[error] \tat sbt.TestFramework.suiteRunner(/home/ci/.sbt/boot/scala-2.13.12/xsbt/boot.loader.jar:unknown)", true},
		{"scala", "[error] \tat org.scalacheck.commands.Commands.property(/home/ci/.ivy2/cache/org.scalacheck/scalacheck_2.13/jars/scalacheck_2.13-1.17.0.jar:Commands.scala:81)", true},
		{"scala", "[error] \tat scala.xml.XML.load(/home/runner/.cache/coursier/v1/https/repo1.maven.org/maven2/org/scala-lang/scala-xml_2.13/2.2.0/scala-xml_2.13-2.2.0.jar:XML.scala:120)", true},
		{"scala", "at shop.scala.Utils.run(Utils.scala:31)", false}, // mid-path scala. survives — the anchor is deliberate
		{"scala", "at com.acme.scalatest_compat.Helper.run(Helper.scala:12)", false},
		{"scala", "at my.scala.runner.Main.run(Main.scala:5)", false},

		// .NET: xUnit (word-bounded), VSTest host, shared runtime, NuGet cache.
		{"dotnet", "   at Xunit.Sdk.ExceptionHelper.Rethrow(Exception exception)", true},
		{"dotnet", "   at Xunit.Sdk.TestInvoker`1.Run() in /_/src/xunit.core/Sdk/TestInvoker.cs:line 136", true},
		{"dotnet", "   at Xunit.Runner.VisualStudio.TestRunner.RunTests() in C:\\Users\\runner\\.nuget\\packages\\xunit.runner.visualstudio\\2.5.7\\build\\netcoreapp3.1\\xunit.runner.visualstudio.dotnetcore.testadapter.dll:line 0", true},
		{"dotnet", "   at Microsoft.VisualStudio.TestPlatform.CrossPlatEngine.Execution.TestRunExecutor.ExecuteTests()", true},
		{"dotnet", "   at System.Uri..ctor(String uriString) in /usr/share/dotnet/shared/Microsoft.NETCore.App/8.0.11/System.Private.Uri.dll:line 0", true},
		{"dotnet", "   at System.String.Split(Char separator) in C:\\Program Files\\dotnet\\shared\\Microsoft.NETCore.App\\8.0.11\\System.Private.CoreLib.dll:line 0", true},
		{"dotnet", "   at ShopTests.CartTests.CheckoutTotal() in /src/ShopTests/CartTests.cs:line 88", false},
		{"dotnet", "   at XunitShop.Tests.CartTests.Checkout() in /src/XunitShop/CartTests.cs:line 88", false}, // boundary: Xunit. without a following dot is project code
		{"dotnet", "   at MyCompany.NUnitHelper.AssertExt.Throw() in /src/NUnitHelper/AssertExt.cs:line 9", false},

		// Windows system locations: drive-anchored, both slash directions,
		// case-insensitive.
		{"windows", "        C:\\Program Files\\Go\\src\\runtime\\panic.go:770 +0x65", true},
		{"windows", "        C:/Program Files/Go/src/runtime/panic.go:770 +0x65", true},
		{"windows", "        c:\\WINDOWS\\system32\\KERNELBASE.dll + 0x12b7", true},
		{"windows", "  at Microsoft.Win32.RegistryKey.GetValue() in C:\\Windows\\Microsoft.NET\\Framework64\\v4.0.30319\\RegistryKey.cs:line 0", true},
		{"windows", "        C:\\src\\windows\\shop\\pay.go:27 +0x1f", false}, // project windows dir survives the drive anchor
		{"windows", "        D:\\code\\windows\\app\\main.go:27 +0x1f", false},

		// PHP/Composer: vendor trees in either slash direction, phar
		// wrappers built from a vendor install. A project's own .phar stays.
		{"php", "/var/www/html/vendor/phpunit/phpunit/src/Framework/Constraint/EqualTo.php:99", true},
		{"php", "phar:///var/www/html/vendor/bin/phpunit.phar/src/Framework/Assert.php:110", true},
		{"php", "C:\\xampp\\htdocs\\app\\vendor\\autoload.php:443", true},
		{"php", "/var/www/html/app/src/Shop/Checkout.php:42", false},
		{"php", "phar:///builds/app/shop.phar/src/Shop/Checkout.php:42", false},

		// Ruby: version-manager layouts only.
		{"ruby", "/opt/rbenv/versions/3.2.2/lib/ruby/gems/3.2.0/gems/rspec-core-3.12.2/lib/rspec/core/example.rb:262:in `instance_exec'", true},
		{"ruby", "/home/deploy/.rvm/rubies/ruby-3.2.2/lib/ruby/3.2.0/openssl/buffering.rb:74:in `read'", true},
		{"ruby", "/home/me/.asdf/installs/ruby/3.3.5/lib/ruby/gems/3.3.5/gems/rspec-core-3.13.0/lib/rspec/core/runner.rb:55:in `run'", true},
		{"ruby", "/var/www/app/gems/shop/lib/shop/client.rb:88:in `connect'", false}, // a project gems/ dir is first-party — bare gems/ stays out
		{"ruby", "/repo/vendor_gems/shop/lib/client.rb:9:in `connect'", false},

		// Go module cache (dependency cache, either slash direction), and
		// the toolchain SOURCE tails (fix-fingerprint-toolchain-tails):
		// go/src/{testing,runtime} path lines and the asm_*.s stubs are
		// stdlib-reserved — without them every Go panic's bottom window
		// was the same toolchain tail and distinct panics merged.
		{"go", "\t/home/runner/go/pkg/mod/github.com/stretchr/testify@v1.9.0/assert/assertions.go:1165 +0x1a3", true},
		{"go", "\tC:\\Users\\runner\\go\\pkg\\mod\\github.com\\stretchr\\testify@v1.9.0\\assert\\assertions.go:1165 +0x1a3", true},
		{"go", "\t/usr/local/go/src/testing/testing.go:1545 +0x23c", true},
		{"go", "\t/usr/local/go/src/runtime/panic.go:914 +0x21c", true},
		{"go", "\t/usr/local/go/src/runtime/asm_amd64.s:1695 +0x1", true},
		{"go", "\t/usr/local/go/src/internal/bytealg/asm_amd64.s:48 +0x1a", true}, // asm outside testing|runtime — the stub pattern's own row
		{"go", "        C:\\Go\\src\\testing\\testing.go:1615 +0x28", true},       // GOROOT outside Program Files
		{"go", "\t/home/dev/repo/internal/shop/pay.go:27 +0x1f", false},
		{"go", "\tC:\\src\\app\\main.go:12 +0x65", false},
		{"go", "\t/app/internal/testing/harness.go:12 +0x1f", false},             // project /testing/ dir — the survival pin
		{"go", "\t/app/runtime/worker.go:9 +0x22", false},                        // project /runtime/ dir likewise
		{"go", "\t/home/dev/go/src/github.com/acme/shop/pay.go:27 +0x1f", false}, // GOPATH checkout: go/src/<domain>/... is project code
		{"go", "\t/app/arch/asm_amd64.s:12 +0x1f", false},                        // project asm file — only toolchain go/src asm drops

		// Python system-python runner contexts (the pattern itself is
		// pinned in isolation below — the generic /usr/lib/ blanket
		// already drops these roots, which is why every row here is a
		// drop; the isolation test carries the conservative survivals).
		{"python", "File \"/usr/lib/python3.11/unittest/case.py\", line 342, in __call__", true},
		{"python", "File \"/usr/lib/python3/dist-packages/_pytest/main.py\", line 333, in wrap_session", true},
		{"python", "File \"/usr/lib/python3/dist-packages/click/core.py\", line 783, in invoke", true},
		{"python", "File \"/usr/local/lib/python3.12/site-packages/pluggy/_callers.py\", line 111, in _multicall", true},
		{"python", "File \"/repo/tests/unittest/helpers.py\", line 9, in run", false}, // project unittest-named dir outside system python survives

		// JVM module@version spellings: java.* module names are reserved,
		// so the @ form is as provably JDK as the slash form.
		{"jvm", "at java.base@9.0.4/java.lang.reflect.Method.invoke(Method.java:568)", true},
		{"jvm", "at java.base@21.0.8/java.lang.ClassLoader.loadClass(ClassLoader.java:659)", true},
		{"jvm", "at javabase.shop.Runner.run(Runner.java:9)", false}, // no dot-split java.base token

		// Rust libtest verification (fix-fingerprint-toolchain-tails):
		// the harness PATH tail rides the /rustc/<hash>/ sysroot mirror
		// and drops; libtest FUNCTION frames (test::...) deliberately
		// survive — the anchored std|core|alloc prefix would have to
		// claim the crate name `test`, which a project can own
		// (over-split stays the safe failure).
		{"rust", "             at /rustc/90c541806f23a127c39d2750b24afeff0daafa65/library/test/src/lib.rs:370:13", true},
		{"rust", "   5: test::run_test_inner", false},

		// Versioned-module FUNCTION prefixes (the vendor half-exclusion):
		// the @version discriminates vendored identifiers from project
		// ones — replace-directive checkouts and bundler aliases survive.
		{"vendor-prefix", "github.com/playwright-community/playwright-go@v0.46.0/page.(*Page).Click(0x1400011c2a0)", true},
		{"vendor-prefix", "github.com/stretchr/testify@v1.9.0/assert.(*Assertions).Equal(0xc0000123)", true},
		{"vendor-prefix", "at runTest (@vitest/runner@2.1.5/dist/chunks/runHooks.js:1:245)", true},
		{"vendor-prefix", "github.com/acme/shop.Checkout(0xc0000a6010)", false},       // local module, no @version
		{"vendor-prefix", "at Object.<anonymous> (@src/utils/helpers.ts:1:1)", false}, // bundler alias, scoped-looking but unversioned
	} {
		if got := isExcluded(cfg, tc.line); got != tc.drop {
			t.Errorf("%s: isExcluded(%q) = %v, want %v", tc.family, tc.line, got, tc.drop)
		}
	}
}

// TestSystemPythonRunnerContextInIsolation pins the python family's
// OWN edges (fix-fingerprint-toolchain-tails): in the full table the
// generic /usr/lib/ and /usr/local/lib/ blankets already drop every
// line under those roots — including the first-party dist-packages
// deployments this pattern must NOT match — so the runner-context
// conservativeness can only be proven against the pattern alone.
// If this test drifts from systemPythonRunnerContext, keep the two in
// sync deliberately: the const is the shipped default.
func TestSystemPythonRunnerContextInIsolation(t *testing.T) {
	re, err := regexp.Compile(systemPythonRunnerContext)
	if err != nil {
		t.Fatalf("systemPythonRunnerContext does not compile: %v", err)
	}
	for _, tc := range []struct {
		line string
		drop bool
	}{
		// runner segments as path segments under system python trees
		{`File "/usr/lib/python3.11/unittest/case.py", line 342, in __call__`, true},
		{`File "/usr/local/lib/python3.12/unittest/main.py", line 101, in run`, true},
		{`File "/usr/lib/python3/dist-packages/_pytest/main.py", line 333, in wrap_session`, true},
		{`File "/usr/lib/python3/dist-packages/pytest/__init__.py", line 5, in <module>`, true},
		{`File "/usr/lib/python3/dist-packages/pluggy/_callers.py", line 111, in _multicall`, true},
		{`File "/usr/lib/python3/dist-packages/click/core.py", line 783, in invoke`, true},
		// the conservative line: NOT the bare system-python tree
		{`File "/usr/lib/python3/dist-packages/myapp/pay.py", line 88, in checkout`, false}, // distro-deployed first-party code
		{`File "/usr/lib/python3.11/json/decoder.py", line 5, in decode`, false},            // stdlib non-runner stays (over-split-safe)
		{`File "/usr/lib/python3.11/os.py", line 680, in __fspath__`, false},
		{`File "/repo/tests/unittest/helpers.py", line 9, in run`, false}, // outside system python
		{`File "/app/src/myapp/click_helpers.py", line 3, in run`, false}, // click_helpers is not the click segment
	} {
		if got := re.MatchString(tc.line); got != tc.drop {
			t.Errorf("isolation: runner-context(%q) = %v, want %v", tc.line, got, tc.drop)
		}
	}
}

// goPanicTrace builds the canonical modern Go test-panic shape (Go
// >=1.21): the panic raised directly in the test function, then the
// testing.tRunner recovery chain and its toolchain SOURCE path lines.
// The project's own frames sit ABOVE the toolchain tail, so the
// bottom-anchored window is exactly the frames the exclusion table
// must get right.
func goPanicTrace(pkgFn, testPath string, gr int) string {
	return "panic: runtime error: invalid memory address or nil pointer dereference\n" +
		"[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x10f2f3a]\n" +
		"\n" +
		fmt.Sprintf("goroutine %d [running]:\n", gr) +
		fmt.Sprintf("%s(0xc0000a6010)\n", pkgFn) +
		fmt.Sprintf("\t%s:27 +0x1a3\n", testPath) +
		"testing.tRunner.func1.2()\n" +
		"\t/usr/local/go/src/testing/testing.go:1545 +0x23c\n" +
		"testing.tRunner.func1()\n" +
		"\t/usr/local/go/src/testing/testing.go:1498 +0x384\n" +
		"panic({0x105a9e6c0, 0x140000a4158})\n" +
		"\t/usr/local/go/src/runtime/panic.go:914 +0x21c\n" +
		"testing.tRunner(0xc0000a6010, 0x105b5cd08)\n" +
		"\t/usr/local/go/src/testing/testing.go:1682 +0x188\n" +
		"created by testing.tRunner in goroutine 7\n" +
		"\t/usr/local/go/src/testing/testing.go:1615 +0x28\n"
}

// TestGoToolchainTailsDoNotMergePanics is the panic-merge regression
// (fix-fingerprint-toolchain-tails): two distinct Go panics — same
// first message line, different raise sites — must be TWO defects
// under the bottom AND auto anchors (auto reads broken as bottom).
// Before the go/src toolchain tails dropped, the bottom-3 window of
// every such panic was [testing.go:<n> +<hex>, created by
// testing.tRunner in goroutine <n>, testing.go:<n> +<hex>] — an
// identical toolchain tail that merged all of them into one defect.
func TestGoToolchainTailsDoNotMergePanics(t *testing.T) {
	const msg = "panic: runtime error: invalid memory address or nil pointer dereference"
	a := goPanicTrace("myapp/shop.TestPay", "/app/shop/pay_test.go", 42)
	b := goPanicTrace("myapp/cart.TestCharge", "/app/cart/charge_test.go", 91)
	for _, anchor := range []string{"", AnchorBottom, AnchorAuto} {
		cfg := DefaultSettings().Fingerprint
		cfg.SignatureAnchor = anchor
		fa := Fingerprint(cfg, "sk-pay", "broken", msg, a)
		fb := Fingerprint(cfg, "sk-charge", "broken", msg, b)
		if fa == fb {
			t.Errorf("anchor %q: two distinct Go panics merged (%s) — the toolchain tail must not own the bottom window", anchor, fa)
		}
	}
	// The bottom window now reaches the project raise site: the first
	// frame of the window is the panicking test's own path line.
	cfg := DefaultSettings().Fingerprint
	cfg.SignatureAnchor = AnchorBottom
	sig := SignatureParts(cfg, "broken", msg, a)
	if len(sig.Trace) == 0 || !strings.Contains(sig.Trace[0], "/app/shop/pay_test.go:<n>") {
		t.Errorf("bottom window = %v, want it anchored on the project raise site /app/shop/pay_test.go", sig.Trace)
	}
	// Demonstrate the pre-fix class against the HISTORICAL Go families
	// alone (the subset of DefaultExclude that existed before the
	// toolchain tails): those two panics DID merge — if this leg ever
	// fails, the regression demo drifted and the test above no longer
	// proves what it claims.
	historical := FingerprintConfig{SignatureAnchor: AnchorBottom, Exclude: compileDefaults([]string{
		`goroutine \d+ \[`,
		`^testing\.`,
		`^runtime\.`,
		`[/\\]go[/\\]pkg[/\\]mod[/\\]`,
	})}
	oa := Fingerprint(historical, "sk-pay", "broken", msg, a)
	ob := Fingerprint(historical, "sk-charge", "broken", msg, b)
	if oa != ob {
		t.Errorf("historical subset: distinct panics split (%s vs %s) — the merge-reproduction drifted; recheck the demo", oa, ob)
	}
}

// TestVendorFunctionPrefixDropsWithItsPathLine pins the vendor
// half-exclusion closure (fix-fingerprint-toolchain-tails): a vendored
// frame arrives as TWO lines — its FUNCTION identifier and its module-
// cache PATH line. Both must drop; the project frames around them must
// survive. Before the versioned-module function prefixes, only the
// path line dropped and the function identifier burned a window slot.
func TestVendorFunctionPrefixDropsWithItsPathLine(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	trace := "github.com/playwright-community/playwright-go@v0.46.0/page.(*Page).Click(0x1400011c2a0)\n" +
		"\t/home/runner/go/pkg/mod/github.com/playwright-community/playwright-go@v0.46.0/page/page.go:123 +0x1a3\n" +
		"myapp/shop.TestCheckout(0xc0000a6010)\n" +
		"\t/app/shop/checkout_test.go:9 +0x1a3"
	frames := survivingFrames(cfg, trace)
	if len(frames) != 2 || !strings.Contains(frames[0], "myapp/shop.testcheckout") || !strings.Contains(frames[1], "/app/shop/checkout_test.go:<n>") {
		t.Fatalf("surviving frames = %v, want exactly the project pair (function + path)", frames)
	}
}

func TestSettingsResolve(t *testing.T) {
	t.Setenv("TESTORAMA_TRIAGE_FP_LINES", "5")
	t.Setenv("TESTORAMA_TRIAGE_FP_MESSAGE_LINES", "2")
	t.Setenv("TESTORAMA_TRIAGE_FP_EXCLUDE", "myvendor\\.internal; /build/ ")
	t.Setenv("TESTORAMA_TRIAGE_VERIFY_DAYS", "3")
	t.Setenv("TESTORAMA_TRIAGE_AUTO_MUTE", "0")
	t.Setenv("TESTORAMA_TRIAGE_POLL_MS", "150")
	s, err := LoadSettings("")
	if err != nil {
		t.Fatalf("LoadSettings: %v", err)
	}
	if s.Fingerprint.TraceLines != 5 {
		t.Errorf("trace lines = %d, want 5", s.Fingerprint.TraceLines)
	}
	if s.Fingerprint.MessageLines != 2 {
		t.Errorf("message lines = %d, want 2", s.Fingerprint.MessageLines)
	}
	if len(s.Fingerprint.Exclude) != 2 {
		t.Errorf("exclude = %v, want 2 compiled patterns", s.Fingerprint.Exclude)
	}
	if s.VerifyWindow != 3*24*time.Hour {
		t.Errorf("verify window = %v, want 72h", s.VerifyWindow)
	}
	if s.AutoMuteKnown {
		t.Error("auto mute should be off via env")
	}
	if s.PollInterval != 150*time.Millisecond {
		t.Errorf("poll = %v, want 150ms", s.PollInterval)
	}
}

func TestSettingsValidateRejectsHugeN(t *testing.T) {
	t.Setenv("TESTORAMA_TRIAGE_FP_LINES", "99")
	if _, err := LoadSettings(""); err == nil {
		t.Fatal("expected validation error for trace_lines > 32")
	}
	t.Setenv("TESTORAMA_TRIAGE_FP_LINES", "")
	t.Setenv("TESTORAMA_TRIAGE_FP_MESSAGE_LINES", "99")
	if _, err := LoadSettings(""); err == nil {
		t.Fatal("expected validation error for message_lines > 32")
	}
}

// Frozen v1 golden hashes — LITERAL sha256 constants computed once and
// pinned (2026-01, generator: the same code at review-time HEAD). Every
// other fingerprint test is self-referential (want computed by the code
// under change); these are the tripwire: any normalizer edit —
// token shape or order, line selection, join framing, hashing domain
// string — must fail here loudly instead of silently reshuffling every
// stored fingerprint. Changing one on purpose is a migration event:
// recompute, replace the constant, and ship a defect re-signing path.
//
// add-triage-fingerprint-scope: the v1 set is now the CASE-SCOPED
// formula (the historical bytes, stable key in the hash); the v2 set
// pins the unscoped default (signature alone). Both tripwires stand.
const (
	goldenDefaultShape    = "ccdf73e2750c1985caf9200c20ff49fa710d14e19f03a6346e3c55f353c9f87d" // default 1/3 shape, message + trace
	goldenEmptyMessage    = "762b9d10213d0057d1b818bce0ef212bdc19dd94af2e80d20b66e9fc22b03ab1" // empty message keeps its place in the hash input
	goldenMessageOnly     = "8d2a58340671291156c81715758d0df2703a9af9761ff8485188715d4e6f2ef4" // message-only, no surviving trace
	goldenTwoMessageLines = "6a18ede7fcc64a322193cd1a11746df0df6613104c3c7ee2083b2afd87d8b6e8" // MessageLines=2 config

	goldenV2Default       = "af786d2a8571ba5ff92249331402aa4e92e1df6fa6d5550b21f989543e28953d" // unscoped 1/3 shape (ruling 1 default)
	goldenV2EmptyMessage  = "13ce3d67b26adfd434324520204188425d5ce6de7c5d37fecb4c6026c7ce8494"
	goldenV2MessageOnly   = "f35b4f264807bb0c6af131ef4517632eafb8fb50cd0746a68fbf886582c99467"
	goldenV2TwoMessageLin = "2e334428ae5768e1d653aa173416312fd1c13f1911d9944132f74e448b7169d5"
)

// TestFingerprintGoldenV1 pins the CASE-SCOPED formula's frozen bytes
// (the historical law restored by the case_scoped knob).
func TestFingerprintGoldenV1(t *testing.T) {
	def := DefaultSettings().Fingerprint
	def.CaseScoped = true // v1 = stable key + signature
	cases := []struct {
		name      string
		cfg       FingerprintConfig
		stableKey string
		status    string
		message   string
		trace     string
		want      string
	}{
		{"default 1/3 shape, message + trace", def, "tc-golden-1", "failed",
			"expected 'OK' got 'CARD_DECLINED'",
			"AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)\n    at ShopTests.cart (cart.spec.ts:7)\n    at Runner.run (runner.js:9)",
			goldenDefaultShape},
		{"empty message", def, "tc-golden-2", "failed",
			"", "at ShopTests.checkout (shop.spec.ts:42)",
			goldenEmptyMessage},
		{"message only, no trace", def, "tc-golden-3", "failed",
			"expected 'OK' got 'CARD_DECLINED'", "",
			goldenMessageOnly},
		{"message-lines 2 config", func() FingerprintConfig { c := def; c.MessageLines = 2; return c }(), "tc-golden-4", "failed",
			"expected 'OK' got 'CARD_DECLINED'\nretry 3 of 5", "at ShopTests.checkout (shop.spec.ts:42)",
			goldenTwoMessageLines},
	}
	for _, tc := range cases {
		got := Fingerprint(tc.cfg, tc.stableKey, tc.status, tc.message, tc.trace)
		if got != tc.want {
			t.Errorf("%s: fingerprint = %s, want frozen %s — the v1 normalizer changed; recompute the goldens deliberately and ship the re-signing migration, never silently", tc.name, got, tc.want)
		}
	}
}

// TestFingerprintGoldenV2 pins the UNSCOPED default's frozen bytes (the
// ruling-1 law: the signature alone; same inputs as the v1 set, so a
// normalizer drift trips BOTH tripwires for different reasons).
func TestFingerprintGoldenV2(t *testing.T) {
	def := DefaultSettings().Fingerprint // unscoped, top-anchored
	cases := []struct {
		name    string
		cfg     FingerprintConfig
		status  string
		message string
		trace   string
		want    string
	}{
		{"default 1/3 shape, message + trace", def, "failed",
			"expected 'OK' got 'CARD_DECLINED'",
			"AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)\n    at ShopTests.cart (cart.spec.ts:7)\n    at Runner.run (runner.js:9)",
			goldenV2Default},
		{"empty message", def, "failed",
			"", "at ShopTests.checkout (shop.spec.ts:42)",
			goldenV2EmptyMessage},
		{"message only, no trace", def, "failed",
			"expected 'OK' got 'CARD_DECLINED'", "",
			goldenV2MessageOnly},
		{"message-lines 2 config", FingerprintConfig{MessageLines: 2}, "failed",
			"expected 'OK' got 'CARD_DECLINED'\nretry 3 of 5", "at ShopTests.checkout (shop.spec.ts:42)",
			goldenV2TwoMessageLin},
	}
	for _, tc := range cases {
		got := Fingerprint(tc.cfg, "tc-golden-1", tc.status, tc.message, tc.trace)
		if got != tc.want {
			t.Errorf("%s: fingerprint = %s, want frozen %s — the v2 (unscoped) normalizer changed; recompute deliberately and ship the re-signing migration, never silently", tc.name, got, tc.want)
		}
	}
}

func ExampleFingerprint() {
	cfg := DefaultSettings().Fingerprint
	a := Fingerprint(cfg, "tc-1", "failed", "expected 'OK' got 'NO'", "at Shop.checkout (shop.spec.ts:42)")
	b := Fingerprint(cfg, "tc-1", "failed", "expected 'OK' got 'NO'", "at Shop.checkout (shop.spec.ts:99)")
	fmt.Println(a == b)
	// Output: true
}

// --- signature_anchor + the root-cause window (add-triage-fingerprint-scope) ----

// TestSignatureAnchorWindows pins ruling 3: top (default, both
// statuses) keys on the first surviving frames (the failing line);
// bottom keys on the last (the raise chain); auto splits by fail type
// (broken -> bottom, failed -> top). The message lines are NEVER
// re-anchored.
func TestSignatureAnchorWindows(t *testing.T) {
	trace := "at Fixture.setUp (conquest_spec.ts:11)\n" +
		"at ShopTests.checkout (shop.spec.ts:42)\n" +
		"at Runner.run (runner.js:9)\n" +
		"at raise chain.gateway (gw.go:3)\n" +
		"at raise chain.payments.decline (pay.go:88)\n" +
		"at raise chain.retry (retry.go:12)"
	msg := "expected 'OK' got 'CARD_DECLINED'"
	for _, tc := range []struct {
		anchor    string
		status    string
		wantFirst string
	}{
		{"", "failed", "at fixture.setup (conquest_spec.ts:<n>)"},
		{"top", "failed", "at fixture.setup (conquest_spec.ts:<n>)"},
		{"top", "broken", "at fixture.setup (conquest_spec.ts:<n>)"},
		{"bottom", "failed", "at raise chain.gateway (gw.go:<n>)"},
		{"bottom", "broken", "at raise chain.gateway (gw.go:<n>)"},
		{"auto", "failed", "at fixture.setup (conquest_spec.ts:<n>)"},
		{"auto", "broken", "at raise chain.gateway (gw.go:<n>)"},
	} {
		cfg := DefaultSettings().Fingerprint
		cfg.SignatureAnchor = tc.anchor
		sig := SignatureParts(cfg, tc.status, msg, trace)
		if len(sig.Trace) == 0 {
			t.Fatalf("anchor %q status %q: empty trace window", tc.anchor, tc.status)
		}
		if sig.Trace[0] != tc.wantFirst {
			t.Errorf("anchor %q status %q: window starts %q, want %q", tc.anchor, tc.status, sig.Trace[0], tc.wantFirst)
		}
		// the message is top-anchored under every knob
		if len(sig.Message) != 1 || sig.Message[0] == "" {
			t.Errorf("anchor %q: message window = %v, want the first message line untouched", tc.anchor, sig.Message)
		}
	}
}

// TestRootCauseAlwaysComputed pins the info law: the bottom-anchored
// window rides EVERY signature (top-anchored matches included) — it is
// the informational root-cause view that feeds the shared-by-group
// surface, never the matching key unless the knob selects bottom.
func TestRootCauseAlwaysComputed(t *testing.T) {
	trace := "at A (a.ts:1)\nat B (b.ts:2)\nat C (c.ts:3)\nat D (d.ts:4)\nat E (e.ts:5)"
	for _, anchor := range []string{"", "top", "bottom", "auto"} {
		cfg := DefaultSettings().Fingerprint
		cfg.SignatureAnchor = anchor
		sig := SignatureParts(cfg, "failed", "boom", trace)
		if len(sig.RootCause) != 3 {
			t.Fatalf("anchor %q: root-cause window = %v, want the last 3 frames", anchor, sig.RootCause)
		}
		if sig.RootCause[0] != "at c (c.ts:<n>)" || sig.RootCause[2] != "at e (e.ts:<n>)" {
			t.Errorf("anchor %q: root-cause window = %v, want [c d e] (the raise end)", anchor, sig.RootCause)
		}
	}
}

// TestConquestOrthancStaysTwo pins ruling 2 verbatim ("I agree with the
// two different paths it should be two defects"): the conquest-vs-
// orthanc shape — same raise chain, DIFFERENT first message line +
// different fixture entry frames — is TWO defects under EVERY anchor.
// Top: the entry frames differ; bottom/auto: the message line differs
// (the message is never normalized away). No merge-by-message-
// normalization default.
func TestConquestOrthancStaysTwo(t *testing.T) {
	conquestMsg := "GET https://api.conquest.example/v2/payments/declined returned 402"
	orthancMsg := "GET https://api.orthanc.example/v1/charges/failed returned 402"
	conquestTrace := "at Fixture.conquest (conquest_spec.ts:11)\n" +
		"at ShopTests.pay (shop.spec.ts:42)\n" +
		"at raise chain.payments (pay.go:88)\n" +
		"at raise chain.retry (retry.go:12)"
	orthancTrace := "at Fixture.orthanc (orthanc_spec.ts:7)\n" +
		"at ShopTests.charge (shop.spec.ts:88)\n" +
		"at raise chain.payments (pay.go:88)\n" +
		"at raise chain.retry (retry.go:12)"
	for _, anchor := range []string{"", "top", "bottom", "auto"} {
		for _, status := range []string{"failed", "broken"} {
			cfg := DefaultSettings().Fingerprint
			cfg.SignatureAnchor = anchor
			a := Fingerprint(cfg, "tc-1", status, conquestMsg, conquestTrace)
			b := Fingerprint(cfg, "tc-1", status, orthancMsg, orthancTrace)
			if a == b {
				t.Errorf("anchor %q status %q: conquest and orthanc merged (%s) — the two paths are two defects under every anchor", anchor, status, a)
			}
		}
	}
}

// nsFailure is one namespace-shape failure variant (ruling 3's fixture
// pin): a per-test entry frame, a namespace message line, and the SAME
// raise chain every variant shares.
type nsFailure struct{ test, ns string }

func nsMessage(f nsFailure) string {
	return "GET https://api." + f.ns + ".example/v2/payments/declined returned 402"
}

func nsTrace(f nsFailure) string {
	return "at Fixture." + f.test + " (" + f.ns + "_spec.ts:11)\n" +
		"at ShopTests." + f.test + " (shop.spec.ts:42)\n" +
		"at raise chain.payments (pay.go:88)\n" +
		"at raise chain.retry (retry.go:12)\n" +
		"at raise chain.gateway (gw.go:3)"
}

// nsVariants builds the owner's real-world 11-failure shape: 11 tests
// split across the two namespaces (conquest 6, orthanc 5), same raise
// chain, per-test entry frames.
func nsVariants() []nsFailure {
	out := []nsFailure{}
	for i := 1; i <= 6; i++ {
		out = append(out, nsFailure{fmt.Sprintf("conquestT%d", i), "conquest"})
	}
	for i := 1; i <= 5; i++ {
		out = append(out, nsFailure{fmt.Sprintf("orthancT%d", i), "orthanc"})
	}
	return out
}

// TestNamespaceShapeAnchorOutcomes pins ruling 3's expected outcomes on
// the 11-failure shape: top anchor = 11 fingerprints (per-test defects,
// the current behavior preserved); bottom anchor = 2 (the namespace
// split rides the message line); auto = the broken variants collapse to
// the 2 namespace defects while the failed variants stay per-test.
func TestNamespaceShapeAnchorOutcomes(t *testing.T) {
	variants := nsVariants()
	countDistinct := func(anchor, status string) int {
		cfg := DefaultSettings().Fingerprint
		cfg.SignatureAnchor = anchor
		seen := map[string]bool{}
		for _, v := range variants {
			seen[Fingerprint(cfg, "sk-"+v.test, status, nsMessage(v), nsTrace(v))] = true
		}
		return len(seen)
	}
	if got := countDistinct("", "failed"); got != 11 {
		t.Errorf("top anchor: %d distinct fingerprints, want 11 (per-test defects, current behavior)", got)
	}
	if got := countDistinct("bottom", "failed"); got != 2 {
		t.Errorf("bottom anchor: %d distinct fingerprints, want 2 (the namespace split via the message line)", got)
	}
	if got := countDistinct("auto", "broken"); got != 2 {
		t.Errorf("auto anchor, broken: %d distinct fingerprints, want 2 (broken keys on the raise chain)", got)
	}
	if got := countDistinct("auto", "failed"); got != 11 {
		t.Errorf("auto anchor, failed: %d distinct fingerprints, want 11 (failed keys on the failing line)", got)
	}
}

// TestNamespaceShapeSharesRootCause pins the fast-merge feed (addendum
// 2): under the TOP anchor the 11 per-test defects (two namespaces) all
// share ONE bottom-anchored root-cause identity — the raise chain IS
// the root cause, namespaces included. The group is the INFO view
// ("which tests sit on this raise chain"); the defect split stays
// intact (the message line rides the fingerprint). A variant with a
// DIFFERENT raise chain must not join the group.
func TestNamespaceShapeSharesRootCause(t *testing.T) {
	cfg := DefaultSettings().Fingerprint // top anchor
	variants := nsVariants()
	keys := map[string]bool{}
	for _, v := range variants {
		keys[RootCauseKey(cfg, "failed", nsMessage(v), nsTrace(v))] = true
	}
	if len(keys) != 1 {
		t.Errorf("root-cause keys across the 11 variants = %d, want 1 (the raise chain is shared, namespaces included)", len(keys))
	}
	other := nsFailure{"conquestT1", "conquest"}
	otherKey := RootCauseKey(cfg, "failed", nsMessage(other),
		"at Fixture.conquestT1 (conquest_spec.ts:11)\n"+
			"at ShopTests.conquestT1 (shop.spec.ts:42)\n"+
			"at raise chain.other (other.go:88)\n"+
			"at raise chain.retry2 (retry.go:12)\n"+
			"at raise chain.gateway2 (gw.go:3)")
	for k := range keys {
		if k == otherKey {
			t.Error("a different raise chain joined the root-cause group — the window is the raise chain, not the fixture entry")
		}
	}
}

// TestRootCauseKeyStableAcrossAnchors: the root-cause identity is the
// bottom window — knob-independent by construction (an anchored
// signature and a bottom-anchored one agree on it).
func TestRootCauseKeyStableAcrossAnchors(t *testing.T) {
	msg, trace := "boom at pay", "at A (a.ts:1)\nat B (b.ts:2)\nat C (c.ts:3)\nat D (d.ts:4)"
	top := DefaultSettings().Fingerprint
	bottom := top
	bottom.SignatureAnchor = AnchorBottom
	if RootCauseKey(top, "failed", msg, trace) != RootCauseKey(bottom, "failed", msg, trace) {
		t.Error("root-cause key changed with the anchor — it must be the bottom window under every knob")
	}
}
