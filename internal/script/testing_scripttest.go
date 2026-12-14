//go:build scripttest

package script

// testing_scripttest.go — compiled ONLY with the scripttest build tag,
// which the tests' worker fixture (testdata/workerd) alone is built
// with. It sets the fault-injection seam worker.go declares: a hold
// between a job's records and its budget. No shipped binary carries
// this file (every recipe of the justfile builds without the tag).

import (
	"os"
	"strconv"
	"time"
)

func init() {
	if ms, err := strconv.ParseInt(os.Getenv("WORKERD_JOB_START_DELAY_MS"), 10, 64); err == nil && ms > 0 {
		jobStartDelay = time.Duration(ms) * time.Millisecond
	}
}
