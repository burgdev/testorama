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
		if _, err := tmp.Write(data); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			return downloadDoneMsg{att: att, err: err}
		}
		tmp.Close()
		_ = base
		return downloadDoneMsg{att: att, path: tmp.Name(), runID: runID, resultID: resultID}
	}
}

// execOpenCmd builds the tea.Exec command that suspends the TUI and runs
// the opener for path. choice follows: text/* (and extensionless unknown
// small files) → $EDITOR fallback $PAGER; images and other binaries →
// xdg-open when present; otherwise print the path (the model shows it in
// the toast — the user can still copy it).
func execOpenCmd(att attMeta, path string) tea.Cmd {
	opener, label := chooseOpener(att, path)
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

// chooseOpener resolves the opener command for one attachment.
func chooseOpener(att attMeta, path string) (*exec.Cmd, string) {
	mime := strings.ToLower(strings.TrimSpace(att.ContentType))
	name := strings.ToLower(att.DisplayName())
	isText := strings.HasPrefix(mime, "text/") || mime == "application/json" ||
		mime == "" && !isBinaryExt(filepath.Ext(name))
	if isText {
		// EDITOR/PAGER may carry arguments ("code -w", "less -R") — split
		// fields and append the file path.
		if ed := os.Getenv("EDITOR"); ed != "" {
			return commandWithArgs(ed, path), att.DisplayName() + " (" + ed + ")"
		}
		if pg := os.Getenv("PAGER"); pg != "" {
			return commandWithArgs(pg, path), att.DisplayName() + " (" + pg + ")"
		}
		// xdg-open as a last resort for text too (a GUI editor may own it)
		if xdg, err := exec.LookPath("xdg-open"); err == nil {
			return exec.Command(xdg, path), "xdg-open " + att.DisplayName()
		}
		return nil, ""
	}
	if xdg, err := exec.LookPath("xdg-open"); err == nil {
		return exec.Command(xdg, path), att.DisplayName() + " (xdg-open)"
	}
	return nil, ""
}

// commandWithArgs splits an EDITOR/PAGER value ("code -w") and appends
// the file path.
func commandWithArgs(prog, path string) *exec.Cmd {
	fields := strings.Fields(prog)
	return exec.Command(fields[0], append(fields[1:], path)...)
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
func openWebCmd(url string) tea.Cmd {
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
	c := exec.Command(bin, url)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return execDoneMsg{label: url, err: err}
	})
}

// editAttExecCmd suspends the TUI for $EDITOR on path (the 4.1 EDIT
// round-trip; the exit lands as execDoneMsg with editedPath set).
func editAttExecCmd(path string) tea.Cmd {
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
	c := exec.Command(ed, path)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return execDoneMsg{label: path, editedPath: path, err: err}
	})
}
