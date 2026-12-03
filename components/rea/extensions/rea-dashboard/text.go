package readashboard

import (
	"strings"
	"unicode/utf8"

	"github.com/MichaelKinsy/PiG/extensions/sdk/tui"
)

// Everything the dashboard draws that came from outside (tool arguments, REA results, doctor output, file
// names) passes through sanitize first, so an escape sequence in a target name cannot reach the terminal.

// SGR codes for the few styles the dashboard uses.
const (
	styBold   = "1"
	styDim    = "2"
	styRev    = "7"
	styGreen  = "32"
	styRed    = "31"
	styYellow = "33"
	styCyan   = "36"
)

// seg is a run of text with one style ("" for none).
type seg struct {
	text  string
	style string
}

func styled(text, style string) string {
	if style == "" || text == "" {
		return text
	}
	return "\x1b[" + style + "m" + text + "\x1b[0m"
}

// sanitize replaces control characters, including ESC and newlines, with spaces.
func sanitize(s string) string {
	clean := true
	for _, r := range s {
		if isControl(r) {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if isControl(r) {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isControl(r rune) bool {
	return r < 0x20 || r == 0x7f || r >= 0x80 && r < 0xa0 || r == 0x2028 || r == 0x2029
}

// textWidth is the width of s in terminal cells, matching PiG's TUI width calculation.
func textWidth(s string) int {
	return tui.VisibleWidth(s)
}

// truncate cuts s to at most w cells, ending in an ellipsis when it cut anything.
func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if textWidth(s) <= w {
		return s
	}
	return tui.StripTerminalSequences(tui.TruncateToWidth(s, w, "…", false))
}

// padTo pads s with spaces to w cells; a longer s is truncated.
func padTo(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return tui.StripTerminalSequences(tui.TruncateToWidth(s, w, "…", true))
}

// renderSegs lays segs out in at most w cells and styles each piece.
func renderSegs(segs []seg, w int) string {
	var b strings.Builder
	remaining := w
	for _, s := range segs {
		if remaining <= 0 {
			break
		}
		text := sanitize(s.text)
		if textWidth(text) > remaining {
			text = truncate(text, remaining)
			b.WriteString(styled(text, s.style))
			break
		}
		remaining -= textWidth(text)
		b.WriteString(styled(text, s.style))
	}
	return b.String()
}

// segsWidth is the width of segs laid out unconstrained.
func segsWidth(segs []seg) int {
	n := 0
	for _, s := range segs {
		n += textWidth(sanitize(s.text))
	}
	return n
}

// wrapText wraps s to at most w cells per line. Empty input gives one empty line.
func wrapText(s string, w int) []string {
	s = sanitize(s)
	if w <= 0 || s == "" {
		return []string{""}
	}
	lines := tui.WrapTextWithAnsi(s, w)
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

// short cuts s to n runes for storage, marking the cut.
func short(s string, n int) string {
	s = sanitize(strings.TrimSpace(s))
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	runes := []rune(s)
	return string(runes[:n-1]) + "…"
}
