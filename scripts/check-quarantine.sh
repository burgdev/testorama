#!/usr/bin/env bash
# check-quarantine.sh: the quarantine gate behind law L7 (openspec
# add-test-strategy, design 7.4, RULING R3): "no red stays without a
# disposition".
#
# A QUARANTINE is the form that RUNS the test and FAILS the run when the
# test passes: Playwright's `test.fail(` (the journeys, web/tests/**),
# vitest's `it.fails(` / `test.fails(` (the specs, web/tests/**/*.spec.ts
# and web/src/**/*.spec.ts). `test.fixme` and `.skip(` are NOT a
# quarantine: they skip the test, so it can never report the unexpected
# pass that lifts the quarantine (the self-expiry the ruling promises).
#
# The forms are read the way the runners read them (the fix round's two
# surviving mutants, M13 and M14): a horizontal blank before the
# parenthesis is the same call (`test.fail (` is `test.fail(`), and the
# DESCRIBE form of fixme (`test.describe.fixme(`) is the same skip, one
# annotation that skips every test in its group. The re-check found one
# more form the gate could not see, vitest's conditional skip
# (`it.skipIf(cond)(`), in use in the tree. Each grep below tolerates
# the blanks; the skip grep names both fixme forms, `skipIf`, the
# `skip.each` form and `todo`, which skips the same way. A skip is never
# counted as an expected-failure annotation: the count stays the count
# of the forms that RUN the test.
#
# Law: every expected-failure annotation carries a marker comment
# DIRECTLY ABOVE it (one contiguous `//` or `/* */` block) that holds
# all three:
#   the word  QUARANTINE
#   a line    Reason: <why the test is red>
#   a line    Owner:   <the change that lifts it>
# and no skip (`test.fixme(`, `.skip(`, `skipIf(`, `skip.each(`,
# `todo(`) carries that marker (a skip is not a quarantine). The count
# is printed.
#
# Keep this list SHORT: an entry dies when its reason does (the
# vocabulary gate's rule, scripts/check-vocabulary.sh): the ledger of
# record is design 7.1's table until each row is lifted.
#
# Usage: bash scripts/check-quarantine.sh   (exit 0 = clean; 1 = a violation
# or a broken file source (an empty or truncated walk never passes)
set -euo pipefail
cd "$(dirname "$0")/.."

# A walk shorter than this is a BROKEN GATE, not a clean one (law L4's
# vacuous-pass class: the tree has 266 specs today; a missing web/ walks
# nothing and must not print OK).
MIN_SPEC_FILES=200

mapfile -t spec_files < <(find web/tests web/src -type f -name '*.spec.ts' -not -path '*/node_modules/*' 2>/dev/null | sort)
if [[ ${#spec_files[@]} -lt $MIN_SPEC_FILES ]]; then
  echo "quarantine: only ${#spec_files[@]} spec file(s) under web/tests + web/src: the file source is broken (run from the repo or an extract), refusing to pass" >&2
  exit 1
fi

status=0
count=0

# the comment block directly above file:line, as one string (empty when
# the line above is code)
comment_block_above() {
  local file="$1" line="$2" out="" l text
  l=$((line - 1))
  while [[ $l -ge 1 ]]; do
    text="$(sed -n "${l}p" "$file")"
    if [[ "$text" =~ ^[[:space:]]*(//|/\*|\*|\*/) ]]; then
      out="${text}"$'\n'"${out}"
      l=$((l - 1))
    else
      break
    fi
  done
  printf '%s' "$out"
}

# the two fields are matched ON THEIR OWN LINE: horizontal blanks only
# between the label and its first character (a `[[:space:]]` there would
# span the newline and let the next comment line feed an empty field
# (the mutant that slipped past the first draft)
has_marker()   { [[ "$1" == *QUARANTINE* ]]; }
has_reason()   { [[ "$1" =~ Reason:[[:blank:]]*[^[:space:]] ]]; }
has_owner()    { [[ "$1" =~ Owner:[[:blank:]]*[^[:space:]] ]]; }

check_annotation() {
  local file="$1" line="$2" text="$3" block
  block="$(comment_block_above "$file" "$line")"
  count=$((count + 1))
  if ! has_marker "$block" || ! has_reason "$block" || ! has_owner "$block"; then
    echo "quarantine: ${file}:${line}: an expected-failure annotation without its marker (QUARANTINE + Reason: + Owner: on the comment block directly above): ${text#"${text%%[![:space:]]*}"}" >&2
    status=1
  else
    echo "quarantine: ${file}:${line}: expected-failure annotation with its reason and owner"
  fi
}

check_skip() {
  local file="$1" line="$2" text="$3" block
  block="$(comment_block_above "$file" "$line")"
  if has_marker "$block"; then
    echo "quarantine: ${file}:${line}: a skip carries the QUARANTINE marker: a skip is not a quarantine (use the form that runs the test and fails on its unexpected pass): ${text#"${text%%[![:space:]]*}"}" >&2
    status=1
  fi
}

# The expected-failure forms: the journeys and every ts under web/tests
# (Playwright), the specs under web/tests and web/src (vitest).
while IFS=: read -r file line text; do
  check_annotation "$file" "$line" "$text"
done < <(grep -rnE --include='*.ts' '\btest\.fail[[:blank:]]*\(' web/tests 2>/dev/null || true)
while IFS=: read -r file line text; do
  check_annotation "$file" "$line" "$text"
done < <(grep -nE '\b(it|test)\.fails[[:blank:]]*\(' "${spec_files[@]}" 2>/dev/null || true)

# A skip is never a quarantine: both fixme forms, `.skip(` and its
# `skipIf` / `skip.each` forms, `todo(`; a blank before the parenthesis
# is the same call.
while IFS=: read -r file line text; do
  check_skip "$file" "$line" "$text"
done < <(grep -rnE --include='*.ts' '\btest\.(describe\.)?fixme[[:blank:]]*\(|\.(skip(If|\.each)?|todo)[[:blank:]]*\(' web/tests web/src 2>/dev/null | grep -v 'scripts/check-quarantine.sh' || true)

if [[ $status -ne 0 ]]; then
  echo "quarantine: a red without a lawful disposition: give the annotation its marker (QUARANTINE, Reason:, Owner: directly above it) or lift it (scripts/check-quarantine.sh)" >&2
  exit 1
fi
echo "quarantine: OK, $count expected-failure annotation(s), each with its reason and owner; ${#spec_files[@]} spec files walked"
