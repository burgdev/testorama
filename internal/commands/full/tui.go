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
	commands.RegisterVerbosityFlags(fs)
	apiURL := fs.StringP("api-url", "a", os.Getenv("TESTORAMA_API_URL"),
		"server base URL (env TESTORAMA_API_URL); with a PATH argument an offline scratch server is used instead")
	project := fs.StringP("project", "p", os.Getenv("TESTORAMA_PROJECT"),
		"project id (env TESTORAMA_PROJECT)")
	apiKey := fs.StringP("api-key", "k", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY; unset for auth mode none)")
	timeout := fs.Duration("timeout", 15*time.Second, "per-request HTTP timeout")
	theme := fs.String("theme", "auto", "color theme: auto | light | dark")
	limit := fs.Int("limit", 50, "testrun page size")
	importFormat := fs.String("import-format", os.Getenv("TESTORAMA_IMPORT_FORMAT"),
		"offline PATH mode: force the import format (allure-results | junit | allure2-report | allure3-report), bypassing sniffing (env TESTORAMA_IMPORT_FORMAT)")
	maxAttachment := fs.String("max-attachment", os.Getenv("TESTORAMA_IMPORT_MAX_ATTACHMENT"),
		"offline PATH mode: attachment size cap in human units (b/kb/mb/gb; a bare number = MB). Oversized attachments skip + record, never fatal (env TESTORAMA_IMPORT_MAX_ATTACHMENT)")
	fs.Usage = commands.SubUsage(fs, "testorama tui [flags] [PATH]",
		"testorama tui --api-url http://testorama:8080 --project acme",
		"testorama tui ./allure-results",
		"TESTORAMA_API_URL=http://127.0.0.1:8080 TESTORAMA_PROJECT=acme testorama tui")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 1 {
		return commands.UsageErr("tui: at most one positional PATH (a local results/report directory for offline mode)")
	}
	// Persisted client state fills what the flags/env left open (the
	// last server + project + theme from ~/.config/testorama/tui.json).
	// Precedence: flag > env > stored login (add-cli-login — an explicit
	// `testo login` is stronger intent than the last wizard pick) > saved
	// state > startup wizard. The stored login's TOKEN is the one secret
	// that may ride along (it is a token, not a password; 0600 in
	// cli.json) — the wizard itself still never asks for keys.
	savedBase, savedProject, savedTheme := tui.LoadState()
	var urlNote string
	if *apiURL == "" {
		*apiURL, urlNote = commands.StoredAPIURL("")
		commands.WarnStoredLogin(urlNote)
	}
	if *apiURL == "" {
		*apiURL = savedBase
	}
	if *project == "" {
		*project = savedProject
	}
	if !fs.Changed("theme") && *theme == "auto" && savedTheme != "" {
		*theme = savedTheme
	}
	// API key precedence (add-cli-login): flag > env > the stored login
	// — and a stored token only rides to its own server. A corrupt store
	// surfaces identically through the URL and the key layer — the note
	// prints once per invocation, not twice.
	key, keyNote := commands.StoredAPIKey(*apiURL, *apiKey)
	if keyNote != "" && keyNote != urlNote {
		commands.WarnStoredLogin(keyNote)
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

	// OFFLINE MODE (add-offline-report task 4): `testorama tui PATH`
	// ingests the local directory into a scratch workspace (removed on
	// every exit) and renders THE SAME views through an ephemeral
	// loopback server — no setup, no network, zero view drift.
	if fs.NArg() == 1 {
		return tuiOffline(fs.Arg(0), tuiRun{
			timeout: *timeout, theme: *theme, limit: *limit,
			formatID: *importFormat, maxAttachment: *maxAttachment,
		})
	}

	return tui.Run(tui.Config{
		Base:    *apiURL,
		Project: *project,
		APIKey:  key,
		Timeout: *timeout,
		Theme:   *theme,
		Limit:   *limit,
	})
}

// isTTY reports whether f is an interactive terminal.
func isTTY(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}
