#!/usr/bin/env bash
# web-workers.sh — the width of the vitest pool for the justfile's web
# gates (openspec fix-micro-2026-12-05-tools, R2; the master's ruling of
# 2026-12-04: "the web lanes' last gate must cap its workers").
#
# Why a cap: vitest's own default is the cores less one (19 on the
# shared 20-core box), so two lanes at their web check read a load of
# 32 and void every timing reading taken beside them (the db-template
# landing train's before reading, twice). The Go cap (the devtool's
# GOMAXPROCS / -p) binds Node by nothing: this is the web gate's own.
#
# The rule, printed as one number on stdout:
#   TESTORAMA_WEB_WORKERS set  → that value: a positive integer, read
#                                base ten (08 is eight, not an octal
#                                error); anything else exits 2 naming
#                                the variable, before any test runs.
#   unset, on a shared box     → half the cores, never fewer than one;
#                                when the one-minute load is above 12,
#                                four (or half the cores, if that is
#                                fewer): the box is already full
#                                (openspec improve-build-time, R3). A
#                                machine without /proc/loadavg counts
#                                as unloaded; TESTORAMA_LOADAVG_FILE
#                                names another file to read (the pin's).
#   unset, under CI            → the cores less one, never fewer than
#                                one: vitest's own run-mode default,
#                                since an ephemeral runner shares
#                                nothing and its gate keeps its time.
#
# The devtool's --uncapped does not lift this cap: the variable is its
# only door. The justfile reads the number once per just invocation
# (web_workers := shell("bash scripts/web-workers.sh")) and passes it to
# every `pnpm run test` as --maxWorkers — without a `--` separator:
# pnpm hands the rest to the script either way, and vitest (cac) would
# read everything after `--` as a file filter.
#
# Usage: bash scripts/web-workers.sh   (the number on stdout; exit 2 = refused)
set -euo pipefail

if [ -n "${TESTORAMA_WEB_WORKERS:-}" ]; then
	w="$TESTORAMA_WEB_WORKERS"
	case "$w" in
	''|*[!0-9]*)
		echo "web-workers: TESTORAMA_WEB_WORKERS must be a positive integer (got '$w')" >&2
		exit 2
		;;
	esac
	w=$((10#$w))
	if [ "$w" -lt 1 ]; then
		echo "web-workers: TESTORAMA_WEB_WORKERS must be >= 1 (got '$TESTORAMA_WEB_WORKERS')" >&2
		exit 2
	fi
	echo "$w"
	exit 0
fi

ncpu=$(nproc)
if [ -n "${CI:-}" ]; then
	w=$((ncpu - 1))
else
	w=$((ncpu / 2))
	loadfile="${TESTORAMA_LOADAVG_FILE:-/proc/loadavg}"
	load=""
	if [ -r "$loadfile" ]; then
		read -r load _ <"$loadfile" || true
	fi
	# in hundredths, base ten: the shell has no fractions
	whole="${load%%.*}"
	frac=""
	case "$load" in *.*) frac="${load#*.}" ;; esac
	frac="${frac}00"
	case "$whole${frac:0:2}" in
	''|*[!0-9]*) ;;
	*)
		if [ -n "$whole" ] && [ $((10#$whole * 100 + 10#${frac:0:2})) -gt 1200 ] && [ "$w" -gt 4 ]; then
			w=4
		fi
		;;
	esac
fi
[ "$w" -ge 1 ] || w=1
echo "$w"
