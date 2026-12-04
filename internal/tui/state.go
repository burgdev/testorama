// state.go — the TUI's persisted client state (add-tui-v2): the server
// URL, the last project, and the theme choice survive sessions in
// ~/.config/testorama/tui.json (best-effort everywhere — a missing,
// unreadable or corrupt file is never an error, the wizard just asks).
// Secrets are NEVER stored: the API key stays in the env/flag where the
// user put it.
package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// tuiState is the persisted slice of Config (plus the theme mode).
type tuiState struct {
	Base    string `json:"baseUrl,omitempty"`
	Project string `json:"project,omitempty"`
	Theme   string `json:"theme,omitempty"`
}

// statePath resolves the state file: TESTORAMA_TUI_STATE wins (tests),
// then the XDG config dir's testorama/ subtree.
func statePath() string {
	if p := os.Getenv("TESTORAMA_TUI_STATE"); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "testorama", "tui.json")
}

// LoadState is the exported read for the command surface (the model
// uses the same reader internally).
func LoadState() (base, project, theme string) {
	st := loadState()
	return st.Base, st.Project, st.Theme
}

// loadState reads the state file (zero value on any failure).
func loadState() tuiState {
	var s tuiState
	p := statePath()
	if p == "" {
		return s
	}
	data, err := os.ReadFile(p) //nolint:gosec // G304: p is statePath(), the user's own TESTORAMA_TUI_STATE file, else the XDG config dir's testorama/tui.json: the user's own configuration, never a network input (fix-lint-gosec, R-LG-4)
	if err != nil {
		return s
	}
	_ = json.Unmarshal(data, &s) // corrupt file ⇒ zero value, the wizard asks
	return s
}

// saveState writes the state file best-effort (create the dir; ignore
// every error — persistence is a convenience, never a gate).
func saveState(s tuiState) {
	p := statePath()
	if p == "" || (s.Base == "" && s.Project == "" && s.Theme == "") {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(p, data, 0o600)
}

// persist records the model's current connection + theme (called at the
// mutation points: wizard submit, project pick, theme change).
func (m *Model) persist() {
	saveState(tuiState{Base: m.cfg.Base, Project: m.cfg.Project, Theme: m.theme.Mode()})
}
