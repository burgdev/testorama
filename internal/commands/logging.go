package commands

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/cli"
)

// logging.go — central slog setup (change add-cli-logging, task 1.1),
// shared by the fat main and the thin client main (add-thin-client):
// one knob pair
// for every subcommand —
//
//	TESTORAMA_LOG_FORMAT  auto | pretty | json   (default auto)
//	TESTORAMA_LOG_LEVEL   debug | info | warn | error (default info)
//
// auto = pretty on a TTY (colored levels via the shared cli palette),
// json everywhere else — collectors get structured lines by default,
// humans in a terminal get color. NO_COLOR and TERM=dumb degrade pretty
// to plain text through the same gate the cli package uses (byte-identical
// output discipline). Called before ANY dispatch from every main.

// setupLogging installs slog.Default from the environment and returns the
// effective handler name ("pretty" | "json") for tests and startup lines.
// The LEVEL comes from the shared verbosity ladder (add-cli-verbosity):
// flags + env resolve once (ResolveVerbosity) into the shared slogLevel
// LevelVar the handler reads, so command-level -v re-levels the server
// logs too (see verbosity.go).
func SetupLogging(w io.Writer) string {
	format := strings.ToLower(os.Getenv("TESTORAMA_LOG_FORMAT"))
	if format == "" {
		format = "auto"
	}
	applySlogLevel(ResolveVerbosity())
	ui := cli.New(w)
	switch format {
	case "json":
	case "pretty":
	case "auto":
		if ui.Styled() {
			format = "pretty"
		} else {
			format = "json"
		}
	default:
		fmt.Fprintf(os.Stderr, "testorama: unknown TESTORAMA_LOG_FORMAT %q (auto|pretty|json)\n", format)
		if ui.Styled() {
			format = "pretty"
		} else {
			format = "json"
		}
	}

	var h slog.Handler
	if format == "json" {
		h = slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slogLevel})
	} else {
		h = prettyHandler(w, ui)
	}
	slog.SetDefault(slog.New(h))
	return format
}

// parseLogLevel maps the env knob to slog levels (default info).
func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// prettyHandler is a TextHandler with colored levels (and dimmed keys) on
// styled output; plain text otherwise — same fields, same order, so a
// forced-pretty run in CI still parses like the default.
func prettyHandler(w io.Writer, ui *cli.UI) slog.Handler {
	return slog.NewTextHandler(w, &slog.HandlerOptions{
		Level: slogLevel,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return a
			}
			switch a.Key {
			case slog.TimeKey:
				if t, ok := a.Value.Any().(time.Time); ok {
					return slog.String(slog.TimeKey, t.Format("15:04:05.000"))
				}
			case slog.LevelKey:
				if lv, ok := a.Value.Any().(slog.Level); ok {
					return slog.String(slog.LevelKey, colorLevel(ui, lv))
				}
			case slog.MessageKey:
				if s, ok := a.Value.Any().(string); ok {
					return slog.String(slog.MessageKey, ui.Bold(s))
				}
			}
			return a
		},
	})
}

// colorLevel renders the level word in the status palette (info=brand,
// warn=amber, error=red); plain when colors are off. The word itself
// stays the literal slog token (ERROR/WARN/INFO/DEBUG) in BOTH modes —
// `grep ERROR` must find error lines, styled or not; only the color
// changes.
func colorLevel(ui *cli.UI, lv slog.Level) string {
	s := lv.String()
	if !ui.Styled() {
		return s
	}
	switch {
	case lv >= slog.LevelError:
		return ui.Fail(s)
	case lv >= slog.LevelWarn:
		return ui.Warn(s)
	case lv >= slog.LevelInfo:
		return ui.Accent(s)
	default:
		return ui.Dim(s)
	}
}
