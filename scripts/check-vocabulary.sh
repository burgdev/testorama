#!/usr/bin/env bash
# check-vocabulary.sh — the vocabulary gate behind AGENTS.md law 1
# ("testrun / testcase everywhere; the L-word does not exist").
#
# Law: grep -ri launch over the tracked tree and the untracked files git
# does not ignore (a lane's new files, before they are added), minus
# archive/ _work/ node_modules/ _site/ vendor/ (and build output), must
# find NOTHING outside the allowlist below. Every allowlist entry carries
# its reason
# and its owner; an entry dies when its reason does (archived changes
# drop out via the archive/ exclusion on their own).
#
# Usage: bash scripts/check-vocabulary.sh   (exit 0 = clean; 1 = hits)
set -euo pipefail
if git rev-parse --show-toplevel >/dev/null 2>&1; then
  cd "$(git rev-parse --show-toplevel)"
  # core.quotePath=false: a non-ASCII name would otherwise print C-quoted
  # ("x/\303\274ber.md"), fail the -f test below and never be checked
  # (fix-repo-layout's I1; check-layout.sh carries the same token).
  list_files() { git -c core.quotePath=false ls-files --cached --others --exclude-standard; }
else
  # No git repo (e.g. the committed-tree battery's `git archive` extract):
  # walk the tree, same exclusions, text files only.
  cd "$(dirname "$0")/.."
  list_files() { find . -type f -not -path '*/.git/*' | sed 's|^\./||'; }
fi

# The allowlist: path-substring|content-substring|reason. A hit survives
# only when BOTH the path and the line content match one entry.
#
# Keep this list SHORT — a growing allowlist is a drifting vocabulary.
ALLOW=(
  # The gate exempts ITSELF (empty content pattern = whole file): its
  # law comment, allowlist entries and grep call legitimately name what
  # they ban — same standing as the AGENTS.md law lines below.
  'scripts/check-vocabulary.sh||the gate names what it bans'
  'AGENTS.md|the word "launch"|the law statement names what it bans'
  'AGENTS.md|"launch" does not|the law statement names what it bans (the reworded law-1 line; the pre-fix-round pattern above stays for history)'
  'AGENTS.md|grep -ri launch|the law statement quotes its own gate command'
  'web/STYLEGUIDE.md|"launch" does not|the copy-law statement names what it bans (the AGENTS.md law-line class; landed with S2 37f8b113 without an entry — the gate was red at HEAD, repaired by the S3 fix round)',
  'cmd/devtool/common.go|// "launch".|the devtool file-header law statement names what it bans (landed 49239b10 without an entry — PRE-EXISTING failing flagged by the fix-report-overview retro lane; the AGENTS.md law-line class)'
  'web/tests/journey/parity-capture.mjs|chromium.launch|Playwright API call — the one legitimate code use (add-review-hygiene task 4)'
  'web/tests/journey/defects-surfaces-capture.mjs|chromium.launch|Playwright API call — the fix-defects-surfaces evidence capture (the popup open at both rail tiers + the filter in use; the parity-capture class)'
  'web/tests/journey/tree-window-capture.mjs|chromium.launch|Playwright API call: the evidence pair of the windowed report tree (improve-web-performance, the viewer-cookie-capture class)'
  'web/tests/journey/late-parts-capture.mjs|chromium.launch|Playwright API call: the evidence pair of the late parts (improve-web-performance lot 2, the viewer-cookie-capture class)'
  'web/tests/journey/early-request-capture.mjs|chromium.launch|Playwright API call: the pixel-identical pair of the early request (improve-web-performance lot 3, the viewer-cookie-capture class)'
  'web/tests/journey/viewer-cookie-capture.mjs|chromium.launch|Playwright API call — the report viewer session cookie evidence capture (fix-report-viewer-session-cookie: the refused-session state and the loop before it, both sides by one recipe)'
  'web/.lane-capture.mjs|chromium.launch|Playwright API call — the run-totals lane capture harness (b107a42, committed without an entry; flagged to the orchestrator — the parity-capture class)'
  'web/.lane-zoom.mjs|chromium.launch|Playwright API call — the run-totals lane zoom harness (b107a42, same class)'
  'web/.lane-sweep.mjs|chromium.launch|Playwright API call — the run-totals lane sweep harness (b107a42, same class)'
  'web/tests/security/playwright.config.ts|launchOptions|Playwright API option — the same legitimate code-use class as chromium.launch (browser config, not product vocabulary)',
  'docs-site/pnpm-lock.yaml|launch-editor|the npm lockfile pins the launch-editor dev-server package (machine artifact from the Docusaurus toolchain, not prose; pre-existed fix-docs-quality at HEAD 6f6a8778)'
  'evidence/sweep/audit.mjs|chromium.launch|Playwright API call — the ux-architecture-audit sweep harness (evidence scripts, not product copy)'
  'evidence/sweep/sweep.mjs|chromium.launch|Playwright API call — the fix-one-shell sweep harness (audit.mjs pointed at the scratch server, same class)'
  'scripts/screenshot-sweep.mjs|chromium.launch|Playwright API call — the fable Block 0 evidence sweep (same class as the audit/fix-one-shell harnesses: browser automation, not product copy)'
  'scripts/screenshot-composite.mjs|chromium.launch|Playwright API call — the audit compositor (add-frontend-audit composite step; the sweep class: browser automation, not product copy)'
  'scripts/ui-sheets.mjs|chromium.launch|Playwright API call: the cross-surface sheets compositor of a sweep run (add-ui-page-anatomy task 1.8; the audit compositor class: browser automation, not product copy)'
  'scripts/docs-screenshots.mjs|chromium.launch|Playwright API call — the docs screenshots generator (the same Playwright class as the sweep)'
  'scripts/docs-mobile-check.mjs|chromium.launch|Playwright API call — the docs mobile check, the built site at phone widths (fix-docs-mobile-overflow; the same Playwright class as the sweep)'
  'scripts/docs-hit-check.mjs|chromium.launch|Playwright API call — the docs hit-area check, every Copy button’s hit area 44 by 44 under a coarse pointer at the default and a 14 px root (fix-docs-copy-button-floor; the same Playwright class as the sweep)'
  'web/tests/journey/nav-geometry-capture.mjs|chromium.launch|Playwright API call — the nav evidence capture (the parity-capture class)'
  'web/tests/journey/meta-tab-capture.mjs|chromium.launch|Playwright API call — the meta-tab evidence capture (the parity-capture class)'
  'web/tests/visual/capture-focus.mjs|chromium.launch|Playwright API call — the S1b focus evidence capture (add-design-system task 1b.9; the parity-capture class)'
  'web/tests/visual/capture-idb2-sheets.mjs|chromium.launch|Playwright API call — the improve-dashboards-2 design-11 evidence capture (task 6.2; the parity-capture class)',
  'web/tests/visual/capture-idb2-fix3.mjs|chromium.launch|Playwright API call — the improve-dashboards-2 fix round 3 evidence capture (the F1, F4 and zen seven-board sheets of the final code review; the parity-capture class)',
  'web/tests/visual/capture-idb2-fix4.mjs|chromium.launch|Playwright API call — the improve-dashboards-2 fix round 4 evidence capture (the O3-B, F-OP-2, F-OP-3 and F-OP-4 sheets of the opus UI review; the parity-capture class)',
  'web/tests/visual/capture-idb2-fix5.mjs|chromium.launch|Playwright API call — the improve-dashboards-2 fix round 5 evidence capture (the F-SPOT-1 and F-SPOT-2 sheets of the round-4 spot check: the status route under three levels, the two-ring donut; the parity-capture class)',
  'web/tests/visual/capture-idb2-fix6.mjs|chromium.launch|Playwright API call — the improve-dashboards-2 fix round 6 evidence capture (the previous lane’s R-1: the no value mute at any depth of three levels, in every form that mutes; the parity-capture class)',
  'web/scripts/evidence-zai.mjs|chromium.launch|Playwright API call — the fix-report-overview visual evidence builder (landed f9738d79 without an entry — the retro round adds it; the parity-capture class)'
  'web/scripts/evidence-zai-timing.mjs|chromium.launch|Playwright API call — the fix-report-overview reload-timing proof (landed f9738d79 without an entry — the retro round adds it; the parity-capture class)'
  'web/tests/journey/prefs-after-capture.mjs|chromium.launch|Playwright API call — the preferences journey evidence capture (landed 01082288 without an entry — PRE-EXISTING failing flagged by the fix-report-overview retro lane; the parity-capture class)'
  'web/tests/journey/scale-pairs-capture.mjs|chromium.launch|Playwright API call — the scale-pairs journey evidence capture (landed 01082288 without an entry — PRE-EXISTING failing flagged by the fix-report-overview retro lane; the parity-capture class)'
  'web/tests/visual/capture-pairs.mjs|chromium.launch|Playwright API call — the S1b visual pairs capture (add-design-system; the parity-capture class)'
  'web/tests/journey/reference-cli.ts|chromium.launch|Playwright API call - the reference the scale recipe times before the family runs, and records (improve-web-performance task 5.0; the parity-capture class)'
  'web/tests/live/sections-capture.mjs|chromium.launch|Playwright API call — the S-L live sections capture (landed 76eeed86 without an entry — PRE-EXISTING failing flagged by the fix-mobile-prefs-settings lane gate; the parity-capture class)'
  'openspec/changes/redo-docs/|launch|the audit change names the vocabulary gate in its prose (gates section); dies when the change archives'
  'openspec/specs/api-vocabulary/spec.md|/launches|the retired upstream path IS the 404 contract (spec data, not prose)'
  'openspec/FOLLOWUPS.md|launch gate|historical ledger line naming this task; dies when the ledger closes to a pointer (task 11)'
  'openspec/changes/add-review-hygiene/|launch|this change quotes its own ledger item verbatim (user law: spec content)'
  'openspec/changes/add-security-gates/|SaaS launch|active lane prose — that lane rewords or archives; entry then dies'
  'internal/commands/full/query.go|browser launcher|CLI fallback message — out of add-review-hygiene zone; owner rewords to "browser opener" and deletes this entry'
  'justfile|the dir is the launch|demo-recipe comment — shared wiring, out of zone; owner rewords and deletes this entry'
)

excluded='(^|/)(archive|_work|node_modules|_site|vendor)(/|$)|^web/dist/|(^|/)\.venv(/|$)|\.min\.(js|css)$'
status=0
checked=0
while IFS= read -r f; do
  [ -f "$f" ] || continue
  checked=$((checked+1))
  while IFS=: read -r _num text; do
    ok=0
    for entry in "${ALLOW[@]}"; do
      IFS='|' read -r path_sub content_sub _reason <<<"$entry"
      if [[ "$f" == *"$path_sub"* && "$text" == *"$content_sub"* ]]; then
        ok=1
        break
      fi
    done
    if [[ $ok -eq 0 ]]; then
      echo "vocab: ${f}:${text}" >&2
      status=1
    fi
  done < <(grep -inI 'launch' "$f" 2>/dev/null || true)
done < <(list_files | grep -vE "$excluded")

# An empty file list is a BROKEN GATE, not a clean one (the original bug:
# git ls-files silently failed in no-git git-archive extracts and the
# loop checked nothing while printing OK).
if [[ $checked -lt 10 ]]; then
  echo "vocab: only $checked file(s) walked — the file source is broken (git missing? run from the repo or an extract), refusing to pass" >&2
  exit 1
fi
if [[ $status -ne 0 ]]; then
  echo "vocab: the L-word appears outside the allowlist — reword the prose (testrun/testcase everywhere) or extend scripts/check-vocabulary.sh WITH a reason" >&2
  exit 1
fi
echo "vocab: OK — $checked files walked, no stray L-word outside the ${#ALLOW[@]} allowlisted legitimate uses"
