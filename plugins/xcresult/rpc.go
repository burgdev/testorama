package main

// rpc.go — the wire surface of the xcresult plugin: initialize
// negotiation, format.describe/detect/convert, health, shutdown and
// cancel (all through plugins/wire; see docs/reference/plugin-protocol.md).

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/burgdev/testorama/plugins/wire"
)

const (
	formatID   = "xcresult"
	formatName = "Xcode result bundle"
	// detectConfidence: a directory named *.xcresult or holding an
	// Info.plist in a bundle-known location (plus a parseable object
	// store) is decisive for the format; 0.9 leaves room for a more
	// specific claimant on a contested tree.
	detectConfidence = 0.9
)

// detectParams mirrors the format.detect wire shape.
type detectParams struct {
	Format       string `json:"format"`
	Path         string `json:"path"`
	MaxReadBytes int64  `json:"maxReadBytes"`
}

// convertParams mirrors the format.convert wire shape.
type convertParams struct {
	Format     string `json:"format"`
	Path       string `json:"path"`
	ScratchDir string `json:"scratchDir"`
}

// newServer wires the dispatch table. cancelled carries the host's
// cancel notification into the in-flight convert.
func newServer(cancelled *cancelFlag) *wire.Server {
	var mu sync.Mutex // guards the in-flight convert request id
	current := int64(0)

	srv := &wire.Server{
		Plugin: wire.Plugin{
			ID:           "testorama.xcresult",
			Name:         "Testorama Xcode result bundle format",
			Version:      "1.0.0",
			APIMax:       "1.1.0",
			Capabilities: []string{"provider:results.format"},
		},
	}
	srv.Requests = map[string]wire.Handler{
		"health.check": func(int64, json.RawMessage) (any, error) {
			return map[string]any{"status": "ok"}, nil
		},
		"format.describe": func(int64, json.RawMessage) (any, error) {
			return map[string]any{"formats": []any{descriptor()}}, nil
		},
		"format.detect": func(_ int64, raw json.RawMessage) (any, error) {
			var p detectParams
			if err := wire.Decode(raw, &p); err != nil {
				return nil, fmt.Errorf("format.detect: bad params: %w", err)
			}
			return detect(p)
		},
		"format.convert": func(id int64, raw json.RawMessage) (any, error) {
			var p convertParams
			if err := wire.Decode(raw, &p); err != nil {
				return nil, fmt.Errorf("format.convert: bad params: %w", err)
			}
			if p.Format != formatID {
				return nil, fmt.Errorf("format.convert: unknown format %q (this plugin serves %q)", p.Format, formatID)
			}
			if p.ScratchDir == "" {
				return nil, fmt.Errorf("format.convert: scratchDir is required")
			}
			mu.Lock()
			current = id
			mu.Unlock()
			defer func() {
				mu.Lock()
				current = 0
				mu.Unlock()
			}()
			prog := func(done, total int) {
				mu.Lock()
				id := current
				mu.Unlock()
				if id != 0 && !cancelled.get() {
					pct := 0
					if total > 0 {
						pct = done * 100 / total
					}
					srv.Progress(id, fmt.Sprintf("converted %d/%d test runs", done, total), pct)
				}
			}
			return convert(p, cancelled.get, prog)
		},
	}
	srv.Notifications = map[string]wire.NotifHandler{
		"cancel": func(json.RawMessage) bool {
			cancelled.set() // in-flight convert aborts at the next check
			return false
		},
	}
	return srv
}

// descriptor is the format.describe entry.
func descriptor() map[string]any {
	return map[string]any{
		"id":       formatID,
		"name":     formatName,
		"priority": 120,
		"hints":    []string{"a directory named *.xcresult or holding Info.plist in a bundle-known location (Xcode result bundles; the Xcode 16+ relational store is parsed natively — no xcresulttool needed)"},
	}
}

// detect implements format.detect over a bundle path or a directory
// holding bundles.
func detect(p detectParams) (map[string]any, error) {
	if p.Format != formatID {
		return nil, fmt.Errorf("format.detect: unknown format %q", p.Format)
	}
	fi, err := os.Stat(p.Path)
	if err != nil {
		return map[string]any{"detected": false, "confidence": 0, "detail": "path unreadable"}, nil
	}
	if !fi.IsDir() {
		return verdict(false), nil
	}
	if isXcresultBundle(p.Path) {
		return verdict(true), nil
	}
	// A directory of bundles: walk one level deep for *.xcresult dirs
	// or Info.plist-bearing dirs (the common upload shape: a zip of
	// bundles unpacks to sibling directories; symlinked entries are
	// resolved — an extracted tree may link bundles).
	found := false
	ents, err := os.ReadDir(p.Path)
	if err == nil {
		for _, e := range ents {
			if found {
				continue
			}
			if !e.IsDir() && e.Type()&os.ModeSymlink == 0 {
				continue
			}
			if fi, serr := os.Stat(filepath.Join(p.Path, e.Name())); serr == nil && fi.IsDir() && isXcresultBundle(filepath.Join(p.Path, e.Name())) {
				found = true
			}
		}
	}
	return verdict(found), nil
}

// verdict renders the detect answer.
func verdict(ok bool) map[string]any {
	if !ok {
		return map[string]any{"detected": false, "confidence": 0}
	}
	return map[string]any{"detected": true, "confidence": detectConfidence}
}
