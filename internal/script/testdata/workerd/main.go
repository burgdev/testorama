// Command workerd is the script package's test fixture: it runs the
// sandbox-worker protocol exactly as cmd/testorama-srv's sandbox-worker
// subcommand does. The tests build it WITHOUT -race (a
// race-instrumented runtime reserves terabytes of address space and
// cannot live under RLIMIT_AS) and exec it as the pool's worker.
package main

import (
	"fmt"
	"os"

	"github.com/burgdev/testorama/internal/script"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != script.WorkerSubcommand {
		fmt.Fprintf(os.Stderr, "usage: %s %s\n", os.Args[0], script.WorkerSubcommand)
		os.Exit(2)
	}
	if err := script.WorkerMain(os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "workerd:", err)
		os.Exit(1)
	}
}
