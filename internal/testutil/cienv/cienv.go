// Package cienv scrubs ambient CI-provider environment variables from tests
// and test-spawned child processes so test verdicts do not depend on the
// runner's environment (openspec fix-runner-exposed-tests).
//
// Stdlib-only by design: zero production package imports, zero production
// exports, and free to import from any package's tests (including white-box
// tests of internal/vcs, internal/cli, internal/commands, and cmd/testorama).
// The canonical variable list is pinned to the product CI detectors by a
// bidirectional go/ast exact-set guard in cienv_test.go.
package cienv

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// vars is the canonical, sorted list of every CI-provider environment
// variable read by the product CI detectors (internal/vcs providers,
// internal/commands executorFromEnv, internal/cli ciEnvVars, and
// internal/dogfood buildContext/writeContextFiles).
var vars = []string{
	"BITBUCKET_BRANCH",
	"BITBUCKET_BUILD_NUMBER",
	"BITBUCKET_COMMIT",
	"BITBUCKET_TAG",
	"BUILDKITE",
	"BUILDKITE_BRANCH",
	"BUILDKITE_COMMIT",
	"BUILDKITE_TAG",
	"BUILD_NUMBER",
	"BUILD_SOURCEBRANCH",
	"BUILD_SOURCEBRANCHNAME",
	"BUILD_SOURCEVERSION",
	"BUILD_URL",
	"CI",
	"CIRCLECI",
	"CIRCLE_BRANCH",
	"CIRCLE_SHA1",
	"CIRCLE_TAG",
	"CIRRUS_CI",
	"CI_COMMIT_BRANCH",
	"CI_COMMIT_SHA",
	"CI_COMMIT_TAG",
	"CI_JOB_ID",
	"CI_JOB_NAME",
	"CI_JOB_URL",
	"CI_MERGE_REQUEST_IID",
	"CI_MERGE_REQUEST_SOURCE_BRANCH_NAME",
	"CI_SYSTEM_NAME",
	"CODEBUILD_BUILD_ID",
	"DRONE",
	"DRONE_BRANCH",
	"DRONE_COMMIT",
	"DRONE_TAG",
	"GITHUB_ACTIONS",
	"GITHUB_HEAD_REF",
	"GITHUB_JOB",
	"GITHUB_REF",
	"GITHUB_REF_NAME",
	"GITHUB_REF_TYPE",
	"GITHUB_REPOSITORY",
	"GITHUB_RUN_ID",
	"GITHUB_RUN_NUMBER",
	"GITHUB_SERVER_URL",
	"GITHUB_SHA",
	"GITHUB_WORKFLOW",
	"GITLAB_CI",
	"GIT_BRANCH",
	"GIT_COMMIT",
	"GIT_LOCAL_BRANCH",
	"JENKINS_URL",
	"JOB_NAME",
	"TAG_NAME",
	"TEAMCITY_VERSION",
	"TF_BUILD",
}

var varSet = func() map[string]struct{} {
	m := make(map[string]struct{}, len(vars))
	for _, k := range vars {
		m[k] = struct{}{}
	}
	return m
}()

// Vars returns a freshly cloned sorted copy of every scrubbed CI variable.
func Vars() []string {
	return slices.Clone(vars)
}

// Scrub removes every CI-provider variable in Vars() from the current test
// process environment and restores each key's exact prior present/absent
// state via t.Cleanup. Call Scrub before any test-specific t.Setenv calls.
// Because Scrub calls t.Setenv, it cannot be used in parallel tests.
func Scrub(t testing.TB) {
	t.Helper()
	for _, k := range vars {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("cienv: unset %s: %v", k, err)
		}
	}
}

// CleanEnviron returns a filtered copy of env with every KEY=... entry whose
// KEY belongs to Vars() removed, preserving all other entries in order.
func CleanEnviron(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		key, _, found := strings.Cut(kv, "=")
		if found {
			if _, drop := varSet[key]; drop {
				continue
			}
		}
		out = append(out, kv)
	}
	return out
}
