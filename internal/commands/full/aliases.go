package full

// aliases.go — the compat surface for the fat-only command files
// (openspec add-thin-client): before the split they lived in one
// package main with the run/watch/upload family and used its lowercase
// client aliases directly. The aliases keep those bodies byte-identical;
// new code should spell commands.Client.
import (
	"time"

	"github.com/burgdev/testorama/internal/commands"
)

type (
	client = commands.Client
	counts = commands.Counts
)

// newClient keeps the old in-package spelling working.
func newClient(base, apiKey string, timeout time.Duration) *client {
	return commands.NewClient(base, apiKey, timeout)
}
