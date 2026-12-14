package query

import (
	"fmt"
	"os"
	"testing"

	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// TestMain removes the template's root on the binary's exit (openspec
// add-db-template-fixture, design 7, law L5: a fixture removes its
// resources on every exit path of the package). The roots that ask every
// test's database of the template this package's test binary built once
// (newReqTestService, newMstTestService, newCountingService, bootPropStack
// and bootWritePathStack, with the three inline sites) all live in this
// one binary, the package query_test file among them, so its TestMain is
// the one hook Go gives at its exit: it removes the root after m.Run()
// and before os.Exit, in the e2e harness's shape
// (cmd/testorama/sandbox_worker_e2e_test.go). A failed removal is this
// run's own failure, not a warning: it is printed to stderr and turns a
// zero exit code into one. Before any test asked (a run with -run that
// reaches no database), Remove is a no-op. The one exit no code can
// clean up after, a SIGKILL or the test timeout's panic, leaves the
// root for the next build's sweep of the dead owners' roots.
func TestMain(m *testing.M) {
	code := m.Run()
	if err := dbtemplate.Remove(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if code == 0 {
			code = 1 // a leak of this binary's own root is its failure, not a warning
		}
	}
	os.Exit(code)
}
