package main

// THE SHIPPED BINARY OWNS THE WORKER ARM (add-js-detector-runtime): the
// JS detector runtime re-execs os.Executable() with `sandbox-worker`
// (internal/script/child.go DefaultWorkerCommand). cmd/testorama-srv
// carried the arm first; `bin/testorama serve` — the binary everyone
// runs — did not, so every preview was a 503 "unknown subcommand" (the
// S5 GUI lane found it live). This pin builds the SHIPPED binary the
// way the recipe ships it (static, CGO_ENABLED=0 — the sandbox's
// design point: a cgo build's runtime spawns OS threads the rlimits
// refuse) and runs the reference detector over the spike's golden keys
// THROUGH ITS OWN ARM. The arm can never silently leave again.
//
// The build is the toolchain compiling this package's own sources —
// no test input reaches it.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/script"
)

var staticBin struct {
	once sync.Once
	path string
	err  error
}

// staticTestoramaBin builds the shipped flavor: static, the recipe's
// flags. The plain e2e build (testoramaBin) is cgo-linked and cannot
// start the worker on a thread-constrained host — the srv package's
// sandboxBinary records the same law.
func staticTestoramaBin(t *testing.T) string {
	t.Helper()
	staticBin.once.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-static-bin-")
		if err != nil {
			staticBin.err = err
			return
		}
		bin := filepath.Join(dir, "testorama")
		cmd := exec.CommandContext(t.Context(), "go", "build", "-trimpath", //nolint:gosec // audited — this package's own sources; see the file header
			"-ldflags=-s -w", "-o", bin, ".")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			staticBin.err = err
			t.Logf("static build failed: %v\n%s", err, out)
			return
		}
		staticBin.path = bin
	})
	if staticBin.err != nil {
		t.Fatalf("build the static binary: %v", staticBin.err)
	}
	return staticBin.path
}

// readGolden reads the spike's recorded goja keys through the engine's
// exported reader (internal/script/golden.go — one reader for the
// engine tests, the srv package, and this pin).
func readGolden(t *testing.T, n int) (inputs, keys []string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "script", "testdata", "goja_golden.bin.gz"))
	if err != nil {
		t.Fatal(err)
	}
	all, allKeys, err := script.LoadGoldenBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) < n {
		t.Fatalf("golden has %d records, want %d", len(all), n)
	}
	return all[:n], allKeys[:n]
}

func TestShippedBinaryOwnsTheSandboxWorkerArm(t *testing.T) {
	inputs, keys := readGolden(t, 200)
	src, err := os.ReadFile(filepath.Join("..", "..", "internal", "script", "bench", "reference.js"))
	if err != nil {
		t.Fatal(err)
	}
	bin := staticTestoramaBin(t)
	// the argv law: the arm refuses arguments, by name (never "unknown subcommand")
	if out, err := exec.Command(bin, script.WorkerSubcommand, "extra").CombinedOutput(); err == nil ||
		!strings.Contains(string(out), "sandbox-worker takes no arguments") {
		t.Fatalf("the arm must refuse arguments by name: err=%v out=%s", err, out)
	}
	p, err := script.NewPool(script.Options{Workers: 1,
		WorkerCommand: []string{bin, script.WorkerSubcommand}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	b, err := p.Run(ctx, script.Job{Code: string(src), Inputs: inputs, Class: script.ClassConsumer})
	if err != nil {
		t.Fatalf("the job through the shipped binary's arm: %v", err)
	}
	for i, r := range b.Results {
		if r.Err != nil || r.Key != keys[i] {
			t.Fatalf("result %d: want %q, got %q (%v)", i, keys[i], r.Key, r.Err)
		}
	}
	if s := p.Stats(); s.Jobs != 1 || s.Deaths != 0 || s.Kills != 0 {
		t.Errorf("stats: %+v", s)
	}
}
