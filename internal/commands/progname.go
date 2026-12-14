package commands

// progName is the running binary's name in the CI family's shared
// narration ("testorama run: …", "testorama upload: …" — run/watch/
// upload share one code path). The thin client overrides it via
// SetProgName before dispatch so its shared lines read "testo-client
// …" instead of naming the other binary (fix-b6-docs PF-7); the fat
// binary never calls the setter, keeping its output byte-identical.
var progName = "testorama"

// SetProgName overrides the narration prefix (thin-client wiring —
// cmd/testo-client calls it once, before dispatch). Help and usage
// text is deliberately NOT progName-derived: the thin client pins
// flag-surface parity against the fat binary's rendered help.
func SetProgName(name string) { progName = name }
