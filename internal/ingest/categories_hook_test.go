package ingest

// categories_hook_test.go — the ingest seam's gates (openspec
// add-categories-import): the post-commit pass hands the batch's
// categories files (stored raw bytes, in hand) to the attached seeder,
// a seeder error never fails the import, and a bare service (nothing
// attached) is a zero-work noop.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// fakeSeeder records the hook's calls.
type fakeSeeder struct {
	calls []struct {
		org, project, run string
		files             []CategoriesFile
	}
	err error
}

func (f *fakeSeeder) SeedCategories(ctx context.Context, org, project, testRun string, files []CategoriesFile) error {
	f.calls = append(f.calls, struct {
		org, project, run string
		files             []CategoriesFile
	}{org, project, testRun, files})
	return f.err
}

// uploadWithCategories posts one batch carrying an allure2 result
// fixture plus a categories file (the raw-storage path a CI zip or the
// importfmt walk produces).
func uploadWithCategories(t *testing.T, s *Service, catName, catContent string) *BatchResult {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "allure2", "01-checkout-failed-result.json"))
	if err != nil {
		t.Fatal(err)
	}
	files := []FileInput{
		{Name: "01-checkout-failed-result.json", Content: data},
		{Name: catName, Content: []byte(catContent)},
	}
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "catproj", ExternalRef: "ci#1", Files: files,
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	return res
}

// TestCategoriesHookHandsRawFileToSeeder: a batch with categories.json
// reaches the seeder post-commit with the exact stored bytes, the org,
// the project and the importing run; a plain batch without categories
// files never calls it.
func TestCategoriesHookHandsRawFileToSeeder(t *testing.T) {
	s := newBareService(t)
	fs := &fakeSeeder{}
	s.AttachCategoriesSeeder(fs)

	const body = `[{"name":"T","messageRegex":".*boom.*"}]`
	res := uploadWithCategories(t, s, "categories.json", body)
	if len(fs.calls) != 1 {
		t.Fatalf("seeder calls = %d, want 1", len(fs.calls))
	}
	c := fs.calls[0]
	if len(c.files) != 1 || c.files[0].Name != "categories.json" || string(c.files[0].Content) != body {
		t.Fatalf("handed files = %+v, want the raw categories.json bytes", c.files)
	}
	if c.project != "catproj" || c.run != res.TestRunID {
		t.Fatalf("context = %s/%s, want catproj/%s", c.project, c.run, res.TestRunID)
	}

	// a second batch without categories files: no call
	res2, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "catproj", ExternalRef: "ci#2", Files: []FileInput{
			{Name: "02-other-result.json", Content: func() []byte {
				b, rerr := os.ReadFile(filepath.Join("testdata", "allure2", "00-login-passed-result.json"))
				if rerr != nil {
					t.Fatal(rerr)
				}
				return b
			}()},
		},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch 2: %d %s", aerr.Status, aerr.Message)
	}
	_ = res2
	if len(fs.calls) != 1 {
		t.Fatalf("a categories-free batch must not call the seeder (calls=%d)", len(fs.calls))
	}
}

// TestCategoriesHookErrorNeverFailsImport: the seeder is best-effort —
// even a hard error leaves the batch committed and green.
func TestCategoriesHookErrorNeverFailsImport(t *testing.T) {
	s := newBareService(t)
	s.AttachCategoriesSeeder(&fakeSeeder{err: errors.New("boom: old schema, kind check missing")})
	res := uploadWithCategories(t, s, "categories.json", `[{"name":"T"}]`)
	if res.TestRunID == "" || len(res.Files) == 0 {
		t.Fatalf("the import must stand: %+v", res)
	}
}

// TestCategoriesHookJSVariantRecognized: the .js/.mjs spellings ride
// the same pass (unknown-class raw files, still staged with content).
func TestCategoriesHookJSVariantRecognized(t *testing.T) {
	s := newBareService(t)
	fs := &fakeSeeder{}
	s.AttachCategoriesSeeder(fs)
	uploadWithCategories(t, s, "categories.mjs", "export default [{name:'X'}]")
	if len(fs.calls) != 1 || len(fs.calls[0].files) != 1 || fs.calls[0].files[0].Name != "categories.mjs" {
		t.Fatalf("the .js variant must reach the seeder: %+v", fs.calls)
	}
}

// TestCategoriesHookNilIsNoop: nothing attached (bare service) — the
// batch must behave exactly as before the feature existed.
func TestCategoriesHookNilIsNoop(t *testing.T) {
	s := newBareService(t)
	if s.categoriesSeeder() != nil {
		t.Fatal("bare service must have no seeder attached")
	}
	res := uploadWithCategories(t, s, "categories.json", `[{"name":"T"}]`)
	if res.TestRunID == "" {
		t.Fatal("the batch must stand")
	}
}
