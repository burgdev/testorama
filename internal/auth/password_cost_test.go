package auth

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// The test-only password cost (fix-server-battery-bound R-B1): the pins
// P3 (the dummy moves with the hasher), P4 (the range refusals) and P5
// (no production caller). P1 lives in internal/server, P2 is
// TestPasswordHashAndCheck's cost law in users_test.go, unchanged.
//
// These tests flip a package-wide setting: none of them is parallel, and
// each restores before it returns (the restore is deferred).

const setterName = "SetPasswordCostForTest"

func costOf(t *testing.T, hash []byte) int {
	t.Helper()
	c, err := bcrypt.Cost(hash)
	if err != nil {
		t.Fatalf("not a bcrypt digest: %v", err)
	}
	return c
}

// P3: the hasher and the timing dummy carry the cost in force, and the
// dummy is re-derived whenever it moves — in BOTH directions (a dummy
// armed at 12 before the lowering, and again after the restore).
func TestPasswordCostDummyMovesWithTheHasher(t *testing.T) {
	CheckPasswordTimingDummy("armed-at-default-1") // arm the dummy at the default first
	if got := costOf(t, timingDummy()); got != PasswordBcryptCost {
		t.Fatalf("dummy at the default = %d, want %d", got, PasswordBcryptCost)
	}

	restore := SetPasswordCostForTest(bcrypt.MinCost)
	restored := false
	defer func() {
		if !restored {
			restore()
		}
	}()

	h, err := HashPassword("a-good-password")
	if err != nil {
		t.Fatal(err)
	}
	if got := costOf(t, []byte(h)); got != bcrypt.MinCost {
		t.Fatalf("minted digest cost = %d, want %d while lowered", got, bcrypt.MinCost)
	}
	if got := costOf(t, timingDummy()); got != bcrypt.MinCost {
		t.Fatalf("dummy cost = %d, want %d while lowered (re-derived at the cost in force)", got, bcrypt.MinCost)
	}

	restore()
	restored = true
	if got := costOf(t, timingDummy()); got != PasswordBcryptCost {
		t.Fatalf("dummy cost after the restore = %d, want %d (re-derived)", got, PasswordBcryptCost)
	}
	h, err = HashPassword("a-good-password")
	if err != nil {
		t.Fatal(err)
	}
	if got := costOf(t, []byte(h)); got != PasswordBcryptCost {
		t.Fatalf("minted digest cost after the restore = %d, want %d", got, PasswordBcryptCost)
	}
}

// P4: the setter refuses a value below bcrypt.MinCost or above
// PasswordBcryptCost, naming itself, with the setting unchanged. (The
// testing.Testing() refusal itself cannot run from a test binary: P5 is
// its proxy, and the code review reads the guard.)
func TestPasswordCostSetterRefusesOutOfRange(t *testing.T) {
	for _, cost := range []int{bcrypt.MinCost - 1, 0, -1, PasswordBcryptCost + 1, 31} {
		before := passwordCost.Load()
		func() {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatalf("cost %d: the setter did not refuse", cost)
				}
				msg, _ := r.(string)
				if !strings.Contains(msg, setterName) {
					t.Fatalf("cost %d: refusal %q does not name the setter", cost, r)
				}
			}()
			SetPasswordCostForTest(cost)
		}()
		if got := passwordCost.Load(); got != before {
			t.Fatalf("cost %d: the setting moved %d -> %d on a refusal", cost, before, got)
		}
	}
	// The bounds themselves are accepted, and the restore puts 12 back.
	for _, cost := range []int{bcrypt.MinCost, PasswordBcryptCost} {
		restore := SetPasswordCostForTest(cost)
		if got := int(passwordCost.Load()); got != cost {
			restore()
			t.Fatalf("cost %d not applied (in force: %d)", cost, got)
		}
		restore()
		if got := int(passwordCost.Load()); got != PasswordBcryptCost {
			t.Fatalf("restore left %d, want %d", got, PasswordBcryptCost)
		}
	}
}

// P5: no non-test Go file of the module other than the setter's own
// definition (internal/auth/password.go) names the setter, so no
// production binary can lower the cost. The scan reads only non-_test.go
// files, which excludes this file; a positive control proves it reaches
// the definition.
func TestPasswordCostSetterHasNoProductionCaller(t *testing.T) {
	root := moduleRoot(t)
	def := filepath.Join(root, "internal", "auth", "password.go")
	var defSeen bool
	var offenders []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path) //nolint:gosec // G304, G122: the source scan reads the module's own Go files under a root found from the test's working directory; no caller-supplied path, no untrusted tree (fix-server-battery-bound, P5)
		if err != nil {
			return err
		}
		if !strings.Contains(string(b), setterName) {
			return nil
		}
		if path == def {
			defSeen = true
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		offenders = append(offenders, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !defSeen {
		t.Fatalf("the scan did not find the setter's definition in %s (the scan lost its reach)", def)
	}
	if len(offenders) > 0 {
		t.Fatalf("non-test files name %s (production must never lower the password cost): %v", setterName, offenders)
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above the test's directory")
		}
		dir = parent
	}
}
