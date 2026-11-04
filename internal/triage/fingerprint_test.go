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

		// Go module cache (dependency cache, either slash direction).
		{"go", "\t/home/runner/go/pkg/mod/github.com/stretchr/testify@v1.9.0/assert/assertions.go:1165 +0x1a3", true},
		{"go", "\tC:\\Users\\runner\\go\\pkg\\mod\\github.com\\stretchr\\testify@v1.9.0\\assert\\assertions.go:1165 +0x1a3", true},
		{"go", "\t/home/dev/repo/internal/shop/pay.go:27 +0x1f", false},
		{"go", "\tC:\\src\\app\\main.go:12 +0x65", false},
	} {
		if got := isExcluded(cfg, tc.line); got != tc.drop {
			t.Errorf("%s: isExcluded(%q) = %v, want %v", tc.family, tc.line, got, tc.drop)
		}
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
// under change); these four are the tripwire: any normalizer edit —
// token shape or order, line selection, join framing, hashing domain
// string — must fail here loudly instead of silently reshuffling every
// stored fingerprint. Changing one on purpose is a migration event:
// recompute, replace the constant, and ship a defect re-signing path.
const (
	goldenDefaultShape    = "ccdf73e2750c1985caf9200c20ff49fa710d14e19f03a6346e3c55f353c9f87d" // default 1/3 shape, message + trace
	goldenEmptyMessage    = "762b9d10213d0057d1b818bce0ef212bdc19dd94af2e80d20b66e9fc22b03ab1" // empty message keeps its place in the hash input
	goldenMessageOnly     = "8d2a58340671291156c81715758d0df2703a9af9761ff8485188715d4e6f2ef4" // message-only, no surviving trace
	goldenTwoMessageLines = "6a18ede7fcc64a322193cd1a11746df0df6613104c3c7ee2083b2afd87d8b6e8" // MessageLines=2 config
)

func TestFingerprintGoldenV1(t *testing.T) {
	def := DefaultSettings().Fingerprint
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
		{"message-lines 2 config", FingerprintConfig{MessageLines: 2}, "tc-golden-4", "failed",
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

func ExampleFingerprint() {
	cfg := DefaultSettings().Fingerprint
	a := Fingerprint(cfg, "tc-1", "failed", "expected 'OK' got 'NO'", "at Shop.checkout (shop.spec.ts:42)")
	b := Fingerprint(cfg, "tc-1", "failed", "expected 'OK' got 'NO'", "at Shop.checkout (shop.spec.ts:99)")
	fmt.Println(a == b)
	// Output: true
}
