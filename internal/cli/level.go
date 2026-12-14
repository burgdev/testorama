// level.go — the verbosity ladder every command shares (change
// add-cli-verbosity). One grammar, resolved once per invocation from
// flags + env (see internal/commands/verbosity.go for the precedence
// chain) and handed to the UI so narration filters by detail class:
//
//	-q        → LevelWarn    warnings + errors only (run's finish +
//	                             exit contract lines stay — they are the
//	                             contract, not narration)
//	default   → LevelInfo    today's output: headers, status lines,
//	                             summaries, per-command results
//	-v        → LevelVerbose per-batch upload lines, journal replay
//	                             detail, tus byte-level lines
//	-vv       → LevelDebug   request/response summaries, retry
//	                             decisions, batch internals
//	-vvv      → LevelTrace   wire payloads, truncated at 4 KB
//
// Results (tables, detail lines, --json documents) are NOT narration:
// they print at every level — -q quiets the telling, never the data.
package cli

import "strings"

// Level is one rung of the detail ladder. Ordering is ascending detail:
// a line of class L renders when the effective level is >= L.
type Level uint8

const (
	// levelUnset is the zero value: a hand-built UI/progress without a
	// level reads as INFO (today's default), NOT as the error floor —
	// zero-value structs keep their historical output.
	levelUnset Level = iota
	// LevelError renders errors only (--log-level error).
	LevelError
	// LevelWarn adds warnings (-q / --log-level warn).
	LevelWarn
	// LevelInfo is the default narration class (today's output).
	LevelInfo
	// LevelVerbose adds per-batch upload lines and journal detail (-v).
	LevelVerbose
	// LevelDebug adds request/response summaries and retry decisions (-vv).
	LevelDebug
	// LevelTrace adds wire payloads truncated at 4 KB (-vvv).
	LevelTrace
)

// String returns the canonical level name (the same words --log-level
// and TESTORAMA_LOG_LEVEL accept). The unset zero value reports as
// info — the level a hand-built UI renders at.
func (l Level) String() string {
	switch l {
	case levelUnset:
		return "info"
	case LevelError:
		return "error"
	case LevelWarn:
		return "warn"
	case LevelInfo:
		return "info"
	case LevelVerbose:
		return "verbose"
	case LevelDebug:
		return "debug"
	case LevelTrace:
		return "trace"
	}
	return "info"
}

// ParseLevel maps a level name to its Level. "warning" is accepted as
// the warn synonym the env knob always took. Unknown names return
// (LevelInfo, false) — callers decide whether to error (the flag) or
// degrade (the env, fail-safe: logs must keep flowing).
func ParseLevel(s string) (Level, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "error":
		return LevelError, true
	case "warn", "warning":
		return LevelWarn, true
	case "info":
		return LevelInfo, true
	case "verbose":
		return LevelVerbose, true
	case "debug":
		return LevelDebug, true
	case "trace":
		return LevelTrace, true
	}
	return LevelInfo, false
}

// CountLevel maps the repeatable -v count onto the ladder:
// 0 → info (default), 1 → verbose, 2 → debug, 3+ → trace. Counts above
// 3 clamp: there is nothing past trace.
func CountLevel(n int) Level {
	switch {
	case n <= 0:
		return LevelInfo
	case n == 1:
		return LevelVerbose
	case n == 2:
		return LevelDebug
	default:
		return LevelTrace
	}
}
