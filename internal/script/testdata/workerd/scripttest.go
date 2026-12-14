//go:build scripttest

package main

// scripttest.go — compiled only with the scripttest build tag, which
// the tests' fixture build (internal/script/worker_test.go) uses: a
// slow start, for the pool's spawn oracles. WORKERD_START_DELAY_MS
// holds this image before main runs.

import (
	"os"
	"strconv"
	"time"
)

func init() {
	if ms, err := strconv.ParseInt(os.Getenv("WORKERD_START_DELAY_MS"), 10, 64); err == nil && ms > 0 {
		time.Sleep(time.Duration(ms) * time.Millisecond)
	}
}
