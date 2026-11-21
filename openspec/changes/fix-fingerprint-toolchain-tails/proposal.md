# Fingerprint toolchain tails: every language's runner frames leak into the window

## Why (surfaced by the synthetic-generator advisor, 2026-11-21;
## the owner: "Yes do it, is it in other languages as well?" — YES.)

The Go finding: DefaultExclude drops the testing.tRunner/runtime
FUNCTION lines but their PATH lines survive (/usr/local/go/src/
testing/testing.go:N, .../asm_amd64.s:N) — so under the bottom/auto
anchors every Go panic's bottom-3 window is IDENTICAL and all broken
panics merge into one defect. The comment at fingerprint.go:131-132
already knew ("Toolchain sources under /usr/local/go are not
distinguishable") — they are: /go/src/(runtime|testing)/ and the
asm_*.s stubs are never project code.

THE SAME CLASS IN EVERY FAMILY (each: the tail frames the bottom
anchor sees):

- PYTHON: pytest/pluggy runner frames (..., /usr/lib/python3.x/
  site-packages/_pytest/main.py, runpy loops) — site-packages IS
  excluded, but system-python paths (/usr/lib/python3/) carrying
  unittest/click runner frames are NOT.
- JVM: java.base@.../java.lang.reflect, jdk.internal... — partially
  excluded; org.junit runners excluded; BUT gradle/maven wrapper
  tails and java.base@ module-path spellings can survive.
- JS/TS: node:internal/ excluded — good; but jest/mocha/vitest
  runner frames inside node_modules ARE covered by node_modules —
  the gap: vitest's node:-scheme worker frames on some versions.
- RUST: libtest harness tails (src/test.rs in the sysroot — the
  /rustc/<hash>/ exclusion should catch; verify) and std::panic
  frames mid-path.
- SCALA/JVM: covered best already (the at scala. family).
- .NET/C# (if ever): at System.XUnit... — not present; note only.

The vendor HALF-EXCLUSION (the advisor's item 3): the module-cache
PATH line matches but the FUNCTION line (github.com/x@v...(*Page).
Click) does not — same class, same fix: the versioned-module
function-prefix shape.

## What Changes

DefaultExclude gains the conservative toolchain-tail families:
Go /go/src/(testing|runtime)/ + asm stubs; Python
/usr/lib/python*/ (runner-context only — the conservative line:
python\d+\.\d+ paths under /usr/lib|/usr/local/lib carrying
pytest|unittest|pluggy|click runner segments); JVM module-path
spellings; the versioned-module function prefix (go + npm scoped);
Rust libtest verified. Every pattern pinned by the family table +
the panic-merge regression test (distinct panics -> distinct
defects under bottom AND auto). Over-split stays the safe failure:
any pattern that could catch project code stays out.

## Capabilities

web-ui-defects (the triage engine): toolchain and runner tail
frames never anchor a defect's identity.
