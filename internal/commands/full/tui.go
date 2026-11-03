// tui.go — `testorama tui`: the k9s-style terminal dashboard (openspec
// add-tui-v2). A pure API client over the running server's public v1
// API — the same connection surface as upload/watch (--api-url,
// --project, --api-key with TESTORAMA_* env fallbacks), the same SSE
// stream the web live store consumes, and the shared status palette.
// Neither --api-url nor --project is required anymore: missing flags
// prompt in the startup wizard (URL prompt, project picker); both flags
// still work verbatim for scripts. Fat binary only: the implementation
// lives in internal/tui (charm stack), which the thin testo-client
// closure never imports.
package full

import (
	"fmt"
	"os"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/tui"
)

// TUI is the runner for `testorama tui`.
func TUI(args []string) error {
	fs := pflag.NewFlagSet("tui", pflag.ContinueOnError)
	apiURL := fs.StringP("api-url", "a", os.Getenv("TESTORAMA_API_URL"),
		"server base URL (env TESTORAMA_API_URL)")
	project := fs.StringP("project", "p", os.Getenv("TESTORAMA_PROJECT"),
		"project id (env TESTORAMA_PROJECT)")
	apiKey := fs.StringP("api-key", "k", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY); unset for auth mode none")
	timeout := fs.Duration("timeout", 15*time.Second, "per-request HTTP timeout")
	theme := fs.String("theme", "auto", "color theme: auto | light | dark")
	limit := fs.Int("limit", 50, "testrun page size")
	fs.Usage = commands.SubUsage(fs, "testorama tui [flags]",
		"testorama tui --api-url http://testorama:8080 --project acme",
		"TESTORAMA_API_URL=http://127.0.0.1:8080 TESTORAMA_PROJECT=acme testorama tui")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("tui: takes no positional arguments")
	}
	// Persisted client state fills what the flags/env left open (the
	// last server + project + theme from ~/.config/testorama/tui.json).
	// Precedence: flag > env > saved state > startup wizard. The API key
	// is NEVER persisted — it stays where the user put it.
	savedBase, savedProject, savedTheme := tui.LoadState()
	if *apiURL == "" {
		*apiURL = savedBase
	}
	if *project == "" {
		*project = savedProject
	}
	if !fs.Changed("theme") && *theme == "auto" && savedTheme != "" {
		*theme = savedTheme
	}
	// v2: --api-url and --project are optional — the startup wizard
	// prompts for whatever is missing (flags still win for scripts).
	switch *theme {
	case "auto", "light", "dark":
	default:
		return commands.UsageErr("tui: unknown --theme %q (auto | light | dark)", *theme)
	}
	if *limit < 1 || *limit > 500 {
		return commands.UsageErr("tui: --limit must be between 1 and 500")
	}

	// The terminal gate: a full-screen dashboard on a pipe would corrupt
	// machine output (and Bubble Tea without a TTY misbehaves), so refuse
	// clearly instead — same spirit as editors like less/vim.
	if !isTTY(os.Stdout) {
		return fmt.Errorf("tui: stdout is not a terminal — the dashboard needs an interactive terminal " +
			"(for machine output use `testorama test runs --json`)")
	}

	return tui.Run(tui.Config{
		Base:    *apiURL,
		Project: *project,
		APIKey:  *apiKey,
		Timeout: *timeout,
		Theme:   *theme,
		Limit:   *limit,
	})
}

// isTTY reports whether f is an interactive terminal.
func isTTY(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}
