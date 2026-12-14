// main.go — the devtool entry: `just dev <args>` / `just devtool <args>`
// reach here. Dispatch is one registry lookup; unknown names get the
// closest-match hint plus the menu; the reserved recipe names
// (dev/devtool/dev-build) are rejected so delegation can never cycle.
package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	ctx, cancel := ctxSignal()
	defer cancel()

	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		// Bare `just dev` IS the menu — an operator typing it wants help,
		// not a failure (go run would otherwise wrap exit 2 in error
		// noise). Unknown commands still exit 2.
		writeMenu(osStdout())
		return 0
	}

	cmd, ok := lookup(args[0])
	if !ok {
		err := unknownCommand(args[0])
		fmt.Fprintf(os.Stderr, "dev: %v\n\n", err)
		writeMenu(os.Stderr)
		return asExitCode(err)
	}

	if err := cmd.Run(ctx, args[1:]); err != nil {
		// Error presentation: usage errors and exit-carrying errors
		// already said their piece on their channel; everything else
		// gets the one-line "dev: …" form (plain — the devtool's stdout
		// may be piped into --json consumers).
		// errors.As, asExitCode's own form: the two typed errors are
		// answered bare by their producers, so the match is the same one.
		var ue *usageError
		var xe *exitError
		switch {
		case errors.As(err, &ue):
			fmt.Fprintf(os.Stderr, "dev: %v\n", ue)
		case errors.As(err, &xe):
			if xe.err != nil {
				fmt.Fprintf(os.Stderr, "dev: %v\n", xe.err)
			}
		default:
			fmt.Fprintf(os.Stderr, "dev: %v\n", err)
		}
		return asExitCode(err)
	}
	return 0
}
