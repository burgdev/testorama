package full

// aliases.go — the compat surface for the fat-only command files
// (openspec add-thin-client): before the split they lived in one
// package main with the run/watch/upload family and used its lowercase
// client aliases directly. The aliases keep those bodies byte-identical;
// new code should spell commands.Client.

import (
	"github.com/burgdev/testorama/internal/commands"
)

type (
	client = commands.Client
	counts = commands.Counts
)
