// keys.go — the unified input law (add-tui-v2): arrows AND vim keys map
// EVERYWHERE through ONE resolver — never the bubbles table's internal
// keymap. Slice 1 shipped exactly this bug: the tables were never
// Focus()ed, so every table-handled key (arrows, j/k, pgup/pgdn,
// ctrl+u/d) did nothing — only the keys this app handled itself (g/G,
// enter, esc) moved. v2's law: movement is explicit, per-pane, and
// identical in every view.
package tui

import (
	"github.com/charmbracelet/bubbletea"
)

// move describes one resolved navigation intent.
type move int

const (
	moveNone move = iota
	moveUp
	moveDown
	movePageUp
	movePageDown
	moveHalfUp
	moveHalfDown
	moveTop
	moveBottom
)

// resolveMove maps the shared navigation keys — arrows, vim letters,
// page keys — to one intent. This is THE table (add-tui-v2 input fix):
// both families work in every pane because every pane dispatches through
// this resolver.
func resolveMove(s string) move {
	switch s {
	case "up", "k":
		return moveUp
	case "down", "j":
		return moveDown
	case "pgup", "K":
		return movePageUp
	case "pgdown", "J":
		return movePageDown
	case "ctrl+u", "b":
		return moveHalfUp
	case "ctrl+d", "f":
		return moveHalfDown
	case "home", "g":
		return moveTop
	case "end", "G":
		return moveBottom
	default:
		return moveNone
	}
}

// isActivate reports the open/expand keys.
func isActivate(s string) bool { return s == "enter" || s == "l" || s == "right" }

// isBack reports the back keys.
func isBack(s string) bool { return s == "esc" || s == "h" || s == "left" }

// applyMove moves a cursor (index into rows) by one resolved intent,
// clamped to [0, n-1]. half is the half-page step, page the full page.
func applyMove(cur, n, page int, m move) int {
	if n <= 0 {
		return 0
	}
	half := maxInt(page/2, 1)
	if page < 1 {
		page = 1
	}
	switch m {
	case moveUp:
		cur--
	case moveDown:
		cur++
	case movePageUp:
		cur -= page
	case movePageDown:
		cur += page
	case moveHalfUp:
		cur -= half
	case moveHalfDown:
		cur += half
	case moveTop:
		return 0
	case moveBottom:
		return n - 1
	default:
		return cur
	}
	if cur < 0 {
		cur = 0
	}
	if cur > n-1 {
		cur = n - 1
	}
	return cur
}

// keyMsgString is the single place keys are stringified (paste arrives
// as rune sequences; String() joins them — exactly what the editors
// want).
func keyMsgString(k tea.KeyMsg) string { return k.String() }
