// exec.go — attachments: `o`/enter downloads the blob under the cursor
// (the result-scoped document API's attachment stream — add-offline-
// report task 2) to a temp file and opens it OUTSIDE the TUI with the
// terminal suspended (tea.Exec): $EDITOR for text, $PAGER fallback,
// xdg-open for images/binaries, and when no opener exists the path
// prints in the status bar (never a dead end).
package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbletea"
)

// execDoneMsg carries the result of one tea.Exec run back into the loop.
type execDoneMsg struct {
	label      string // what was opened (for the toast)
	err        error
	editedPath string // set by the attachment EDIT round-trip (4.1): the file $EDITOR finished with
}

// downloadDoneMsg lands when an attachment download finishes (bytes in a
// temp file, ready to open).
type downloadDoneMsg struct {
	att      attMeta
	path     string
	err      error
	runID    string
	resultID string
}

// openAttachmentCmd downloads att to a temp file (named by its extension)
// and returns the open command. resultID scopes the API's attachment
// route (the server pairs the hash with the result — add-offline-report
// task 2). The download runs in the command
// goroutine — the TUI stays live (a status toast says what's happening).
func (m *Model) openAttachmentCmd(runID, resultID string, att attMeta) tea.Cmd {
	f := m.fetch
	base := m.cfg.Base
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if att.Missed || att.ID == "" {
			return downloadDoneMsg{att: att, err: fmt.Errorf("the attachment blob is pruned or missing from storage")}
		}
		data, err := f.downloadAttachment(ctx, runID, resultID, att.ID)
		if err != nil {
			return downloadDoneMsg{att: att, err: err}
		}
		ext := att.Ext
		if ext == "" {
			ext = filepath.Ext(att.DisplayName())
		}
		if ext == "" {
			ext = ".bin"
		}
		tmp, err := os.CreateTemp("", "testorama-att-*"+ext)
		if err != nil {
			return downloadDoneMsg{att: att, err: err}
		}
		if err := writeSpool(tmp, data); err != nil {
			_ = os.Remove(tmp.Name()) // an abort path: the spool's own error is returned; the removal only reclaims the scratch (fix-lint-gosec, R-LG-2)
			return downloadDoneMsg{att: att, err: err}
		}
		_ = base
		return downloadDoneMsg{att: att, path: tmp.Name(), runID: runID, resultID: resultID}
	}
}

// spoolFile is the slice of *os.File writeSpool needs (the seam of the
// close test: a file whose Close fails).
type spoolFile interface {
	Write([]byte) (int, error)
	Close() error
	Name() string
}

// writeSpool writes an attachment's bytes into the temp file the TUI
// just created and CLOSES it, the close checked: the file was written,
// so a close that fails (EIO or ENOSPC on the flush, a network
// filesystem) means the viewer would open a file the TUI cannot vouch
// for; the error surfaces to the caller, which discards the spool
// (fix-lint-gosec, R-LG-2; oracle M-G3: TestWriteSpoolSurfacesTheCloseError).
func writeSpool(tmp spoolFile, data []byte) error {
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close() // an abort path: the write's own error is returned; the close only releases the descriptor (fix-lint-gosec, R-LG-2)
		return err
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmp.Name(), err)
	}
	return nil
}

// THE TWO LIFETIMES of a child the TUI starts (openspec fix-lint-context,
// R-LC-4). A VIEWER the TUI waits for ($EDITOR, $PAGER: tea.ExecProcess
// suspends the loop until it exits) runs on the TUI's OWN context, so
// quitting the TUI ends the viewer it started. An OPENER (xdg-open,
// $BROWSER) must OUTLIVE the command that opened it: it runs on
// detachedFrom(ctx), the TUI's context with the cancellation dropped
// (R-LC-2's detach), so a cancel never kills the user's browser.
// ctx is the model's, the run's own context (Run).

// detachedFrom is the openers' context: the parent's values kept, its
// cancellation dropped, so the browser outlives the TUI's cancel.
func detachedFrom(parent context.Context) context.Context { return context.WithoutCancel(parent) }

// execOpenCmd builds the tea.Exec command that suspends the TUI and runs
// the opener for path. choice follows: text/* (and extensionless unknown
// small files) → $EDITOR fallback $PAGER; images and other binaries →
// xdg-open when present; otherwise print the path (the model shows it in
// the toast — the user can still copy it).
func execOpenCmd(ctx context.Context, att attMeta, path string) tea.Cmd {
	opener, label := chooseOpener(ctx, att, path)
	if opener == nil {
		return func() tea.Msg {
			return execDoneMsg{label: "saved " + path + " (no opener found — EDITOR, PAGER and xdg-open are all unset)"}
		}
	}
	c := opener
	name := label
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return execDoneMsg{label: name, err: err}
	})
}

// chooseOpener resolves the opener command for one attachment: the
// text branch's $EDITOR/$PAGER on ctx (the viewer the TUI waits for),
// the xdg-open branches on detachedFrom(ctx) (the opener that outlives
// the TUI's cancel).
func chooseOpener(ctx context.Context, att attMeta, path string) (*exec.Cmd, string) {
	mime := strings.ToLower(strings.TrimSpace(att.ContentType))
	name := strings.ToLower(att.DisplayName())
	isText := strings.HasPrefix(mime, "text/") || mime == "application/json" ||
		mime == "" && !isBinaryExt(filepath.Ext(name))
	if isText {
		// EDITOR/PAGER may carry arguments ("code -w", "less -R") — split
		// fields and append the file path.
		if ed := os.Getenv("EDITOR"); ed != "" {
			return commandWithArgs(ctx, ed, path), att.DisplayName() + " (" + ed + ")"
		}
		if pg := os.Getenv("PAGER"); pg != "" {
			return commandWithArgs(ctx, pg, path), att.DisplayName() + " (" + pg + ")"
		}
		// xdg-open as a last resort for text too (a GUI editor may own it)
		if xdg, err := exec.LookPath("xdg-open"); err == nil {
			return exec.CommandContext(detachedFrom(ctx), xdg, path), "xdg-open " + att.DisplayName() //nolint:gosec // G204: xdg is xdg-open from LookPath (a constant name); the argv carries one path, the TUI's own spool under os.TempDir (os.CreateTemp's constant prefix and an extension taken from the attachment, which CreateTemp keeps inside the temp dir by refusing a separator); no shell (fix-lint-gosec, R-LG-6)
		}
		return nil, ""
	}
	if xdg, err := exec.LookPath("xdg-open"); err == nil {
		return exec.CommandContext(detachedFrom(ctx), xdg, path), att.DisplayName() + " (xdg-open)" //nolint:gosec // G204: the same opener and the same spool path as the text branch above (xdg-open from LookPath, the TUI's own temp file); no shell (fix-lint-gosec, R-LG-6)
	}
	return nil, ""
}

// commandWithArgs splits an EDITOR/PAGER value ("code -w") and appends
// the file path: a viewer the TUI waits for, on the TUI's own context.
func commandWithArgs(ctx context.Context, prog, path string) *exec.Cmd {
	fields := strings.Fields(prog)
	return exec.CommandContext(ctx, fields[0], append(fields[1:], path)...) //nolint:gosec // G204: fields are the user's own $EDITOR or $PAGER split on blanks and the last argument is the TUI's own spool path under os.TempDir; G702: the taint source is that environment variable, the user's own configuration, never a network input: a viewer the TUI waits for, started with an argv and no shell (fix-lint-gosec, R-LG-6)
}

// binaryExts are extensions xdg-open owns (images, video, archives,
// office documents, pdfs, traces).
var binaryExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".bmp": true,
	".svg": true, ".ico": true, ".mp4": true, ".webm": true, ".mov": true,
	".zip": true, ".gz": true, ".tar": true, ".7z": true, ".bz2": true,
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
	".ppt": true, ".pptx": true, ".har": true, ".pcap": true, ".bin": true,
}

func isBinaryExt(ext string) bool { return binaryExts[strings.ToLower(ext)] }

// openWebCmd opens one URL in the user's browser ($BROWSER wins, then
// xdg-open) — the [O] web-open law (4.3): every view's context carries
// a deep link into the web UI.
func openWebCmd(ctx context.Context, url string) tea.Cmd {
	bin := os.Getenv("BROWSER")
	if bin == "" {
		if xdg, err := exec.LookPath("xdg-open"); err == nil {
			bin = xdg
		}
	}
	if bin == "" {
		return func() tea.Msg {
			return execDoneMsg{label: url + " (no browser found — $BROWSER and xdg-open are unset)"}
		}
	}
	c := browserCommand(ctx, bin, url)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return execDoneMsg{label: url, err: err}
	})
}

// browserCommand builds the browser command on the openers' detached
// context: the browser outlives the TUI's cancel.
func browserCommand(ctx context.Context, bin, url string) *exec.Cmd {
	return exec.CommandContext(detachedFrom(ctx), bin, url) //nolint:gosec // G204: bin is the user's own $BROWSER, else xdg-open from LookPath; the argv carries one URL, webURL()'s deep link: the user's own configured base URL (cfg.Base) with the project PathEscape'd and the run, result or attachment ids the server itself minted; G702: the taint source is that environment variable, $BROWSER: the user's own configuration, one binary and never a shell (fix-lint-gosec, R-LG-6)
}

// editAttExecCmd suspends the TUI for $EDITOR on path (the 4.1 EDIT
// round-trip; the exit lands as execDoneMsg with editedPath set).
func editAttExecCmd(ctx context.Context, path string) tea.Cmd {
	ed := os.Getenv("EDITOR")
	if ed == "" {
		ed = os.Getenv("VISUAL")
	}
	if ed == "" {
		return func() tea.Msg {
			return execDoneMsg{label: path, editedPath: path,
				err: fmt.Errorf("no $EDITOR/$VISUAL set — edit %s yourself and re-open", path)}
		}
	}
	return tea.ExecProcess(editorCommand(ctx, ed, path), func(err error) tea.Msg {
		return execDoneMsg{label: path, editedPath: path, err: err}
	})
}

// editorCommand builds the $EDITOR/$VISUAL command on the TUI's own
// context: a viewer the TUI waits for, so the TUI's cancel ends it (the
// cancel reaches the child through CommandContext, never a signal).
func editorCommand(ctx context.Context, ed, path string) *exec.Cmd {
	return exec.CommandContext(ctx, ed, path) //nolint:gosec // G204: ed is the user's own $EDITOR or $VISUAL and the path is the TUI's own spool under os.TempDir; G702: the taint source is that environment variable, the user's own configuration, never a network input: a viewer the TUI waits for, an argv and no shell (fix-lint-gosec, R-LG-6)
}
