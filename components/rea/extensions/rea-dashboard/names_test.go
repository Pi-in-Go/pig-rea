package readashboard

import (
	"strings"
	"testing"
)

func TestSanitizePigletName(t *testing.T) {
	for in, want := range map[string]string{
		"pig-ls-like":          "pig-ls-like",
		"My Cool_App":          "my-cool-app",
		"  Foo.Bar  ":          "foo-bar",
		"--weird--name--":      "weird-name",
		"UPPER123":             "upper123",
		"a//b\\c":              "a-b-c",
		"héllo wörld":          "h-llo-w-rld",
		"x; rm -rf /":          "x-rm-rf",
		"../../etc":            "etc",
		"":                     "target",
		"!!!":                  "target",
		"日本語":                  "target",
		"already-fine-9":       "already-fine-9",
		"two  spaces\ttab\nnl": "two-spaces-tab-nl",
	} {
		if got := sanitizePigletName(in); got != want {
			t.Errorf("sanitizePigletName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDefaultPigletName(t *testing.T) {
	for in, want := range map[string]string{
		"/bin/ls":                              "pig-ls-like",
		"/Applications/Visual Studio Code.app": "pig-visual-studio-code-like",
		"/opt/tools/Foo_Bar.exe":               "pig-foo-bar-like",
		"/opt/tools/archive.tar.gz":            "pig-archive-tar-like",
		"C:\\Program Files\\Zed\\zed.exe":      "pig-zed-like",
		"https://Example.test/app/main.js":     "pig-example-test-like",
		"/":                                    "pig-target-like",
		"/opt/.hidden":                         "pig-hidden-like",
	} {
		got := defaultPigletName(in)
		if got != want {
			t.Errorf("defaultPigletName(%q) = %q, want %q", in, got, want)
		}
		if sanitizePigletName(got) != got {
			t.Errorf("default name %q is not stable under sanitizing", got)
		}
	}
}

// The request names the piglet, the target and the piglet's own directory, whatever the names are.
func TestDeriveRequestNamesPigletAndTarget(t *testing.T) {
	got := deriveRequest("pig-ls-like", "/bin/ls")
	for _, want := range []string{"a piglet named pig-ls-like ", "works like /bin/ls.", "piglets/pig-ls-like/"} {
		if !strings.Contains(got, want) {
			t.Errorf("request lacks %q:\n%s", want, got)
		}
	}
}

func TestInvestigateRequestNamesTheTarget(t *testing.T) {
	got := investigateRequest("/bin/ls", "  what does it link against?  ")
	if !strings.Contains(got, "/bin/ls") || !strings.Contains(got, "Question: what does it link against?") || !strings.Contains(got, `"rea"`) {
		t.Fatalf("got %q", got)
	}
}

func TestTabFromArgs(t *testing.T) {
	for in, want := range map[string]tabID{"": tabInvestigation, "targets": tabTargets, "Prov": tabProviders, "about now": tabAbout, "zzz": tabInvestigation, "inv": tabInvestigation} {
		if got := tabFromArgs(in); got != want {
			t.Errorf("tabFromArgs(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestSanitizeAndWidth(t *testing.T) {
	if got := sanitize("a\x1b[31mb\nc\x07"); got != "a [31mb c " {
		t.Fatalf("sanitize = %q", got)
	}
	if textWidth("日本") != 4 || textWidth("é") != 1 || textWidth("e\u0301") != 1 {
		t.Fatal("textWidth")
	}
	if got := truncate("abcdef", 4); got != "abc…" {
		t.Fatalf("truncate = %q", got)
	}
	if got := truncate("日本語", 4); textWidth(got) > 4 || !strings.HasSuffix(got, "…") {
		t.Fatalf("truncate wide = %q", got)
	}
	if truncate("abc", 0) != "" || truncate("abcdef", 1) != "…" {
		t.Fatal("truncate edges")
	}
	if got := tailFit("/very/long/path/to/file.bin", 12); textWidth(got) > 12 || !strings.HasSuffix(got, "file.bin") || !strings.HasPrefix(got, "…") {
		t.Fatalf("tailFit = %q", got)
	}
	for _, line := range wrapText("日本語のテキスト and some words", 7) {
		if textWidth(line) > 7 {
			t.Fatalf("wrapText line %q", line)
		}
	}
}

func TestEmojiAndZeroWidthTextWidth(t *testing.T) {
	// BMP emoji (✅, ⭐, ⚡), SMP flag emoji, and combining marks must match terminal cell width.
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"✅", 2},
		{"⭐", 2},
		{"⚡", 2},
		{"🇺🇸", 2},
		{"a\u0301b", 2},
	} {
		if got := textWidth(tc.in); got != tc.want {
			t.Errorf("textWidth(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// Truncate and wrap must never exceed the requested width even with BMP/SMP emoji.
	s := "✅ ⭐ ⚡ 🇺🇸 target"
	for _, w := range []int{1, 2, 3, 4, 5, 6, 8, 10} {
		if got := truncate(s, w); textWidth(got) > w {
			t.Errorf("truncate(%q, %d) = %q has width %d", s, w, got, textWidth(got))
		}
		if w >= 2 { // a 2-cell wide emoji cannot be split into a 1-cell column
			for _, line := range wrapText(s, w) {
				if textWidth(line) > w {
					t.Errorf("wrapText(%q, %d) line %q has width %d", s, w, line, textWidth(line))
				}
			}
		}
	}
}

func TestParseKey(t *testing.T) {
	for in, want := range map[string]key{
		"\x1b[A": {kind: keyUp}, "\x1bOB": {kind: keyDown}, "\x1b[1;5C": {kind: keyRight}, "\x1b[D": {kind: keyLeft},
		"\r": {kind: keyEnter}, "\x1b": {kind: keyEsc}, "\t": {kind: keyTab}, "\x1b[Z": {kind: keyShiftTab},
		"\x1b[5~": {kind: keyPageUp}, "\x1b[6~": {kind: keyPageDown}, "\x1b[H": {kind: keyHome}, "\x1b[4~": {kind: keyEnd},
		"q": {kind: keyText, r: 'q'}, "\x1b[113u": {kind: keyText, r: 'q'}, "\x1b[9u": {kind: keyTab}, "\x1b[9;2u": {kind: keyShiftTab},
		"\x03": {kind: keyCtrlC}, "\x1b[99;5u": {kind: keyCtrlC}, "\x1b[113;1:3u": {}, "\x1b[1;1:3A": {}, "": {}, "\x1bx": {}, "\x1b[<0;1;1M": {},
	} {
		if got := parseKey(in); got != want {
			t.Errorf("parseKey(%q) = %+v, want %+v", in, got, want)
		}
	}
}

func TestParseKeyKittyLockBitsAndAlternateForms(t *testing.T) {
	for in, want := range map[string]key{
		"\x1b[27;129u":   {kind: keyEsc},          // Esc + NumLock (1 + 128)
		"\x1b[27;65u":    {kind: keyEsc},          // Esc + CapsLock (1 + 64)
		"\x1b[27;193u":   {kind: keyEsc},          // Esc + CapsLock + NumLock
		"\x1b[99;69u":    {kind: keyCtrlC},        // Ctrl+C + CapsLock (1 + 4 + 64)
		"\x1b[99;133u":   {kind: keyCtrlC},        // Ctrl+C + NumLock (1 + 4 + 128)
		"\x1b[13;129u":   {kind: keyEnter},        // Enter + NumLock
		"\x1b[9;130u":    {kind: keyShiftTab},     // Shift+Tab + NumLock (1 + 1 + 128)
		"\x1b[113:81;2u": {kind: keyText, r: 'Q'}, // Shifted alternate-key Kitty form
		"\x1b[113;129u":  {kind: keyText, r: 'q'}, // Printable + NumLock
		"\x1b[27;129:3u": {},                      // Key release with NumLock dropped
		"\x1b[99;69:3u":  {},                      // Ctrl+C release dropped
		"\x1b[1;129A":    {kind: keyUp},           // Up arrow + NumLock
		"\x1b[1;129B":    {kind: keyDown},         // Down arrow + NumLock
	} {
		if got := parseKey(in); got != want {
			t.Errorf("parseKey(%q) = %+v, want %+v", in, got, want)
		}
	}
}
