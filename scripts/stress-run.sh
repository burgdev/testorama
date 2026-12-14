#!/usr/bin/env bash
# stress-run.sh: run one command under N busy-loop CPU hogs (the
# saturated-box rig of the test strategy; openspec add-test-strategy,
# design 4.2) and print the load it produced: CPU busy percent over the
# run (from /proc/stat), the peak count of runnable tasks (/proc/loadavg,
# 4th field) as a RUNNING MAXIMUM sampled every 0.5 s, the load average
# at both ends and the command's exit code.
#
# Usage: TMPDIR=$HOME/.tmp-ci bash scripts/stress-run.sh N <command...>
#   N: the hog count, 1 to `nproc`. The contract is one hog per core, so
#   a larger N is refused with the usage line (200 forks 200 loops).
#
# What the rig promises (laws L2, L4 and L5) and checks:
# - The hogs' pids are RECORDED (the start line prints them) and ended
#   through a trap on EXIT, INT, TERM and HUP, by pid, never by command
#   line. A recorded pid whose parent is no longer this script is NOT
#   killed (a reused pid would be a stranger's process): skipped with a
#   line, counted neither as a leak nor as ended.
# - After the stop, on every exit path, the RECORDED pids are checked:
#   one still alive is a leak and fails the script (exit 3), whatever
#   the command's exit code was. The leak line names the pid to end.
# - A HOG, AND THE SAMPLER, OUTLIVE THE RIG BY MILLISECONDS, NOT
#   FOREVER: each checks every pass that its parent is still the rig,
#   and exits the moment it is not (see hog_loop below; the sampler
#   does the same each pass, and removes the peak file on that exit).
#   A KILL of the rig itself (kill -9 on its pid, or the OOM killer) is
#   covered by that, and it is the one path no trap can cover, since
#   no trap runs after a KILL. What such a KILL leaves behind is the
#   command only, running in its own group: end it by the pid the
#   command line recorded.
# - The run is ADMITTED on the count of live hogs after the settle
#   sleep, never on system-wide CPU: another lane's load is not this
#   run's hogs. A run whose recorded hogs are not all alive is refused
#   (exit 2): `stress: refused, <k> of <n> hogs alive`.
# - The scratch files are made under TMPDIR with this script's name as
#   the template (two rigs never collide on them): the peak file, and a
#   FIFO held open on fd 3 for the fork-free delay and unlinked at once.
# - THE MECHANISM OF A STOP: the command runs in the BACKGROUND, in its
#   OWN process group (job control, `set -m`: a background child gets a
#   group of its own, led by the pid the shell hands back; the command
#   line prints that pid, and it is the group's id). The rig blocks in
#   `wait "$cmd"`, which a trapped signal interrupts at once. A
#   FOREGROUND child would defer the trap until the child ended: that
#   was the defect (a TERM was served only after the command, an INT was
#   swallowed, a HUP orphaned the command). The trap then FORWARDS the
#   signal to the command's group by its recorded leader pid, waits a
#   stated bound for the leader to end, KILLs a command that outlives
#   the bound (a line says so), and exits 130, 143 or 129 through the
#   same stop as every other exit. The first wait was interrupted: it
#   reports 128+signal, not the command's status, so the trap waits
#   again for the true one. The hogs stay children of the script, in
#   its own group, ended by their recorded pids only.
# - WHY EVERY REAP IS SILENT AND THE POLL FORKS NOTHING: under job
#   control bash reports a background job that died by a signal whenever
#   it next reaps a FOREGROUND child (every `$(...)` does), unless the
#   `wait` that reaped that job ran with its stderr closed. So every
#   `wait` in here carries `2>/dev/null`, nothing forks between a kill
#   and its reap, and the bound's poll reads /proc and the clock with
#   the `read` builtin alone. Without this, bash's "[1] Terminated"
#   lines would sit above the report line.
# - INT reaches the rig only when its own shell did not inherit INT
#   ignored: a NON-interactive shell that backgrounds the rig sets that
#   (POSIX, job control off) and forbids trapping it back. An
#   interactive shell, or `set -m` in the shell that starts it, does
#   not. TERM and HUP are not affected.
#
# Exit codes: the command's own; 2 refused or a bad N (the command did
# not run under the rig, so no report line is printed); 3 a hog leaked
# after the stop; 130, 143, 129 interrupted by INT, TERM, HUP. A log
# without the report line did not run under the rig.
set -u

usage() {
	echo "usage: stress-run.sh N <command...>  (N from 1 to nproc=$(nproc): the hog count, one per core)" >&2
	exit 2
}

[ $# -ge 2 ] || usage
n=$1
case "$n" in ''|*[!0-9]*) usage ;; esac
[ "$n" -ge 1 ] && [ "$n" -le "$(nproc)" ] || usage
shift

tmp="${TMPDIR:-/tmp}"
mkdir -p "$tmp" 2>/dev/null || { echo "stress: cannot use TMPDIR '$tmp'" >&2; exit 2; }
name=$(basename "$0" .sh); name=${name:-stress-run}
peak_file=$(mktemp "$tmp/$name.XXXXXX") || { echo "stress: cannot make the scratch file under '$tmp'" >&2; exit 2; }

# The fork-free delay: a FIFO held open read-write on fd 3 and unlinked
# at once, so `read -r -t 0.1 -u 3` waits a tenth of a second without a
# fork (the open descriptor outlives the name; nothing is left behind).
delay_fifo="$peak_file.fifo"
if ! { mkfifo "$delay_fifo" && exec 3<>"$delay_fifo"; }; then
	rm -f "$peak_file" "$delay_fifo"
	echo "stress: cannot make the delay pipe under '$tmp'" >&2
	exit 2
fi
rm -f "$delay_fifo"

hogs=() # the recorded pids. Never cleared: the check reads them after the stop.
strangers=() # recorded pids the stop found not to be its own children: not killed, not counted.
monitor=""
cmd="" # the command's leader pid: the pid the shell handed back, and its process group's id.
admitted=0
rc=0
leak=0
BOUND=5 # seconds; the comment above forward() says what it proves and the quiet time

cpu_line() {
	read -r _ user nice system idle iowait irq softirq steal _ < /proc/stat
	echo "$((user + nice + system + irq + softirq + steal)) $((user + nice + system + idle + iowait + irq + softirq + steal))"
}

# /proc/<pid>/stat with the `read` builtin (no fork). The command name
# may hold spaces and brackets, so the fields are read after the last
# ") ": state ppid pgrp ... . Returns 1 when the pid is gone.
pid_stat() {
	local line rest
	PID_STATE='' PID_PARENT='' PID_PGRP=''
	read -r line 2>/dev/null <"/proc/$1/stat" || return 1 # stderr closed first: the redirection itself is what fails on a reaped pid
	rest=${line##*) }
	PID_STATE=${rest%% *}
	rest=${rest#* }
	PID_PARENT=${rest%% *}
	rest=${rest#* }
	PID_PGRP=${rest%% *}
}

# Alive means running: the pid exists and is not a zombie waiting to be
# reaped (a hog that died unwaited keeps its pid until the script reaps it).
hog_alive() {
	kill -0 "$1" 2>/dev/null || return 1
	pid_stat "$1" || return 1
	[ -n "$PID_STATE" ] && [ "$PID_STATE" != Z ]
}

is_stranger() {
	local pid
	for pid in "${strangers[@]}"; do [ "$pid" = "$1" ] && return 0; done
	return 1
}

# The one way a hog ends: by its recorded pid (TERM, then the reap).
# Nothing else ends them, and nothing counts them by command line.
# The parent checks come first, then every kill, then every reap: a
# recorded pid whose parent is no longer this script is not killed (a
# reused pid would be a stranger's process; the line names it, and the
# leak check counts it neither as a leak nor as ended), and nothing forks
# between a kill and its reap (the header says why).
stop_hogs() {
	local pid
	[ "${#hogs[@]}" -gt 0 ] || return 0
	for pid in "${hogs[@]}"; do
		if pid_stat "$pid" && [ "$PID_PARENT" != "$$" ]; then
			echo "stress: hog $pid is no longer this script's child (parent $PID_PARENT): not killed, not counted" >&2
			strangers+=("$pid")
		fi
	done
	for pid in "${hogs[@]}"; do is_stranger "$pid" || kill "$pid" 2>/dev/null; done
	for pid in "${hogs[@]}"; do is_stranger "$pid" || wait "$pid" 2>/dev/null; done
}

# Every exit path ends here: the sampler stopped, the hogs stopped, the
# recorded pids checked, the report line (an admitted run only).
# The script's exit status is read BEFORE any other command in here
# (a `local` or a `read` before it would hand back its own status).
# The stop runs whole: a signal landing in here would run its trap
# mid-stop, and that trap's exit would leave a hog behind. The three
# signals are turned off for the rest of the script's life.
finish() {
	rc=$?
	trap '' INT TERM HUP
	local pid busy1 total1 peak
	[ -z "$monitor" ] || { kill "$monitor" 2>/dev/null; wait "$monitor" 2>/dev/null; }
	[ "$admitted" = 1 ] && read -r busy1 total1 < <(cpu_line)
	stop_hogs
	if [ "${#hogs[@]}" -gt 0 ]; then
		for pid in "${hogs[@]}"; do
			is_stranger "$pid" && continue
			if hog_alive "$pid"; then
				echo "stress: LEAK: hog $pid is alive after the stop (end it by this pid)" >&2
				leak=1
			fi
		done
	fi
	if [ "$admitted" = 1 ]; then
		peak=$(cat "$peak_file" 2>/dev/null); peak=${peak:-?}
		echo "stress: cpu-busy=$(( (busy1 - busy0) * 100 / (total1 - total0) ))% peak-runnable=$peak loadavg(start)=$load0 loadavg(end)=$(cut -d' ' -f1-3 /proc/loadavg) rc=$rc"
	fi
	rm -f "$peak_file"
	[ "$leak" = 0 ] || exit 3
	exit "$rc"
}
trap finish EXIT

# THE BOUND on the command's end after a forwarded signal (law L3).
# What it proves: the forwarded signal reached the command's group and
# the command acted on it. The quiet time, measured on this box
# (2026-11-28, three hogs, the box at load 20 to 30 from other lanes):
# `sleep 30` ended inside the poll's resolution, 0.1 s; `just test`,
# signalled 25 s into its Go sweep with 19 processes in its group (just,
# its recipe shell, go and 15 test binaries), ended its leader within
# the same 0.1 s, and the group was empty when the rig was gone. 5 s is
# 50 times that quiet time, and is chosen for what it costs rather than
# for the quiet time: it is the most the hogs may burn after a stop was
# asked for (5 s times N CPU-seconds; the deferred trap cost 12 minutes
# at 20 hogs), while a tree that handles the signal with a cleanup
# before it exits still has room. A command still running when it runs
# out is one that ignores the signal (the oracle is a `trap '' TERM`
# child), and is KILLed. The poll reads the clock, not a count of
# passes, so a loaded box does not stretch it.

# What a signal to the rig's own pid does (INT, TERM, HUP): the signal
# is forwarded to the command's group by its recorded leader pid, the
# command gets BOUND seconds to end, then the rig exits through finish
# with the signal's code. The traps are turned off first: the stop is
# the same for all three signals, and a second one landing in here would
# run its trap mid-stop and leave a hog. Nothing in here forks between
# the forward and the reap: the poll is the `read` builtin on /proc and
# on the FIFO (the header says why).
forward() { # $1: the signal's name; $2: the code the rig exits with
	local sig=$1 code=$2 start cand status tenths
	trap '' INT TERM HUP
	if [ -z "$cmd" ]; then
		# The signal landed between the spawn and its record: the pid is
		# the last one the shell handed back. A job-control job leads its
		# own group; the sampler's and the hogs' group is the script's.
		cand=${!:-}
		pid_stat "$cand" && [ "$PID_PGRP" = "$cand" ] && cmd=$cand
	fi
	[ -n "$cmd" ] || exit "$code" # the signal came before the spawn: nothing to forward to
	echo "stress: interrupted by $sig: forwarded to the command's group $cmd" >&2
	start=${EPOCHREALTIME/./}
	kill -"$sig" -- "-$cmd" 2>/dev/null
	while pid_stat "$cmd" && [ "$PID_STATE" != Z ] && [ $(( ${EPOCHREALTIME/./} - start )) -lt $((BOUND * 1000000)) ]; do
		read -r -t 0.1 -u 3 _ || :
	done
	if pid_stat "$cmd" && [ "$PID_STATE" != Z ]; then
		echo "stress: the command outlived the bound of ${BOUND}s: KILL sent to its group $cmd" >&2
		kill -KILL -- "-$cmd" 2>/dev/null
	fi
	wait "$cmd" 2>/dev/null
	status=$?
	tenths=$(( (${EPOCHREALTIME/./} - start) / 100000 ))
	printf 'stress: the command ended %d.%d s after the forward, its status %d\n' $((tenths / 10)) $((tenths % 10)) "$status" >&2
	exit "$code"
}
trap 'forward INT 130' INT
trap 'forward TERM 143' TERM
trap 'forward HUP 129' HUP

# ONE HOG: one busy core, and a liveness check on the rig. The inner loop
# is the load: 300 turns of `:` keep the check to every few milliseconds,
# so the hog stays near all user time (measured: 100% of a core, 88% user
# and 12% sys, against 100% user for the bare loop). The check reads the
# hog's own /proc/<pid>/stat with the shell's `read` builtin (no fork)
# and compares its parent with the rig's pid: a hog whose parent is no
# longer the rig exits. The parent, not `kill -0 $rig`: a rig lingering
# as an unreaped zombie still passes `kill -0` (measured: such a hog ran
# on), while the parent changes the moment the rig dies. Measured: a hog
# is gone within 0.1 s of the rig's KILL (the bare loop: alive 2 s later).
hog_loop='while :; do i=0; while [ "$i" -lt 300 ]; do :; i=$((i + 1)); done; read -r s < /proc/$$/stat 2>/dev/null || exit; s=${s##*) }; s=${s#* }; [ "${s%% *}" = "$1" ] || exit; done'

read -r busy0 total0 < <(cpu_line)
for ((i = 0; i < n; i++)); do
	sh -c "$hog_loop" sh "$$" &
	hogs+=($!)
done
sleep 2 # the settle sleep: the hogs reach every core, or they died

live=0
for pid in "${hogs[@]}"; do hog_alive "$pid" && live=$((live + 1)); done
if [ "$live" -lt "$n" ]; then
	echo "stress: refused, $live of $n hogs alive (the command did not run under the rig)" >&2
	exit 2
fi
admitted=1

load0=$(cut -d' ' -f1-3 /proc/loadavg)
runnable0=$(cut -d' ' -f4 /proc/loadavg | cut -d/ -f1)
echo "stress: nproc=$(nproc) hogs=$n pids=${hogs[*]} loadavg(start)=$load0 runnable(now)=$(cut -d' ' -f4 /proc/loadavg)"

# The running maximum starts at the first reading, so a run shorter than
# the sampler's first pass still reports a real count.
case "$runnable0" in ''|*[!0-9]*) runnable0=0 ;; esac
echo "$runnable0" >"$peak_file"
(
	# The sampler is the rig's child. When the rig is KILLed no trap ends
	# it, so each pass it reads its own parent (the read is the builtin,
	# no fork; $$ is still the rig here, $BASHPID the sampler) and ends
	# when the rig is no longer it, removing the peak file on that exit:
	# the one of the two that outlives the other removes it.
	while :; do
		read -r s 2>/dev/null <"/proc/$BASHPID/stat" || exit
		s=${s##*) }; s=${s#* }
		[ "${s%% *}" = "$$" ] || { rm -f "$peak_file"; exit; }
		sample=$(cut -d' ' -f4 /proc/loadavg | cut -d/ -f1)
		case "$sample" in ''|*[!0-9]*) sample=0 ;; esac
		max=$(cat "$peak_file" 2>/dev/null)
		case "$max" in ''|*[!0-9]*) max=0 ;; esac
		[ "$sample" -gt "$max" ] && echo "$sample" >"$peak_file"
		sleep 0.5
	done
) & monitor=$!

# THE COMMAND IN ITS OWN PROCESS GROUP, in the background: job control
# (`set -m`) gives a background child a group of its own, led by the pid
# the shell hands back, and that pid is the group's id, by which the
# traps forward a signal to the whole tree the command grows (`just
# test` runs a recipe shell, go test and node: all in the group). Job
# control rather than `setsid`: `setsid` forks when it is already a
# group leader, so $! would then name a pid that exits at once instead
# of the command's; job control hands back the leader itself, every
# time, and keeps the command in the rig's session. The rig blocks in
# the wait below, and that is what a trapped signal interrupts. The
# sampler and the hogs were started above, in the script's own group,
# and stay children of the script. The wait's stderr is closed: the
# report of a command that died by a signal is the rc in the report
# line, not bash's job notification (the header says why).
set -m
"$@" & cmd=$!
echo "stress: command group=$cmd: $*"
rc=0
wait "$cmd" 2>/dev/null
rc=$?
exit "$rc"
