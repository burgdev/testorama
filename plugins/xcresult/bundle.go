package main

// bundle.go — Xcode result bundle detection. The oracle's non-macOS
// heuristic (bundle.ts isMostProbablyXcResultBundle): a directory with
// an Info.plist in one of the bundle's well-known locations, or a
// directory named *.xcresult. Testorama adds the object-store gate:
// detection requires a parseable database.sqlite3 (the Xcode 16+
// storage this plugin reads), so a bundle-shaped directory this plugin
// cannot convert is never claimed.

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	// The pure-Go sqlite driver (the same dependency the host itself
	// ships); blank import registers the "sqlite" driver for sql.Open.
	_ "modernc.org/sqlite"
)

// bundleInfoFilePaths mirrors the oracle's well-known locations.
// pi-lens-ignore: unused
var bundleInfoFilePaths = []string{
	"Info.plist",
	"Contents/Info.plist",
	"Support Files/Info.plist",
	"Resources/Info.plist",
}

// isXcresultBundle reports whether dir looks like an Xcode result
// bundle: *.xcresult name, or an Info.plist in a known location, AND
// a database object store this plugin can actually read.
func isXcresultBundle(dir string) bool {
	if !hasBundleShape(dir) {
		return false
	}
	return hasObjectStore(dir)
}

// hasBundleShape is the oracle's isMostProbablyXcResultBundle.
func hasBundleShape(dir string) bool {
	if strings.HasSuffix(filepath.ToSlash(dir), ".xcresult") {
		return true
	}
	for _, rel := range bundleInfoFilePaths {
		if fi, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(rel))); err == nil && fi.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// hasObjectStore probes the relational store read-only: the schema
// must carry the test-run tables this plugin walks. (A detection probe
// carries no caller context — it is bounded by the detect budget.)
func hasObjectStore(dir string) bool {
	ctx := context.Background()
	db, err := openBundleDB(dir)
	if err != nil {
		return false
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRowContext(ctx, `select count(*) from sqlite_master where type='table' and name in
		('Actions','TestCaseRuns','TestCases')`).Scan(&n); err != nil || n < 3 {
		return false
	}
	return true
}

// openBundleDB opens the bundle's object store read-only.
func openBundleDB(dir string) (*sql.DB, error) {
	path := filepath.Join(dir, "database.sqlite3")
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("xcresult: no database.sqlite3 object store (pre-Xcode-16 bundles are not supported): %w", err)
	}
	// immutable=1: the staged copy is never written; ro keeps even a
	// live-staged bundle free of -wal side files.
	dsn := "file:" + filepath.ToSlash(path) + "?mode=ro&immutable=1"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// payloadRefPath maps a xcResultKitPayloadRefId ("0~…") to its store
// file inside the bundle's Data directory. The ref comes from the
// bundle's own database and is UNTRUSTED: a crafted bundle can carry
// `x/../../../etc/passwd` as a ref, and filepath.Join's text-level
// cleaning would resolve that OUTSIDE the bundle (review finding:
// arbitrary file read). Refs are therefore rejected unless they are
// a single path element with no separator, no dot-dot, no drive
// letter — and the resolved path must land (after symlink
// resolution) inside the bundle's Data directory, so a planted
// symlink cannot escape either. Returns "" for refused refs (the
// caller treats a missing payload as no attachment, never a read).
func payloadRefPath(bundleDir, ref string) string {
	if ref == "" {
		return ""
	}
	if ref == "." || ref == ".." || strings.ContainsAny(ref, `/\\:`) || strings.Contains(ref, "..") {
		return ""
	}
	dataDir := filepath.Join(bundleDir, "Data")
	p := filepath.Join(dataDir, "data."+ref)
	// belt: the join above cannot produce a separator-free escape, but
	// a SYMLINK planted at Data/data.<ref> can point anywhere — resolve
	// it and require containment
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		p = resolved
	}
	if !strings.HasPrefix(p+string(filepath.Separator), dataDir+string(filepath.Separator)) {
		return ""
	}
	return p
}
