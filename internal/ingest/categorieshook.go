package ingest

// categorieshook.go — the ingest-side half of the Allure categories
// import (openspec add-categories-import). The triage domain owns
// every semantic (parsing the stored raw file WITHOUT execution, the
// settings plane, the bounded match, the kind='category' suggestion
// mint); this file is only the SEAM, exactly like defectstamp.go: one
// type + one interface + one attach point (nil = off, zero added work
// per batch beyond one nil check). internal/triage imports this
// package, so the dependency can only ever point THIS way — the server
// wires the implementation after construction (initTriage), never at
// NewService.

import (
	"context"
	"path"
)

// CategoriesFile is one raw categories file from the committed batch:
// the stored bytes exactly as the uploader sent them (categories.json,
// or the .js/.mjs/.cjs variant some setups ship instead). The seeder
// parses statically and NEVER executes script content.
type CategoriesFile struct {
	Name    string
	Content []byte
}

// CategoriesSeeder turns the raw categories files of one committed
// batch into defect-pattern suggestions (kind='category'). The call is
// POST-COMMIT and best-effort by contract: an error is logged by the
// caller and the import stands (the refusal path never fails the
// import — the categories file is never worth a failed upload).
//
// Implemented by *triage.Service (SeedCategories).
type CategoriesSeeder interface {
	SeedCategories(ctx context.Context, org, project, testRun string, files []CategoriesFile) error
}

// categoriesFileBase is the recognized base-name set: Allure 2's
// categories.json plus the JS-module spellings of the same file (the
// owner's "(for allure 3 it can also be js?)" — the static reader
// accepts both the legacy array and the Allure 3 config shape).
var categoriesFileBases = map[string]bool{
	"categories.js":  true,
	"categories.mjs": true,
	"categories.cjs": true,
}

// IsCategoriesFile reports whether a batch file (by base name) is a
// categories file the seeding pass should see. categories.json itself
// is an allure2 context file (IsAllure2Context); the JS spellings are
// unknown-class raw files — both flow here.
func IsCategoriesFile(base string) bool {
	return base == allureCategories || categoriesFileBases[base]
}

// AttachCategoriesSeeder wires (or with nil, detaches) the categories
// seeding pass. Attach before serving traffic; the batch path reads
// the field once per committed batch via categoriesSeeder().
func (s *Service) AttachCategoriesSeeder(cs CategoriesSeeder) {
	s.categoriesMu.Lock()
	defer s.categoriesMu.Unlock()
	s.categoriesSeed = cs
}

// categoriesSeeder snapshots the attached seeder (nil = pass off).
func (s *Service) categoriesSeeder() CategoriesSeeder {
	s.categoriesMu.RLock()
	defer s.categoriesMu.RUnlock()
	return s.categoriesSeed
}

// collectCategoriesFiles picks the batch's categories files out of the
// staged set (content is in hand — the raw store already holds the
// bytes; the seeder never re-reads storage).
func collectCategoriesFiles(staged []stagedFile) []CategoriesFile {
	var out []CategoriesFile
	seen := map[string]bool{}
	for i := range staged {
		base := path.Base(staged[i].input.Name)
		if !IsCategoriesFile(base) {
			continue
		}
		key := base + "\x00" + string(staged[i].hash)
		if seen[key] {
			continue // same bytes under two names: parse once
		}
		seen[key] = true
		out = append(out, CategoriesFile{Name: base, Content: staged[i].input.Content})
	}
	return out
}
