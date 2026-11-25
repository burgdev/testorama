// sandbox_worker.go — the JS detector runtime's RE-EXEC'D CHILD
// (openspec add-js-detector-runtime; design.md's THE SPIKE RECORD: the
// goja engine runs in a child of the same binary, under kernel limits).
//
// INTERNAL: the server's detector pool (internal/script) re-execs this
// binary with this subcommand for a COLD pool slot and then keeps the
// child warm, job over job, replacing it only after a death, a kill or
// its retirement; parent and child speak a length-prefixed protocol
// over stdin/stdout, and the child exits when stdin closes. An operator
// never runs it by hand — it is listed in the usage as internal so
// nobody mistakes it for a mode.
//
// The child puts its own kernel limits in force before anything else
// (internal/script/limits_unix.go — go1.27 has no fork-time Rlimit
// field, so a parent cannot hand them over between fork and exec), so
// nothing in this flavor may touch detector code before the subcommand
// dispatch: main() does not.

package main

import (
	"fmt"
	"os"

	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/script"
)

func runSandboxWorker(args []string) error {
	if len(args) > 0 {
		return commands.UsageError{Err: fmt.Errorf("sandbox-worker takes no arguments (it is the detector runtime's internal child; got %q)", args)}
	}
	return script.WorkerMain(os.Stdin, os.Stdout, os.Stderr)
}
