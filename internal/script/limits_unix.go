//go:build linux || darwin

package script

// limits_unix.go — the child's kernel limits and the handoff into
// them, on the two platforms the sandbox supports (the per-process
// attributes live in rlimit_linux.go and rlimit_darwin.go; everywhere
// else the sandbox fails closed — sandbox_other.go).
//
// THE TOOLCHAIN FACT: go1.27 removed the fork-time Rlimit field from
// syscall.SysProcAttr (stdlib and x/sys/unix alike), so a parent can no
// longer hand a child its limits "between fork and exec". The child
// puts them in force itself as its first action (worker.go: only
// trusted runtime init ran before). The parent verifies them in the
// ready handshake and fails closed.
//
// RLIMIT_NPROC is deliberately NOT set: Linux counts it per real user
// across the whole machine, so on a shared host the fork itself would
// be refused.

import (
	"errors"
	"fmt"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"syscall"
	"time"
	"unsafe"
)

// rlimInfinity is RLIM_INFINITY on every Unix port (all bits set).
const rlimInfinity = ^uint64(0)

type rlimitTarget struct {
	resource   int
	soft, hard uint64
}

// workerLimitTargets: every limit but the address-space ceiling (the
// ceiling is lowered last — see enterSandbox).
func workerLimitTargets() []rlimitTarget {
	return []rlimitTarget{
		{syscall.RLIMIT_CPU, uint64(WorkerCPUSoft / time.Second), uint64(WorkerCPUHard / time.Second)},
		{syscall.RLIMIT_NOFILE, uint64(WorkerOpenFiles), uint64(WorkerOpenFiles)},
		{syscall.RLIMIT_FSIZE, uint64(WorkerFileSize), uint64(WorkerFileSize)},
		{syscall.RLIMIT_CORE, 0, 0}, // no core dump
	}
}

// setLimit lowers one resource's limits, clamped to an operator's
// stricter hard limit (a lower ceiling is still a ceiling).
func setLimit(t rlimitTarget) error {
	var now syscall.Rlimit
	if err := syscall.Getrlimit(t.resource, &now); err != nil {
		return fmt.Errorf("getrlimit(%d): %w", t.resource, err)
	}
	target := syscall.Rlimit{Cur: t.soft, Max: t.hard}
	if now.Max != rlimInfinity && now.Max < target.Max {
		target.Max = now.Max
		if target.Cur > now.Max {
			target.Cur = now.Max
		}
	}
	if err := syscall.Setrlimit(t.resource, &target); err != nil {
		return fmt.Errorf("setrlimit(%d): %w", t.resource, err)
	}
	return nil
}

// applyWorkerLimits lowers every limit but the address-space ceiling. It
// is the worker's FIRST act whether or not the ceiling is already in
// force (limits.go: a child started under an operator's `ulimit -v` once
// skipped the whole handoff — and with it CPU, NOFILE, FSIZE and CORE),
// and the re-exec's first act again: lowering a limit to the value it
// already holds is a no-op, so the second pass is safe.
func applyWorkerLimits() error {
	for _, t := range workerLimitTargets() {
		if err := setLimit(t); err != nil {
			return err
		}
	}
	return nil
}

// lowerAddressSpace lowers the ceiling to WorkerAddressSpace (or an
// operator's stricter hard limit). Allocates nothing.
func lowerAddressSpace() error {
	return setLimit(rlimitTarget{syscall.RLIMIT_AS, WorkerAddressSpace, WorkerAddressSpace})
}

// sandboxLimitsInEffect reports whether the address-space ceiling is
// already in force (finite and no larger than the worker's).
func sandboxLimitsInEffect() bool {
	var as syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_AS, &as); err != nil {
		return false
	}
	return as.Max != rlimInfinity && as.Max <= WorkerAddressSpace
}

// cStrings is execve's view of a string slice: a NUL-terminated copy of
// each and a nil sentinel. It allocates — it must run BEFORE the
// ceiling is lowered.
func cStrings(ss []string) ([]*byte, error) {
	out := make([]*byte, len(ss)+1)
	for i, s := range ss {
		p, err := syscall.BytePtrFromString(s)
		if err != nil {
			return nil, err
		}
		out[i] = p
	}
	return out, nil
}

// enterSandbox is the worker's first stage when it was started without
// its ceiling: everything the handoff needs is prepared FIRST — the
// executable's path, argv, the environment, the other limits — then the
// address-space ceiling is lowered and the image is replaced at once,
// with NO allocation between the two.
//
// The order is kept from the 1GiB era and costs nothing: everything the
// handoff needs is prepared FIRST — the executable's path, argv, the
// environment, the other limits — then the address-space ceiling is
// lowered and the image is replaced at once, with NO allocation
// between the two.
//
// At 1GiB the order was load-bearing. A Go runtime started unlimited
// has already reserved more address space (~1.2GiB: the page summaries,
// the scavenge index, the arenas ahead — limits.go) than a TIGHT
// ceiling allows, and under an exceeded ceiling one more mapping is a
// fatal out-of-memory: a stage that lowered its ceiling and THEN
// allocated (the greeting path's os.Executable and exec) died at
// startup by heap luck. At 1920MiB the first image's reservation is two
// thirds of the ceiling, so the window is wide; what the order still
// buys is the property itself — the new image starts UNDER the ceiling
// and lays its reservation out under it.
//
// The audit question for any exec — can untrusted data reach the
// command? — answers itself: argv[0] is os.Executable() (the kernel's
// path to this very binary), argv is this process's own, and the
// environment is the parent's WorkerEnv; no detector code, no result
// text and no configuration is consulted.
func enterSandbox() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	argv0, err := syscall.BytePtrFromString(exe)
	if err != nil {
		return err
	}
	argv, err := cStrings(os.Args)
	if err != nil {
		return err
	}
	env, err := cStrings(os.Environ())
	if err != nil {
		return err
	}
	if len(argv) < 2 || len(env) < 2 {
		return errors.New("an empty argv or environment")
	}
	if err := applyWorkerLimits(); err != nil {
		return err
	}
	// Narrow the window's exposure as far as Go allows: no collector may
	// run past this point (GC off, one full cycle done), and one P from
	// here means no other goroutine runs beside this one until the
	// exec. The window cannot be CLOSED — a long execve hands the P on —
	// but it is two syscalls wide: measured 40/40 clean starts of the
	// 49MB static server binary and 40/40 of the test fixture.
	debug.SetGCPercent(-1)
	runtime.GC()
	runtime.GOMAXPROCS(1)

	// Nothing below allocates until the exec replaces this image.
	if err := lowerAddressSpace(); err != nil {
		return err
	}
	a0, aa, ae := uintptr(unsafe.Pointer(argv0)), uintptr(unsafe.Pointer(&argv[0])), uintptr(unsafe.Pointer(&env[0])) //nolint:gosec // audited: built before the ceiling was lowered, kept alive below
	_, _, errno := syscall.RawSyscall(syscall.SYS_EXECVE, a0, aa, ae)
	runtime.KeepAlive(argv0)
	runtime.KeepAlive(argv)
	runtime.KeepAlive(env)
	return fmt.Errorf("re-exec under the limits: %w", errno)
}

// rlimitMillis converts an rlimit's seconds to milliseconds; a value
// that does not fit saturates.
func rlimitMillis(sec uint64) int64 {
	if sec > math.MaxInt64/1000 {
		return math.MaxInt64
	}
	return int64(sec) * 1000 // bounded by the check right above
}

// rlimitSigned is an rlimit value as the wire carries it: -1 = unlimited.
func rlimitSigned(v uint64) int64 {
	if v == rlimInfinity {
		return -1
	}
	if v > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(v)
}

// currentLimits reads the limits in force.
func currentLimits() kernelLimits {
	var k kernelLimits
	var as, cpu, nofile, fsize syscall.Rlimit
	if syscall.Getrlimit(syscall.RLIMIT_AS, &as) == nil && as.Cur != rlimInfinity {
		k.AddressSpace = as.Cur
	}
	if syscall.Getrlimit(syscall.RLIMIT_CPU, &cpu) == nil {
		if cpu.Cur != rlimInfinity {
			k.CPUSoftMS = rlimitMillis(cpu.Cur)
		}
		if cpu.Max != rlimInfinity {
			k.CPUHardMS = rlimitMillis(cpu.Max)
		}
	}
	if syscall.Getrlimit(syscall.RLIMIT_NOFILE, &nofile) == nil {
		k.NoFile = rlimitSigned(nofile.Cur)
	}
	// FileSize starts at -1 (UNKNOWN): a failed getrlimit must never
	// read as "0 = in force" (the review's fail-closed finding)
	k.FileSize = -1
	if syscall.Getrlimit(syscall.RLIMIT_FSIZE, &fsize) == nil {
		// getrlimit(RLIMIT_FSIZE) is in BYTES (only the shell's
		// `ulimit -f` counts 512-byte blocks — verified with prlimit)
		switch {
		case fsize.Cur == rlimInfinity:
			k.FileSize = -1
		case fsize.Cur > math.MaxInt64:
			k.FileSize = math.MaxInt64
		default:
			k.FileSize = int64(fsize.Cur)
		}
	}
	return k
}

// cpuTime reports the worker's own CPU time so far — user and system,
// every thread: what RLIMIT_CPU counts.
func cpuTime() time.Duration {
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) != nil {
		return 0
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}
