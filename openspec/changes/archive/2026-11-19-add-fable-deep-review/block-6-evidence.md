# Block 6 evidence digest — CLI + TUI journey + docs

Orchestrator lane (the GATHERER; advisor protocol), read-only over
internal/{cli,commands,tui,config}, cmd/{testorama,testo-client,
gendocs-cli}, docs/, justfile, DEVELOPMENT.md. Fable judges THIS
document; every claim cites file:line at lane HEAD `82f5d31`. One
file written: this digest. No product code touched.

**Verification environment.** Binaries freshly built at HEAD
(`go build ./cmd/testorama`, `./cmd/testo-client`) plus a FRESH
server on 127.0.0.1:8681 (empty SQLite under /tmp, auth=none,
boot log clean) for first-run probes; the seeded demo stayed live
on 127.0.0.1:8670 untouched. `uv` present; docs build via
`just docs build` (strict) run in this worktree.

---

## 0. THE SURFACE MAP

### 0.1 The binaries

| Binary | Entry | What it is |
|---|---|---|
| `testorama` (fat) | cmd/testorama/main.go:81 switch | 13 visible commands + hidden aliases (main.go:132-171); ~56.2 MB stripped at HEAD (vs ~46 claimed, §1) |
| `testo-client` (thin, `-tags=nostyle`) | cmd/testo-client/main.go:63 | run/watch/upload + version/help only; every other fat spelling is a refusal with a pointer (main.go:95-100); 8.1 MB stripped |
| `testo-server` | repo bin/ symlink target | build alias (`just build srv`), not a separate surface |
| `scripts/testo.sh` | scripts/testo.sh:1-20 | bash+curl-or-wget+zip escape hatch (upload/watch); ships in the release archive (.goreleaser.yml:69-70) |

**The release archive ships `testorama` + `testo-client` +
`scripts/testo.sh` — NO `testo` binary or alias**
(.goreleaser.yml:17-19,45-47,69-70). Nothing in docs, `just setup`,
or the archive creates a `testo` alias. This matters — see PF-1.

### 0.2 Every visible CLI command (fat binary; root help cmd/testorama/main.go:259-327)

| Command | Impl | State (verified this lane) |
|---|---|---|
| `run` | internal/commands/run.go | exit contract verified: 0 / wrapped 7 / 130 on SIGINT (§2.4) |
| `watch` | internal/commands/watch.go | same watch lane `run` wraps internally; flags via `watch -h` |
| `upload` | internal/commands/upload.go | local dirs need `-d/--results-dir` (default `allure-results`); a bare directory positional is REFUSED as "not an http(s) URL" (upload.go flag help; probe §4 P2); URL positionals are the fat-only remote-import lane |
| `test runs/cases/results/properties` | internal/commands/full/testo.go + groups.go:44-60 | group help with per-sub flags + examples (captured §2.1) |
| `defect` / `triage` | full/groups.go (Defect/TriageGroup) | live output verified on the fresh server, incl. honest "(no rows)" empty state |
| `set chart/dims/project/defect` | full/setcmd.go | settings surface; help verified |
| `admin migrate/doctor/reconcile/defect-backfill/fingerprint-recompute/repair upload-duplicates/openapi/job` | full/admin.go, doctor.go, … | `doctor -j` stable schema verified; `job list` live verified |
| `serve` | full/serve.go | fresh boot verified: "serving on http://127.0.0.1:8681 (db=sqlite storage=fs auth=none)" logged as documented |
| `report PATH` | full/report.go | offline ingest + `--export DIR` verified (static awesome report written, §4 P5) |
| `login/logout/whoami` | full/login.go | non-TTY login refuses honestly (exit 1); whoami not-logged-in exit 2 with remedy |
| `init` / `config export·import` | full/init.go, config.go | both verified; init header self-describes layering + secrets law |
| `tui` | full/tui.go → internal/tui | §3 |
| `mcp` | full/mcp.go | 12 tools + 1 prompt (serve log: "tools":12 — matches root help and docs/developers/mcp.md) |
| `version`/`help` | main.go:126-146 | both exit 0 |

Hidden aliases (scripts keep working): `testo`, `testruns`, `testrun`,
`testcases`, `case`, `testcase`, `properties`, `defects`, `mute`,
`unmute`, `migrate`, `doctor`, `reconcile`, `repair`, `openapi`,
`job` (cmd/testorama/main.go:132-171), byte-parity PINNED by
`TestE2EHiddenAliasMatrix` (cmd/testorama/testo_e2e_test.go:840-864).

### 0.3 The TUI screens (internal/tui; viewKind titles model.go:57-88)

wizard/connect → project picker → **testruns** (default; quick
filters 1-4 model.go:103-108, search `/`, click-header sort) →
**run detail** (chips, known/new, globals `[a]`, results filters
1-5) → **result detail** (steps tree, error block, attachments,
history strip) → **suites** (`:suites [behaviors|package|file|…]`)
→ **testcases** / case detail (cross-run history) → **settings**
(connection + keymap) → **dashboards** (READ-ONLY boards, KPI
tiles, sparklines — view.go:492+, command.go:54-55) → **storage**
(usage/quota/retention card — model.go:55, view.go:440-455,
command.go "storage") → attachment viewer (`o` opener,
crash.go/escape.go hardening). Command mode previews + tab-completes
(command.go:196-210). NOT in the TUI: defects/triage management,
milestones, compare, requirements, the dashboard builder (web-only
by design — command.go:55 "the builder is web"), admin writes.

### 0.4 The docs map (docs/zensical.toml nav :45-110)

5 sections: Get started (index/quick-start/concepts), Guides (11
pages), Send results (5), Self-hosting (12), Developers (4),
Reference (API-per-tag generated, CLI generated, config generated,
plugins, query-language, formats, glossary). Generated pages:
reference/cli.md + config.md are include wrappers over
docs/_docs-cli/* regenerated from the binary's own `-h` and the
config schema by `just docs cli` (cmd/gendocs-cli/main.go:1-14,79)
— docs/_docs-cli is gitignored staging, so **the CLI/config
reference cannot drift by construction** (verified: the docs build
regenerates before zensical runs). The API pages regenerate from
api/openapi-v1.json, itself golden-tested (justfile:633-636).
Hand-written surfaces: quick-start, send-results/*, guides/*,
self-hosting/*, DEVELOPMENT.md — these are where drift lives (§1).

---

## 1. THE DOCS-DRIFT AUDIT (docs claims vs current code/behavior)

Spot-checks were RUN, not just read. Each row: claim → verdict.

### 1.1 PROBE-FINDINGS (stale or broken claims)

**PF-1 | must | quick-start.md:60 — the `testo` alias does not exist.**
"`testo run` … (`testo` is the short alias of the `testorama`
binary)". The release archive ships no `testo` binary, symlink, or
alias-creation step (.goreleaser.yml:17-19,45-47,69-70; grep of
docs/ + justfile + scripts/ finds zero "alias testo" guidance;
`just setup` creates none — justfile:131). The quickstart's git
clone path (quick-start.md:58-62) has no `testo` on PATH either.
A new user following the page LITERALLY hits `testo: command not
found` at the first hands-on command. Same naming runs through
send-results/cli.md (whole page), ci.md, the root help's
configuration footer (cmd/testorama/main.go:316-318 "'testo init'
writes a starter file" — `testorama testo init` is exit 2,
verified: "testo: unknown subcommand \"init\""), and `init --print`'s
own header ("Generated by `testo init`", verified live). The
subcommand family genuinely works as `testorama testo run`, but the
docs sell an alias nothing provisions. Fix (owner decision): either
ship the alias (goreleaser extra_file/symlink or an install script
step) or re-anchor the docs to `testorama` with one "alias it
yourself" line.

**PF-2 | should | quick-start.md:52,69-70 — transcript is stale vs the shipped suite.**
Claims "13 test items", "3 failed, 9 passed, 1 skipped, 1 rerun",
finish counters "passed=9 … total=13". The CURRENT example suite
runs 16 items: pytest "3 failed, 12 passed, 1 skipped" → finish
"passed=11 failed=3 broken=1 skipped=1 total=16 flaky=1" in my
probe (upload lane), "passed=12 failed=2 broken=1 skipped=1
total=16" on the seeded draw. 13→16 and 9→11/12 are not seed
variance; the suite grew and the transcript did not follow. Docs
precedent (Block 2): stale numbers are their own finding class.

**PF-3 | should | guides/tui.md:49 + views list — TUI docs understate two shipped screens.**
(a) tui.md:49: "**dashboards** (`:dashboards`): placeholder pane
with the direct web link (metric charts are web-only today)". The
code shipped a REAL read-only dashboards screen: "handleDashKey
drives the read-only dashboards screen (4.4): the board …"
(view.go:492-569), command desc "read-only dashboards: boards, KPI
tiles, sparklines (the builder is web)" (command.go:54-55).
(b) The Views list (tui.md:27-49) omits `:storage` entirely — the
storage analytics card exists (model.go:55 viewStorage, view.go:
440-455 `[r]` refetch, command.go "storage — usage, quota,
retention (read-only)"). Docs behind code; the page reads poorer
than the product.

**PF-4 | must | reference/query-language.md:5 — the RSQL reference is a TODO placeholder, but 4 pages + the nav point at it.**
The page body is exactly: "<!-- TODO(docs): placeholder page - the
developers+reference lane writes this page -->". Meanwhile
docs/reference/index.md:12 promises "The RSQL filter grammar:
fields, operators, examples", send-results/cli.md:114 sends CLI
filter users there ("the same RSQL grammar the web UI's filter bar
produces"), guides/testruns.md:104 and developers/api.md:66 link
it, and zensical.toml:103 navs it. It is the ONLY hand-written
reference page that never got written; every filter user lands on a
stub. It is also the landing spot the Block 3 handoff needs (§1.2).

**PF-5 | nice | DEVELOPMENT.md:9 — stale path `cmd/testorama/groups.go`.**
The file lives at internal/commands/full/groups.go since
add-cli-restructure (cmd/testorama/ contains only main.go + tests,
verified ls). A contributor following the pointer finds nothing.

**PF-6 | nice | send-results/cli.md:100 — binary sizes drifted.**
"~8 MB vs ~46 MB". Thin: 8.1 MB stripped at HEAD (accurate). Fat:
**56.2 MB** stripped (`-s -w`), so "~46" is ~20% stale. The claim
should carry a "grows with the embedded report" hedge or a number
band, or the size belongs in the release notes where it's measured.

**PF-7 | nice | internal/commands/upload.go:234 — the thin binary narrates as "testorama".**
`fmt.Fprintf(os.Stderr, "testorama upload: project %s (from %s)\n",
…)` is shared code; under `testo-client` the run prints
"testorama upload: project demo (from flag or env)" one line before
"testo-client: upload: URL sources need the full testorama binary"
(probe §4 P3, verbatim capture). Cosmetic binary-identity leak in
shared narration (upload.go:234,239,280,301,346 bake the prefix).

### 1.2 Cross-block handoffs INTO Block 6 (closure state)

- **B3 → B6** (block-3-fable.md:303,418-421): docs for the filter
  semantics that change (B3-01 string-equality ruling, `=isnull=` on
  properties, `~=` parity, the wire naming law) + the numeric
  asymmetry ruling (`x=ge=5;x=le=5` matches a stored `5.0`, `x==5`
  does not — "goes to the Block 6 docs"). **State: NOT STARTED —
  the target page is the PF-4 stub.** No RSQL operator/semantics
  documentation exists anywhere in docs/ (grep for `=ge=`, `isnull`,
  `~=` over docs/*.md: zero hits).
- **B4 → B6** (block-4-fable.md:328,485): docs for the tracker
  allowlist key + mode-`none` refusals; deployment-modes page warns
  against proxying mode `none`; origin_gate tripwire limits
  (origin_gate.go:80 — a default nginx `proxy_pass` sends neither
  XFF nor Forwarded and passes). **State: PARTIAL.** The tracker
  allowlist IS documented (guides/issue-trackers.md:120-123
  `[trackers] allow_private_hosts` + the https-unless-allowlisted
  rule). auth.md:8-15 covers mode-none basics ("`none` on a
  non-loopback bind is refused at boot", preference order
  "enable real auth; keep the bind loopback behind a proxy") but
  there is NO deployment-modes page, no explicit "don't proxy mode
  none to a wider audience" warning, and the tripwire caveat is
  undocumented.

### 1.3 Verified-accurate claims (spot-checks that PASSED)

| Claim | Cite | Verdict |
|---|---|---|
| "`testo run` exits with the wrapped command's exit code … 128+signal" | run.go:11-16, cli.md:38-39 | VERIFIED: 0 / 7 / 130 (§2.4) |
| "Identical re-uploads never multiply results … reported as `deduped` … (`imported N, deduped M`)" | cli.md:48-56 | VERIFIED byte-for-byte: second upload of the same dir+ref → "batch …: imported 0, deduped 102, quarantined 0" |
| "`testo upload --global-error 'msg'` … no results dir needed (a crash-only lane)" | cli.md:83-86 | VERIFIED: run registered, exit 0 |
| "`testo login` … stores URL plus token … in ~/.config/testorama/cli.json" | cli.md:21-27; credstore.go:76 | paths consistent (cli.json / tui.json state.go:32) |
| "logout revokes" (server-side, sessions) | cli.md:27; login.go:354-381 | code matches: sessions revoke, PATs honestly cannot (login.go:379 prints the remedy) |
| "`NO_COLOR` is byte-identical to a pipe, safe to assert in scripts" | cli.md:115-116 | VERIFIED: `cmp` of piped vs NO_COLOR output → identical |
| Root help exit-code law "0 success · 1 runtime failure · 2 usage error" | main.go:325 | VERIFIED across 12 probes (§2.4) |
| TESTORAMA_* env table | self-hosting/configuration.md:47-58 | spot-checked against config.go:480-482,757-761,850-861 (ADDR/DB/STORAGE/AUTH/BASE_URL/MAX_BODY/MAX_FILE/DISK_CAP/AUTO_CREATE/MIGRATE_ON_BOOT/ADMIN_TOKEN/KEY_PEPPER) — all present and named right |
| tus default 10 MB, `0` disables | cli.md:70; upload.go `--tus-threshold` default "10MB" | consistent |
| thin client refuses URL sources with a fat-binary pointer | testo-client/main.go:19-21 | VERIFIED: "URL sources need the full testorama binary (this is testo-client) — install testorama or pass --results-dir", exit 2 |
| MCP "12 tools + failure-analysis prompt" | main.go:312; serve log "tools":12,"prompts":1 | consistent |
| demo port 8670, `DEMO_PORT` override, auth=none loopback | DEVELOPMENT.md:21-27; justfile:655-659 | consistent with the live demo + `_demo-serve` env |

---

## 2. CLI ERGONOMICS

### 2.1 Help text quality

Root help is an OVERVIEW by design — five sections, one line per
command, full flags one level down (main.go:258-261); group pages
(`test -h`, `admin -h`, `set -h`, captured verbatim) render
subcommands with per-sub flag blocks in pflag's aligned `-s, --long`
form plus real examples, deduplicating shared connection flags
(groups.go:1-11). Help data is declared next to the flag
constructors "so the rendered help cannot drift from the actual
flag surface" (groups.go:14-15) — and the docs generator renders
the same help into the reference page (gendocs-cli). This is a
strong, self-maintaining surface. Nits: the `admin -h` page renders
`migrate` and `job list` with no flags shown but the shared
`--config`/verbosity grammar is only in the root footer; the root
help's own "testo init" mention (PF-1) is the one pointer that
misfires.

### 2.2 Flag consistency

The curated short-flag table holds across every family member that
talks to the API: `-a --api-url`, `-p --project`, `-k --api-key`,
`-j --json` (testo.go:74-85 "identical letters on every command");
verbosity grammar `-q/-v/-vv/-vvv/--log-level` registers on every
subcommand flagset AND parses globally before the subcommand
(main.go:56-68). `upload`'s `-d --results-dir` vs `run`'s `-d` —
same meaning (results dir) in both. `-R --testrun-ref` consistent
across run/upload/watch. No collisions found in the captured helps.

### 2.3 Error messages (live captures, fresh server)

- Missing connection flags: `testorama: testo: --api-url and
  --project are required (env TESTORAMA_API_URL/TESTORAMA_PROJECT,
  [cli] settings, or `testo login`)` — names the THREE fallback
  layers + the remedy. Exit 2.
- No results dir found by `run`: names the walk budget ("walked
  every ~1s for ≤1m0s looking for fresh *-result.json /
  *-attachment.* files"), lists the STALE candidates it rejected,
  and says "pass -d DIR to pin the results directory". This is an
  exemplar error.
- `login` without a TTY: "needs an interactive terminal for the
  password prompt — run it in a terminal; CI keeps using API keys
  (TESTORAMA_API_KEY / --api-key)". Exit 1. Honest split of the two
  audiences.
- `tui` piped: "stdout is not a terminal — the dashboard needs an
  interactive terminal (for machine output use `testorama test
  runs --json`)". Exit 1. Names the machine alternative.
- Unknown subcommand at root/group/thin all name the valid set and
  print the relevant help section (exit 2).
- Output discipline law: styled only on color TTYs (NO_COLOR unset,
  TERM != dumb), plain two-space columns everywhere else, data on
  stdout / narration on stderr, `--json` never decorated
  (internal/cli/ui.go:1-21; spinner.go:1-10 — non-TTY spinner is a
  no-op so CI logs get no CR animation).

### 2.4 The exit-code table (machine-checked this lane, fresh server)

| Invocation | Exit | Verdict |
|---|---|---|
| `testorama` (no args) | 2 | matches law |
| `--help` / `help` / `help test` / `test -h` | 0 | help is success |
| `help bogus` | 2 | "unknown group … (test \| defect \| triage \| set \| admin)" |
| `bogus` / `test bogus-sub` | 2 | usage tier |
| `test runs --limit abc` | 2 | flag parse error |
| `upload` (no source flags) | 1 | runtime tier (bad invocation state, not parse) |
| `test runs` w/o `-a/-p` | 2 | usage (flags missing) |
| `whoami` not logged in | 2 | usage tier w/ remedy (defensible: config, not runtime) |
| `login` non-TTY | 1 | runtime refusal |
| `tui` piped | 1 | runtime refusal |
| thin: `serve` / URL-source upload | 2 | refusal + pointer |
| `run -- true` (with results dir) | 0 | wrapped code |
| `run -- bash -c 'exit 7'` | 7 | wrapped code propagated |
| `run` + SIGINT to testo | 130 | 128+2 documented law |
| `run` with NO discoverable results dir | 1 | "upload flow fails after the command ran" law (run.go:13) — verified deliberately |
| `admin doctor -j` (healthy) | 0 | stable JSON schema `{"status":"ok","checks":[…]}` |
| `admin reconcile` | — | documented exit 1 on drift / on --repair (help; not re-probed) |

Zero violations of the stated law found. The alias-parity e2e
(testo_e2e_test.go:840) plus errors_e2e_test.go pin this surface.

---

## 3. THE TUI

**Viability:** rendered live under a pseudo-TTY (`script`) against
the fresh server: header "Testorama", rounded frames, runs list
populated with the probe runs (probe#5/#4/#3), cursor ❯, status
bar "filter: all", hint line "↑↓ move · ↵ open · click header
sorts". Initial render + data fetch verified; the quit key could
not be exercised through this harness (stdin forwarding), but `q`
handling is per-view code (view.go:471,500,592,733,781,794,886,975,
1127,1184) plus `:q` (command.go:73) and ctrl+c (model.go:1206-1207)
— code-cited, not probe-verified.

**Live correctness:** the TUI consumes the SAME SSE stream as the
web live store (tui.go:7-9, sse.go); docs claim "Live runs tick in
place as results stream in" (tui.md:31-32). Not re-probed live this
lane (no TTY); the stream endpoint itself is Block 3-verified.

**Coverage vs web (honest map):** reads + navigation for runs,
results (steps/attachments/history), cases, suites, dashboards
(READ-ONLY boards/KPI/sparklines, view.go:492+), storage card,
settings-view; the web-only set = writes and management (defect
lifecycle, triage actions, milestones, compare, requirements,
RBAC/settings editing, dashboard builder). The CLI covers most of
that write gap (defect/triage/set families), so the operator story
is CLI+TUI+web, and tui.md's framing ("the same API and live event
stream the web UI uses", tui.md:5-6) is accurate.

**Keyboard/mouse claims** (tui.md:52-90): the unified input law is
real code (keys.go:1-9 — arrows AND vim everywhere through one
resolver, the Slice-1 bug documented in-source); mouse
wheel/click/header-sort are wired (render.go tableLines geometry,
view.go click handling); narrow-terminal column dropping is claimed
and my 80-col capture shows title truncation working ("testruns ·
N of M" fits to "test" at inner width, render.go:103-104,474-478).

**Findings:** PF-3 (docs understate dashboards + omit :storage).
No TUI-side bug found this lane; crash/escape hardening has its own
tests (crash_test.go, escape_test.go).

---

## 4. THE PROBE LIST (6 probes, all executed 2026-11-15)

**P1 — Fresh-server first-run, quick-start followed literally**
(fresh 127.0.0.1:8681, empty DB, auth=none). Boot: migrations
auto-run, "serving on http://127.0.0.1:8681 (db=sqlite storage=fs
auth=none)" logged. `testo run …` → command not found (PF-1);
`testorama run -a … -p demo -R "local#1" -d … -- uv run
--directory examples/demo/tests/python pytest` → full journey
works: live uploads (36→102 files, 3 batches), globals captured
("captured exit code + output tail as run-level globals
artifacts=2"), finish verdict failed, exit 1 = the suite's own
code. Transcript numbers differ from the page (PF-2). Verdict: the
PRODUCT is first-run clean; the PAGE has two drift bugs.

**P2 — The upload flow how-to (send-results/cli.md + ci.md).**
`upload -R probe#3 -d <dir>` → run finished, exit 0; re-upload →
"imported 0, deduped 102" (docs claim exact); crash-only lane
(`--global-error` only) works. Bare directory positional REFUSES
with a pointer to `--results-dir` (usage exit 2) — ci.md:63's
spelling is the documented one; no page teaches the bare-positional
form, so no drift, just a sharp edge for muscle memory from other
CLIs.

**P3 — Wrong-flag / wrong-shape error paths.** 12-case exit-code
sweep (§2.4) + thin-binary refusals (serve → 2 with pointer; URL
source → 2 with pointer; the PF-7 prefix nit surfaced here).

**P4 — The docs' most-used admin/config claims.** `admin doctor
-j` (all checks ok, stable schema), `admin job list` (live jobs:
quota 1h, analytics-rollup 1h, …), `init --print` (commented
starter, layering + secrets law in the header), `config export`
(secrets-stripped note printed), env-var table vs config.go (§1.3).

**P5 — Offline report tooling.** `report <results-dir> --export
/tmp/report-out` → ingested (format sniffed allure-results), static
awesome report exported ("16 results · serve over HTTP — file:// is
not supported" — the limitation is stated IN the output, matching
report.go help). Works on a clean dir; export tree populated.

**P6 — TUI first render under pseudo-TTY** (§3): live data, clean
frames; harness limits noted.

Also run as context (not counted): `just docs build` (strict, "No
issues found", 26.5s, regenerates _docs-cli first — the anti-drift
chain verified end-to-end), `just setup` (node 24.13.0, go 1.28.2,
TMPDIR, scanners pinned — clean), `scripts/testo.sh upload` against
the fresh server (works, exit 0), `just demo serve` idempotence
logic read (justfile:659-680 kill -0 guard — the live 8670 server
was left untouched).

---

## 5. THE DEMO + DEVELOPMENT DOCS (this machine's toolchain)

DEVELOPMENT.md's maintainer workflows verified: `just demo`
dispatcher surface matches the page (serve/tests/live/all/stop/
restart/rebuild/clean — justfile:115-127 vs DEVELOPMENT.md:21-27);
port/seed/auth claims consistent; the live demo at 8670 answers
`/healthz` `{"status":"ok"}`. `just setup` clean on this machine;
`just docs build` strict-clean. The five-workflow table
(DEVELOPMENT.md:15-17) accurately describes maintainer-only content
moved out of user docs. One stale cite (PF-5). The verification
battery table (DEVELOPMENT.md:60+) matches the justfile's check
tiers (spot-read). DEVELOPMENT.md is otherwise the freshest of the
hand-written surfaces — it reads maintained.

---

## 6. FINDINGS SUMMARY (for fable's judgment)

| ID | Grade | Surface | One line |
|---|---|---|---|
| PF-1 | must | docs/quick-start.md:60 (+ cli.md/ci.md/root help/init header naming) | `testo` alias documented everywhere, provisioned nowhere — first hands-on command fails for a new user |
| PF-2 | should | docs/quick-start.md:52,69-70 | transcript stale vs the 16-item suite (claims 13) |
| PF-3 | should | docs/guides/tui.md:27-49 | dashboards documented as placeholder (code: full screen); `:storage` view undocumented |
| PF-4 | must | docs/reference/query-language.md:5 | RSQL reference is a TODO stub; 4 pages + nav + the B3 handoff land on it |
| PF-5 | nice | DEVELOPMENT.md:9 | stale `cmd/testorama/groups.go` path |
| PF-6 | nice | docs/send-results/cli.md:100 | "~46 MB" fat binary is 56.2 MB stripped at HEAD |
| PF-7 | nice | internal/commands/upload.go:234 | thin binary narrates "testorama upload: …" (shared prefix baked in) |

Cross-block ledger: B3→B6 filter-semantics docs NOT STARTED (blocked
on PF-4's page); B4→B6 tracker allowlist DONE (issue-trackers.md:
120-123), mode-none proxy/tripwire warnings PARTIAL (auth.md:8-15
covers the boot refusal + preference order; no deployment-modes
page, no tripwire caveat).

The strong base underneath: exit-code law holds under every probe;
the error messages name remedies; the generated reference chain
(binary -h → docs) makes the biggest docs surface drift-proof by
construction; NO_COLOR/dedup/exit-propagation claims are
byte-accurate. The drift is concentrated in the hand-written
onboarding path (quick-start) and the two stubbed/underwritten
pages (query-language, tui).

---

## Round 2 (advisor — opus as the owner's standing fallback; fable limit-bound)

Note: this doc has no round-1 Judgment section. The round-1 grades
are §6's (PF-1 and PF-4 must), and round 2 judges the landed e05e0da
against them. Read: §1/§6 and `git show --stat e05e0da` + the diffs
for `docs/quick-start.md`, `docs/send-results/{ci,cli}.md`,
`internal/commands/progname.go`, `upload.go`, `cmd/testo-client/main.go`,
`cmd/testorama/main.go`. Spot-checks: argv[0] dispatch in
`cmd/testorama/main.go`; the quick-start step zero **executed** line by
line in an interactive bash against `bin/testorama`; the RSQL operator
constants (`internal/query/rsql.go:14-27`) and the boolean/number
literal code (`fields.go:319-333`); **five live filter probes** against
the demo at 127.0.0.1:8670; and a grep for leftover hard-coded
narration.

### Closure of the round-1 items

| ID | State | Evidence |
|---|---|---|
| PF-1 (must) | CLOSED | step zero added (bash/zsh + PowerShell tabs). The docs now say plainly that "aliases belong to your shell — no installer creates one". Executed: `cd bin; export PATH="$PWD:$PATH"; alias testo=testorama; testo run --help`, which prints `usage: testorama run …`. `testo init --print` prints the starter file. The root help now says `'testorama init'`. |
| PF-2 | CLOSED | the transcript was rewritten to the 16-item suite (`3 failed, 12 passed, 1 skipped` → `passed=12 failed=2 broken=1 skipped=1 total=16`), with an honest `flaky=0` note ("rerun a few times to catch it"). |
| PF-3 | CLOSED (tui.md +13; not re-read line by line) | |
| PF-4 (must) | CLOSED | query-language.md is a real 200-line reference (below). |
| PF-5 | CLOSED | DEVELOPMENT.md:9 → `internal/commands/full/groups.go`. |
| PF-6 | CLOSED | "~56 MB — grows with the embedded viewer and UI" (the hedge was taken). |
| PF-7 | MOSTLY CLOSED (B6R2-02) | |

### Round-2 questions

**Alias mechanism: honest? Yes.**
The binary has no argv[0] dispatch (`main.go:132`'s `case "testo"`
is the old group path, not a name switch). So the three documented
provisioning forms (shell alias, `mv … /usr/local/bin/testo`, symlink)
all behave identically to `testorama`, and the docs claim nothing
the binary doesn't do. Running it line by line surfaced one real
footgun. Bash expands aliases when it parses a line, so
`alias testo=testorama && testo run …` written as **one** line fails
with "command not found" (I hit this myself in the first attempt). The
docs show separate lines, so they are correct as written.

**B6R2-01 | nice | `docs/send-results/ci.md` (the new provisioning sentence) | CI scripts are non-interactive shells, where bash does not expand aliases at all (`expand_aliases` is off).**
ci.md correctly steers CI to `mv`/symlink, and cli.md says "rename/symlink
the binary in CI". But neither says *why* an alias won't work there,
and someone copying the quick-start's `alias` line into a CI
`script:` block will get `testo: command not found`. Fix: one clause
in ci.md, "an `alias` does not work in CI scripts (non-interactive
shells don't expand aliases); use the symlink."

**RSQL reference vs the grammar: holds.**
- The operator table (`==`, `!=`, `=gt=`/`=ge=`/`=lt=`/`=le=`,
  `=in=`/`=out=`, `=isnull=`, `~=`) matches `rsql.go`'s constant set
  exactly. The table claims no extra operators (no `=like=`/`=re=`).
- Literal laws, verified in code and **live**:
  - Booleans "`true`/`false` (also `1`/`0`)" match `fields.go:331-333`.
  - Numbers: "strict finite decimal; `inf`/`nan`/hex-float → 400".
    `fields.go:319` notes that ParseFloat would accept them and the
    code refuses. Live: `total=ge=inf` gives **400** "needs a finite
    decimal number, got "inf"".
  - "Dates refuse `=in=`/`=out=`". Live: `created=in=(2026-11-01)`
    gives **400** "date fields do not support =in=/=out=; use ranges".
  - "Closed vocabularies … 400 naming the valid choices". Live:
    `verdict==bogus` gives **400** "want one of passed|failed|uns…";
    `verdict==failed` gives 200.
  - The property `=isnull=` law: live `ci.exit_code=isnull=false`
    returns 200, with an empty set on the demo (no run carries the key).
    That is consistent with the documented inner-join law; it is not a
    positive test.
- The B3→B6 handoff content (string-equality ruling, `=isnull=` on
  properties, the `x=ge=5;x=le=5` vs `x==5` asymmetry, the
  confirmed-type override) is all present in "Properties (any other
  key)". The §1.2 B3→B6 ledger row goes from NOT STARTED to DONE.

**Progname mechanism: completeness.**

**B6R2-02 | nice | `internal/commands/{run.go:135,watch.go:115,upload.go:224,credstore.go:155,logging.go:51}` + `run.go:132` | the setter covers the lane narration (27 sites), but six shared lines still bake the binary name.**
The config-warning echo `"testorama: %s"` appears in all three lanes,
plus the credstore note and the bad-`TESTORAMA_LOG_FORMAT` warning.
Under `testo-client`, these still name the other binary, which is the
exact PF-7 class. Also `run.go:132` wraps errors as `"testo run: %w"`
(a third spelling). `full/urlsource.go:274`'s literal is correct by
construction, because only the fat binary reaches it. Fix: route the
five warnings through `progName`, align the error wrap, and add one
`thin_test.go` assertion that a thin-binary run's stderr contains no
`testorama` substring. No test pins `SetProgName` today (grep: zero
hits in `cmd/testo-client/thin_test.go` and `internal/commands/*_test.go`).
FABLE-DECIDED: nice. These are warning paths (a malformed config or
env), not the happy-path narration PF-7 caught.

**B6R2-03 | nice | `cmd/testorama/main.go` root footer vs `init --print` header | vocabulary split.**
The root help now says `'testorama init'`, while the starter file's
own header still says "Generated by `testo init`" (and the
`_docs-cli` reference renders `testo init`). Both work once the alias
exists, so neither is broken. Pick one spelling for the
generated-by line; the binary's own name is the safe one, since the
file can exist before any alias does.

### New holes opened by the fixes
- `progName + " upload: " + format` puts the name into the format
  string. It is safe, because the name is a compile-time constant from
  two call sites, but `fmt.Fprintf(os.Stderr, "%s upload: "+format, …)`
  is the idiom that can't regress if the setter ever takes user input.
  Not graded.
- The quick-start's Docker note ("the container is only the server;
  download the release archive") is correct, and it's the right place
  for it.
- No new hole in the RSQL page. Its live claims held on all five
  probes.

VERDICT: HAPPY (round 2). PF-1 and PF-4 are closed and verified:
step zero runs as written, the operator table matches the grammar,
and three literal laws were confirmed live. Carried nices: B6R2-01
(why the alias fails in CI), B6R2-02 (the six remaining hard-coded
names + a thin-binary pin), and B6R2-03 (one init spelling).
