// command.go — k9s-style command mode: `:` opens a prompt with prefix
// completion (tab cycles), session history (up/down), and a small
// registry. Commands switch views, not projects — except :projects,
// which opens the picker that re-roots the session.
package tui

import (
	"sort"
	"strings"

	"github.com/charmbracelet/bubbletea"
)

// commandSpec is one registry entry.
type commandSpec struct {
	name    string   // canonical spelling, e.g. "testruns"
	aliases []string // accepted spellings, incl. the canonical name
	desc    string
	argHint string // optional argument hint shown in the preview
	run     func(m *Model, arg string) tea.Cmd
}

// commandRegistry is the ordered command set (the `:` preview renders
// name + desc for every entry).
var commandRegistry = []commandSpec{
	{name: "projects", aliases: []string{"projects", "proj"},
		desc: "switch project (re-roots every view)",
		run:  func(m *Model, arg string) tea.Cmd { return m.openPicker(false) }},
	{name: "testruns", aliases: []string{"testruns", "runs"},
		desc: "testrun list — the overview",
		run:  func(m *Model, arg string) tea.Cmd { return m.gotoView(viewRuns) }},
	{name: "suites", aliases: []string{"suites", "suite"},
		desc:    "grouped tree of the selected/newest testrun (in the run view)",
		argHint: "[suite|behaviors|package|file|<label> = default grouping]",
		run:     func(m *Model, arg string) tea.Cmd { return m.openDetailGrouped(arg) }},
	{name: "testcases", aliases: []string{"testcases", "cases"},
		desc: "testcase list (cross-run aggregates)",
		run:  func(m *Model, arg string) tea.Cmd { return m.gotoView(viewCases) }},
	{name: "settings", aliases: []string{"settings"},
		desc: "connection, theme, keybindings",
		run:  func(m *Model, arg string) tea.Cmd { return m.gotoView(viewSettings) }},
	{name: "storage", aliases: []string{"storage"},
		desc: "storage card — usage, quota, retention (read-only)",
		run:  func(m *Model, arg string) tea.Cmd { return m.gotoView(viewStorage) }},
	{name: "theme", aliases: []string{"theme"},
		desc: "theme [auto|light|dark] — no arg cycles",
		run: func(m *Model, arg string) tea.Cmd {
			if arg == "" {
				m.cycleTheme()
				return nil
			}
			return runThemeCommand(m, arg)
		}},
	{name: "dashboards", aliases: []string{"dashboards", "dashboard", "dash"},
		desc: "read-only dashboards: boards, KPI tiles, sparklines (the builder is web)",
		run:  func(m *Model, arg string) tea.Cmd { return m.openDashboards() }},
	{name: "web", aliases: []string{"web", "wopen"},
		desc: "open the current view's deep link in the browser (same as [O])",
		run: func(m *Model, arg string) tea.Cmd {
			if u := m.webURL(); u != "" {
				m.toast = "opening " + u
				return openWebCmd(m.ctx, u)
			}
			m.toast = "no web link for this view"
			return nil
		}},
	{name: "help", aliases: []string{"help"},
		desc: "keyboard map",
		run: func(m *Model, arg string) tea.Cmd {
			m.help = true
			return nil
		}},
	{name: "quit", aliases: []string{"quit", "q", "qa"},
		desc: "quit",
		run: func(m *Model, arg string) tea.Cmd {
			m.quitting = true
			return quitCmd()
		}},
}

// commandState is the `:` mode's editor: buffer, completions, history.
type commandState struct {
	buf         string
	history     []string // oldest → newest, capped
	histIdx     int      // -1 = live edit (not browsing)
	completions []string
	compIdx     int    // tab cycle position
	err         string // last execution error (toast)
}

const commandHistoryCap = 50

// input appends one rune group (typing/paste).
func (c *commandState) input(s string) {
	c.buf += s
	c.refreshCompletions()
}

// backspace deletes the last rune.
func (c *commandState) backspace() {
	r := []rune(c.buf)
	if len(r) > 0 {
		c.buf = string(r[:len(r)-1])
	}
	c.refreshCompletions()
}

// refreshCompletions recomputes the prefix matches (no cycle state).
func (c *commandState) refreshCompletions() {
	c.completions = completeCommand(c.buf)
	c.compIdx = 0
}

// completeCommand returns the aliases matching buf's prefix, ordered.
func completeCommand(buf string) []string {
	b := strings.TrimPrefix(buf, ":")
	if b == "" {
		return nil
	}
	var out []string
	for _, spec := range commandRegistry {
		for _, a := range spec.aliases {
			if strings.HasPrefix(a, b) {
				out = append(out, a)
			}
		}
	}
	sort.Strings(out)
	return out
}

// tabComplete fills the buffer with the next completion (cycling).
func (c *commandState) tabComplete() {
	if len(c.completions) == 0 {
		return
	}
	c.compIdx %= len(c.completions)
	c.buf = c.completions[c.compIdx]
	c.compIdx++
	c.refreshCompletions()
}

// historyUp / historyDown walk the history ring.
func (c *commandState) historyUp() {
	if len(c.history) == 0 {
		return
	}
	if c.histIdx < 0 {
		c.histIdx = len(c.history) - 1
	} else if c.histIdx > 0 {
		c.histIdx--
	}
	c.buf = c.history[c.histIdx]
	c.refreshCompletions()
}

func (c *commandState) historyDown() {
	if c.histIdx < 0 {
		return
	}
	if c.histIdx < len(c.history)-1 {
		c.histIdx++
		c.buf = c.history[c.histIdx]
	} else {
		c.histIdx = -1
		c.buf = ""
	}
	c.refreshCompletions()
}

// pushHistory records one executed command (deduped consecutively).
func (c *commandState) pushHistory(cmd string) {
	if cmd == "" {
		return
	}
	if len(c.history) > 0 && c.history[len(c.history)-1] == cmd {
		return
	}
	c.history = append(c.history, cmd)
	if len(c.history) > commandHistoryCap {
		c.history = c.history[len(c.history)-commandHistoryCap:]
	}
	c.histIdx = -1
}

// execute resolves and runs buf. Returns an error message for unknown
// commands (rendered as a toast).
func (c *commandState) execute(m *Model) tea.Cmd {
	cmd := strings.TrimSpace(strings.TrimPrefix(c.buf, ":"))
	c.buf = ""
	c.completions = nil
	if cmd == "" {
		return nil
	}
	c.pushHistory(cmd)
	// commands may carry one argument ("suites behaviors", "theme dark")
	name, arg, _ := strings.Cut(cmd, " ")
	for _, spec := range commandRegistry {
		for _, a := range spec.aliases {
			if a == name {
				c.err = ""
				return spec.run(m, strings.TrimSpace(arg))
			}
		}
	}
	// unique prefix? run it (k9s muscle memory: :te <tab> → :testruns).
	// Uniqueness is per COMMAND, not per alias — :q prefix-matching quit's
	// three spellings is one command.
	matches := completeCommand(cmd)
	uniq := map[string]commandSpec{}
	for _, spec := range commandRegistry {
		for _, a := range spec.aliases {
			for _, m2 := range matches {
				if a == m2 {
					uniq[spec.name] = spec
					break
				}
			}
		}
	}
	if len(uniq) == 1 {
		// exactly one distinct command: run the registry's spec (the
		// registry walk keeps a deterministic pick — the map is a set)
		for _, spec := range commandRegistry {
			if _, ok := uniq[spec.name]; ok {
				c.err = ""
				return spec.run(m, strings.TrimSpace(arg))
			}
		}
	}
	c.err = "unknown command :" + cmd
	return nil
}

// runThemeCommand applies :theme auto|light|dark (empty cycles).
func runThemeCommand(m *Model, arg string) tea.Cmd {
	switch strings.TrimSpace(arg) {
	case "":
		m.cycleTheme()
	case "auto", "light", "dark":
		m.setTheme(arg)
	default:
		m.cmd.err = "unknown theme " + arg + " (auto | light | dark)"
		return nil
	}
	m.cmd.err = ""
	return nil
}
