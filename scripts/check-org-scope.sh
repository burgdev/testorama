#!/usr/bin/env bash
# check-org-scope.sh — the org-scope SQL lint (openspec add-security-gates
# tasks 4.7/4.9, tenancy-isolation spec "Org-scope SQL lint", design D7):
# a missing tenant predicate is VALID SQL — no scanner finds it; this pass
# does. Crude but deterministic and fast; the route matrices catch what it
# misses (D7).
#
#   1. Derive the tenant-owned tables from the SCHEMA (migrations): every
#      table whose CREATE TABLE carries an org_id or project_id column
#      (org_id landed with add-orgs-tenancy — task 4.9's wiring).
#   2. Fail when an sqlc query (internal/db/queries/*.sql) or a
#      migration-defined view reads/writes one of those tables without a
#      tenant predicate — org_id or project_id in the WHERE/JOIN or the
#      INSERT column list — unless the statement carries a
#      `-- tenancy: global — <reason>` marker.
#   3. Print the "global queries" summary (every marked statement with its
#      reason) either way.
#
# Usage: bash scripts/check-org-scope.sh   (exit 0 = clean, 1 = offenders)
set -uo pipefail
cd "$(dirname "$0")/.."

MIGRATIONS_DIR=internal/db/migrations
QUERIES_DIR=internal/db/queries

# --- 1. tenant-owned tables, derived from the schema -------------------------
# awk state machine over the DDL: inside a CREATE TABLE body, a column line
# starting with org_id/project_id marks the table tenant-owned.
tenant_tables=$(awk '
  BEGIN { in_table = 0 }
  /CREATE TABLE/ {
    if (match($0, /CREATE TABLE[[:space:]]+(IF NOT EXISTS[[:space:]]+)?[`]?[A-Za-z0-9_.]+[`]?/)) {
      s = substr($0, RSTART, RLENGTH)
      sub(/^CREATE TABLE[[:space:]]+/, "", s)
      sub(/^IF NOT EXISTS[[:space:]]+/, "", s)
      gsub(/[`]/, "", s)
      table = s
      in_table = 1
    }
    next
  }
  in_table && /^\)/ { in_table = 0; next }
  in_table && /^[[:space:]]*(org_id|project_id)[[:space:]]/ { print table }
' "$MIGRATIONS_DIR"/*.sql | sort -u)

if [ -z "$tenant_tables" ]; then
  echo "org-scope: no tenant-owned tables derived from $MIGRATIONS_DIR — the schema walk is broken" >&2
  exit 1
fi
table_re=$(printf '%s\n' "$tenant_tables" | paste -sd'|' -)

# --- 2. the lint proper -------------------------------------------------------
# statements: emit "FILE<TAB>STMT" chunks split on ; with the leading
# comment lines attached (the marker + the sqlc -- name: header). Chunk
# newlines are encoded as \x01 (bash `read` stops at real newlines —
# the first cut of this lint silently read only each chunk's first
# line and passed everything; the encoding keeps statements whole).
statements() { # file
  awk -v file="$1" '
    BEGIN { chunk = "" }
    {
      line = $0
      if (line ~ /^[[:space:]]*--/ || line ~ /^[[:space:]]*$/) {
        chunk = chunk line "\001"
        next
      }
      while ((i = index(line, ";")) > 0) {
        chunk = chunk substr(line, 1, i - 1) "\001"
        gsub(/\001+$/, "\001", chunk)
        if (chunk != "\001") printf "%s\t%s\n", file, chunk
        chunk = ""
        line = substr(line, i + 1)
        sub(/^[[:space:]]+/, "", line)
      }
      chunk = chunk line "\001"
    }
    END {
      gsub(/[[:space:]\001]/, "", chunk)
      if (chunk != "") printf "%s\t%s\n", file, chunk
    }
  ' "$1"
}

# check_chunk: one statement — tenant tables touched? predicate or marker?
check_chunk() { # file stmt
  file=$1; stmt=$2
  # real newlines back (see statements)
  stmt=${stmt//$'\x01'/$'\n'}
  # touched tenant tables: FROM/JOIN/INTO/UPDATE <table>
  touched=$(printf '%s' "$stmt" | grep -oiE '(FROM|JOIN|INTO|UPDATE)[[:space:]]+[`]?[A-Za-z0-9_.]+[`]?' \
    | awk '{ print $2 }' | gsub_quoted | sort -u | grep -xE "$table_re" || true)
  [ -z "$touched" ] && return 0
  # marker: -- tenancy: global — <reason> (reason required). Here-strings, never
  # a pipe into `grep -q`: under pipefail the writer's SIGPIPE reads as a miss.
  if grep -qE '^[[:space:]]*--[[:space:]]*tenancy:[[:space:]]*global[[:space:]]*[—-]+[[:space:]]*[^[:space:]].+' <<<"$stmt"; then
    reason=$(printf '%s' "$stmt" | grep -oE -- '--[[:space:]]*tenancy:[[:space:]]*global[[:space:]]*[—-]+[[:space:]]*.*' | head -1 | sed -E 's/^[[:space:]]*--[[:space:]]*tenancy:[[:space:]]*global[[:space:]]*[—-]+[[:space:]]*//')
    name=$(printf '%s' "$stmt" | grep -oE '\-\-[[:space:]]*name:[[:space:]]*[A-Za-z0-9_]+' | head -1 | sed -E 's/.*name:[[:space:]]*//')
    [ -z "$name" ] && name=$(printf '%s' "$stmt" | grep -oiE 'CREATE[[:space:]]+VIEW[[:space:]]+[A-Za-z0-9_.]+' | awk '{print $3}')
    globals+=("$file :: ${name:-<unnamed>} — $reason")
    return 0
  fi
  # predicate: org_id or project_id anywhere in the statement (WHERE/JOIN/
  # ON/USING or an INSERT column list) — crude by design (D7).
  if grep -qwE 'org_id|project_id' <<<"$stmt"; then
    return 0
  fi
  name=$(printf '%s' "$stmt" | grep -oE '\-\-[[:space:]]*name:[[:space:]]*[A-Za-z0-9_]+' | head -1 | sed -E 's/.*name:[[:space:]]*//')
  [ -z "$name" ] && name=$(printf '%s' "$stmt" | grep -oiE 'CREATE[[:space:]]+VIEW[[:space:]]+[A-Za-z0-9_.]+' | awk '{print $3}')
  offenders+=("$file :: ${name:-<unnamed>} — touches tenant table(s): $(printf '%s' "$touched" | paste -sd, -); no org_id/project_id predicate and no 'tenancy: global' marker")
}

# strip backticks sqlite-style quoting for table names
gsub_quoted() { sed -E 's/^[`]+|[`]+$//g'; }

declare -a offenders=()
declare -a globals=()

for f in "$QUERIES_DIR"/*.sql; do
  [ -f "$f" ] || continue
  while IFS=$'\t' read -r file stmt; do
    check_chunk "$file" "$stmt"
  done < <(statements "$f")
done

# migration-defined views ride the same check (spec: "a migration-defined
# view that reads or writes a tenant-owned table").
for f in "$MIGRATIONS_DIR"/*.sql; do
  while IFS=$'\t' read -r file stmt; do
    grep -qiE 'CREATE[[:space:]]+(OR[[:space:]]+REPLACE[[:space:]]+)?VIEW' <<<"$stmt" || continue
    check_chunk "$file" "$stmt"
  done < <(statements "$f")
done

# --- 3. verdict + summary -----------------------------------------------------
ntt=$(printf '%s\n' "$tenant_tables" | wc -l)
echo "org-scope: $ntt tenant-owned tables derived from the schema ($MIGRATIONS_DIR)"
if [ "${#globals[@]}" -gt 0 ]; then
  echo "org-scope: global queries (marked, with reason):"
  for g in "${globals[@]}"; do echo "  - $g"; done
fi
if [ "${#offenders[@]}" -gt 0 ]; then
  echo "org-scope: FAIL — statements touching tenant tables without a tenant predicate:" >&2
  for o in "${offenders[@]}"; do echo "  - $o" >&2; done
  echo "org-scope: add the org_id/project_id predicate, or a '-- tenancy: global — <reason>' marker with a real reason" >&2
  exit 1
fi
echo "org-scope: PASS — every query over tenant tables carries a tenant predicate or a reasoned global marker"
