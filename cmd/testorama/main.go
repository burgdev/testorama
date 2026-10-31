// Command testorama is the self-hosted, Allure-native test-results platform server.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/burgdev/testorama/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version.String())
		os.Exit(0)
	}
	// Subcommand dispatch lands with the first feature change (add-core-data-plane).
	fmt.Fprintln(os.Stderr, "testorama: no subcommand yet — see --version")
	os.Exit(2)
}
