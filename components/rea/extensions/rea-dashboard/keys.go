package readashboard

import (
	"strings"

	"github.com/MichaelKinsy/PiG/extensions/sdk/tui"
)

type keyKind int

const (
	keyNone keyKind = iota
	keyUp
	keyDown
	keyLeft
	keyRight
	keyEnter
	keyEsc
	keyTab
	keyShiftTab
	keyPageUp
	keyPageDown
	keyHome
	keyEnd
	keyCtrlC
	keyText
)

type key struct {
	kind keyKind
	r    rune
}

// parseKey decodes one terminal input chunk using sdk/tui's key matcher so Kitty CSI-u lock bits,
// alternate-key forms, modifyOtherKeys, and legacy/application-cursor sequences are handled consistently.
// Kitty key releases are dropped.
func parseKey(data string) key {
	if data == "" || tui.IsKeyRelease(data) {
		return key{}
	}
	switch {
	case tui.MatchesKey(data, tui.Key.Ctrl("c")):
		return key{kind: keyCtrlC}
	case tui.MatchesKey(data, tui.Key.Escape):
		return key{kind: keyEsc}
	case tui.MatchesKey(data, tui.Key.Enter) || data == "\n":
		return key{kind: keyEnter}
	case tui.MatchesKey(data, tui.Key.Shift(tui.Key.Tab)):
		return key{kind: keyShiftTab}
	case tui.MatchesKey(data, tui.Key.Tab):
		return key{kind: keyTab}
	case tui.MatchesKey(data, tui.Key.Up):
		return key{kind: keyUp}
	case tui.MatchesKey(data, tui.Key.Down):
		return key{kind: keyDown}
	case tui.MatchesKey(data, tui.Key.Left):
		return key{kind: keyLeft}
	case tui.MatchesKey(data, tui.Key.Right):
		return key{kind: keyRight}
	case tui.MatchesKey(data, tui.Key.PageUp):
		return key{kind: keyPageUp}
	case tui.MatchesKey(data, tui.Key.PageDown):
		return key{kind: keyPageDown}
	case tui.MatchesKey(data, tui.Key.Home) || data == "\x1b[1~":
		return key{kind: keyHome}
	case tui.MatchesKey(data, tui.Key.End) || data == "\x1b[4~":
		return key{kind: keyEnd}
	}
	if ch, ok := tui.DecodePrintableKey(data); ok {
		runes := []rune(ch)
		if len(runes) == 1 && runes[0] >= ' ' && runes[0] != 0x7f {
			return key{kind: keyText, r: runes[0]}
		}
	}
	if !strings.HasPrefix(data, "\x1b") {
		runes := []rune(data)
		if len(runes) == 1 && runes[0] >= ' ' && runes[0] != 0x7f {
			return key{kind: keyText, r: runes[0]}
		}
		return key{}
	}
	// Fallback for modified arrow/home/end CSI forms (e.g. Ctrl+Right "\x1b[1;5C")
	// where modifiers other than Shift on Tab are ignored.
	if len(data) >= 3 && (data[1] == '[' || data[1] == 'O') {
		switch data[len(data)-1] {
		case 'A':
			return key{kind: keyUp}
		case 'B':
			return key{kind: keyDown}
		case 'C':
			return key{kind: keyRight}
		case 'D':
			return key{kind: keyLeft}
		case 'H':
			return key{kind: keyHome}
		case 'F':
			return key{kind: keyEnd}
		}
	}
	return key{}
}
