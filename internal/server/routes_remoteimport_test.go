package server

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/importfmt"
	"github.com/burgdev/testorama/internal/ingest"
)

// TestRemoteImportBatchFilesDefaultZeroAndNegativeUse256 pins the
// fail-closed production default (openspec fix-remoteimport-failure-batch-size,
// P1): non-positive Options.RemoteImportBatchFiles values (0, -1, -256)
// resolve to importfmt.DefaultStreamBatchFiles (256) rather than passing
// a negative count into importfmt.StreamConfig (where < 0 activates
// unbounded collection), and positive values pass through verbatim.
func TestRemoteImportBatchFilesDefaultZeroAndNegativeUse256(t *testing.T) {
	t.Parallel()
	if importfmt.DefaultStreamBatchFiles != 256 {
		t.Fatalf("importfmt.DefaultStreamBatchFiles = %d, want 256", importfmt.DefaultStreamBatchFiles)
	}
	for _, tc := range []struct {
		name string
		opt  int
		want int
	}{
		{"zero_default", 0, 256},
		{"negative_one_failsafe", -1, 256},
		{"negative_256_failsafe", -256, 256},
		{"positive_override", 20, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := resolveRemoteImportBatchFiles(tc.opt); got != tc.want {
				t.Fatalf("resolveRemoteImportBatchFiles(%d) = %d, want %d", tc.opt, got, tc.want)
			}
		})
	}

	// End-to-end emitter check for non-positive options: 257 files MUST
	// flush as 2 bounded batches (256 + 1), never 1 unbounded batch of 257.
	for _, tc := range []struct {
		name string
		opt  int
	}{
		{"emitter_zero_default", 0},
		{"emitter_negative_one_failsafe", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var batchSizes []int
			cfg := importfmt.StreamConfig{
				BatchFiles: resolveRemoteImportBatchFiles(tc.opt),
			}
			em := importfmt.NewEmitter(
				context.Background(),
				importfmt.Options{},
				cfg,
				func(_ context.Context, b *importfmt.StreamBatch) error {
					batchSizes = append(batchSizes, len(b.Files))
					return nil
				},
				&importfmt.ImportReport{},
				nil,
			)
			for i := range 257 {
				name := fmt.Sprintf("r-%03d-result.json", i)
				if err := em.Add(name, ingest.FileInput{Name: name, Content: []byte(`{}`)}); err != nil {
					t.Fatalf("em.Add(%d): %v", i, err)
				}
			}
			if err := em.Close(); err != nil {
				t.Fatalf("em.Close: %v", err)
			}
			if len(batchSizes) != 2 || batchSizes[0] != 256 || batchSizes[1] != 1 {
				t.Fatalf("opt=%d flushed batch sizes %v, want [256 1] (bounded default, never unbounded)", tc.opt, batchSizes)
			}
		})
	}
}

// TestRemoteImportBatchFilesNotSetInProduction is the static AST guard
// (openspec fix-remoteimport-failure-batch-size, P2): zero production
// (non-test) Go files under cmd/ or internal/ may set
// Options.RemoteImportBatchFiles, keeping production streaming pinned to
// importfmt.DefaultStreamBatchFiles (256).
func TestRemoteImportBatchFilesNotSetInProduction(t *testing.T) {
	t.Parallel()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller: cannot locate internal/server")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	assertRemoteImportBatchFilesNotSetInProduction(t, repoRoot)
}

func assertRemoteImportBatchFilesNotSetInProduction(t *testing.T, repoRoot string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(repoRoot, "go.mod")); err != nil {
		t.Fatalf("repo root %q missing go.mod: %v", repoRoot, err)
	}
	fset := token.NewFileSet()
	scanned := 0
	seenNewWithOptions := map[string]bool{}
	for _, sub := range []string{"cmd", "internal"} {
		base := filepath.Join(repoRoot, sub)
		err := filepath.WalkDir(base, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			rel, rerr := filepath.Rel(repoRoot, path)
			if rerr != nil {
				return rerr
			}
			rel = filepath.ToSlash(rel)
			af, perr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if perr != nil {
				return fmt.Errorf("parse %s: %w", rel, perr)
			}
			scanned++
			ast.Inspect(af, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.KeyValueExpr:
					if id, ok := node.Key.(*ast.Ident); ok && id.Name == "RemoteImportBatchFiles" {
						pos := fset.Position(node.Pos())
						t.Errorf("production file %s:%d sets RemoteImportBatchFiles (test-only option)", rel, pos.Line)
					}
				case *ast.AssignStmt:
					for _, lhs := range node.Lhs {
						if sel, ok := lhs.(*ast.SelectorExpr); ok && sel.Sel.Name == "RemoteImportBatchFiles" {
							pos := fset.Position(sel.Pos())
							t.Errorf("production file %s:%d assigns RemoteImportBatchFiles (test-only option)", rel, pos.Line)
						}
					}
				case *ast.CallExpr:
					switch fn := node.Fun.(type) {
					case *ast.Ident:
						if fn.Name == "NewWithOptions" {
							seenNewWithOptions[rel] = true
						}
					case *ast.SelectorExpr:
						if fn.Sel.Name == "NewWithOptions" {
							seenNewWithOptions[rel] = true
						}
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", base, err)
		}
	}
	// Anti-vacuous floor: ensure the walk actually traversed production
	// packages including both production NewWithOptions wiring sites.
	if scanned < 100 {
		t.Fatalf("anti-vacuous floor: scanned only %d non-test Go files under %q, want >= 100", scanned, repoRoot)
	}
	for _, required := range []string{"cmd/testorama-srv/serve.go", "internal/commands/full/serve.go"} {
		if !seenNewWithOptions[required] {
			t.Fatalf("anti-vacuous floor: expected production NewWithOptions call site %q was not scanned", required)
		}
	}
}
