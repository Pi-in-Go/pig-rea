package frontend

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	fe "github.com/MichaelKinsy/PiG/extensions/sdk/frontend"
	"github.com/MichaelKinsy/PiG/extensions/sdk/tui"
	ternfe "github.com/MichaelKinsy/pigpen/piglets/pig-tern/frontend"
	"github.com/stencil-hq/tern-sdk/go/tern"
	"github.com/stencil-hq/tern-sdk/go/tern/ui"
)

const (
	reaBrandName    = "pig-rea"
	reaBrandVersion = "0.1.0"
	reaToolPrefix   = "mcp__rea__"
)

// reaTargetKeys mirrors components/rea/extensions/rea-dashboard/calls.go:332-337
// so tool cards show the same primary target argument in Tern as in the ANSI renderer.
var reaTargetKeys = []string{"path", "file", "file_path", "binary", "artifact", "target", "url", "apk", "ipa", "bundle", "dir", "directory", "input"}

// Frontend is the factory symbol discovered by PiG's fused Piglet builder.
// Inside Tern (TERM_PROGRAM=tern, not inside a multiplexer, PIG_TUI_NATIVE!=0)
// it opens pig-tern's native session with pig-rea's brand and hooks; outside
// Tern it returns (nil, nil) so PiG's stock terminal UI runs unchanged.
func Frontend() fe.Frontend {
	return reaNativeFrontend{
		inner: ternfe.FrontendWith(ternfe.Options{
			Brand: &ternfe.Brand{
				Name:    reaBrandName,
				Version: reaBrandVersion,
				Welcome: reaWelcomeNode,
			},
			ToolMapper:      reaToolMapper,
			DockLinesMapper: reaDockLinesMapper,
			OverlayMapper:   reaOverlayMapper,
			FooterFilter:    reaFooterFilter,
			StructuredTranscript: fe.StructuredTranscriptOptions{
				Toasts:         true,
				AssistantTurns: true,
				FormCards:      true,
			},
		}),
	}
}

type reaNativeFrontend struct {
	inner fe.Frontend
}

func (f reaNativeFrontend) Open(env fe.Env) (fe.Session, error) {
	if env.Getenv == nil {
		return nil, nil
	}
	sess, err := f.inner.Open(env)
	if err != nil || sess == nil {
		return sess, err
	}
	return &reaNativeSession{Session: sess}, nil
}

// reaNativeSession wraps pig-tern's session to preserve pig-rea's welcome card
// when rea-dashboard installs its custom header via SetHeaderRenderer.
// PiG's built-in header arrives with a Click area so pig-tern invokes
// Brand.Welcome; when rea-dashboard replaces the header on the next frame, the
// updated fe.Lines has Click == nil (and renders empty before the first doctor
// tick), causing pig-tern's mainNodeFor to drop card[rea.welcome] in favor of a
// hidden ansi node. Until the first transcript message arrives, we keep the
// startup header node intact (re-attaching the original header lines/Click if
// overwritten by an empty or REA-header update) so card[rea.welcome] stays
// visible, matching how the terminal UI keeps its header until messages scroll.
type reaNativeSession struct {
	fe.Session
	headerID      string
	headerNode    fe.Lines
	hasHeader     bool
	hasTranscript bool
}

func (s *reaNativeSession) StructuredTranscript() fe.StructuredTranscriptOptions {
	if st, ok := s.Session.(fe.StructuredTranscriptSession); ok {
		return st.StructuredTranscript()
	}
	return fe.StructuredTranscriptOptions{}
}

func (s *reaNativeSession) Screen() (fe.Screen, bool) {
	if sc, ok := s.Session.(fe.ScreenSession); ok {
		return sc.Screen()
	}
	return fe.Screen{}, false
}

func (s *reaNativeSession) ProgramStatus(report string) {
	if ps, ok := s.Session.(fe.ProgramStatusSession); ok {
		ps.ProgramStatus(report)
	}
}

func (s *reaNativeSession) Apply(frame fe.Frame) error {
	if len(frame.Ops) == 0 {
		return s.Session.Apply(frame)
	}
	var ops []fe.Op
	copied := false
	for i, op := range frame.Ops {
		if op.Region != fe.RegionMain {
			if copied {
				ops = append(ops, op)
			}
			continue
		}
		switch op.Node.(type) {
		case fe.MarkdownText, fe.AssistantTurn, fe.ToolCard, fe.Thinking:
			s.hasTranscript = true
		}
		if op.Kind == fe.Insert {
			if lines, ok := op.Node.(fe.Lines); ok && isPiGStartupHeader(lines) {
				s.headerID = op.ID
				s.headerNode = lines
				s.hasHeader = true
			}
			if copied {
				ops = append(ops, op)
			}
			continue
		}
		if s.hasHeader && !s.hasTranscript && op.ID == s.headerID {
			if op.Kind == fe.Remove {
				s.hasHeader = false
				if copied {
					ops = append(ops, op)
				}
				continue
			}
			if lines, ok := op.Node.(fe.Lines); ok && !isPiGStartupHeader(lines) {
				if !copied {
					ops = make([]fe.Op, 0, len(frame.Ops))
					ops = append(ops, frame.Ops[:i]...)
					copied = true
				}
				// Drop the update that would replace card[rea.welcome] with a
				// blank/ANSI header node while the transcript is still empty.
				continue
			}
		}
		if copied {
			ops = append(ops, op)
		}
	}
	if copied {
		frame.Ops = ops
	}
	return s.Session.Apply(frame)
}

func isPiGStartupHeader(lines fe.Lines) bool {
	if lines.Click == nil || len(lines.Lines) == 0 {
		return false
	}
	joined := tui.StripTerminalSequences(strings.Join(lines.Lines, "\n"))
	return strings.Contains(joined, "ctrl+o") &&
		(strings.Contains(joined, "interrupt") || strings.Contains(joined, "startup help"))
}

// reaWelcomeNode builds pig-rea's native Tern welcome card when PiG's startup
// header arrives. Mirrors components/rea/extensions/rea-dashboard/header.go:20-48.
func reaWelcomeNode(ctx ternfe.WelcomeContext) (tern.WireNode, bool) {
	name := strings.TrimSpace(ctx.Name)
	if name == "" {
		name = reaBrandName
	}
	head := "◆ " + name
	if v := strings.TrimSpace(ctx.Version); v != "" {
		head += " v" + strings.TrimPrefix(v, "v")
	}
	children := []tern.WireNode{
		{
			ID: ctx.ID + ".sub",
			K:  tern.KindText,
			P: map[string]any{
				"spans": []any{
					map[string]any{"t": "Reverse Engineer Anything", "s": "muted"},
					map[string]any{"t": " · ", "s": "dim"},
					map[string]any{"t": "/rea", "s": "mono"},
					map[string]any{"t": " dashboard · ", "s": "dim"},
					map[string]any{"t": "alt+r", "s": "mono"},
					map[string]any{"t": " shortcut · ", "s": "dim"},
					map[string]any{"t": "/rea-runtime", "s": "mono"},
					map[string]any{"t": " runtime", "s": "dim"},
				},
			},
		},
	}
	return tern.WireNode{
		ID: ctx.ID,
		K:  tern.KindCard,
		P: map[string]any{
			"role": "rea.welcome",
			"head": head,
		},
		C: children,
	}, true
}

// reaToolMapper maps direct REA MCP tool calls (mcp__rea__*) to native Tern
// tool cards matching components/rea/extensions/rea-dashboard/cards.go:13-96.
func reaToolMapper(id string, tool fe.ToolCard) (ternfe.ToolPresentation, bool) {
	if !strings.HasPrefix(tool.Name, reaToolPrefix) {
		return ternfe.ToolPresentation{}, false
	}
	shortName := strings.TrimPrefix(tool.Name, reaToolPrefix)
	label := reaToolLabel(shortName)
	target := reaExtractTarget(tool.Arguments)
	targetKind := "text"
	if target != "" && (strings.HasPrefix(target, "/") || strings.HasPrefix(target, "~/") || strings.Contains(target, "/")) {
		targetKind = "path"
	}

	var badges []any
	switch tool.Status {
	case fe.ToolRunning:
		badges = append(badges, map[string]any{"text": "running", "tone": "accent"})
	case fe.ToolError:
		badges = append(badges, map[string]any{"text": "error", "tone": "error"})
	case fe.ToolDone:
		badges = append(badges, map[string]any{"text": "ok", "tone": "success"})
	}

	var meta []any
	var body []tern.WireNode
	if tool.Status != fe.ToolRunning && strings.TrimSpace(tool.Output) != "" {
		sum := reaSummarizeOutput(tool.Output)
		if sum.counted {
			meta = append(meta, fmt.Sprintf("%d evidence", sum.evidence), fmt.Sprintf("%d limitations", sum.limitations))
		}
		if sum.partialCount > 0 {
			badges = append(badges, map[string]any{"text": fmt.Sprintf("%d partial", sum.partialCount), "tone": "warning"})
		}
		if sum.hasMore {
			moreLabel := "more"
			if sum.pageCount > 0 {
				moreLabel = fmt.Sprintf("%d pages", sum.pageCount)
			}
			badges = append(badges, map[string]any{"text": moreLabel, "tone": "info"})
		}
		if tool.Status == fe.ToolError && sum.errText != "" {
			body = append(body, tern.WireNode{
				ID: id + ".err",
				K:  tern.KindText,
				P: map[string]any{
					"role":  "rea.tool.error",
					"tone":  "error",
					"spans": []any{map[string]any{"t": sum.errText}},
				},
			})
		}
		if sum.evidenceID != "" {
			body = append(body, tern.WireNode{
				ID: id + ".evid",
				K:  tern.KindText,
				P: map[string]any{
					"role": "rea.tool.evidence_id",
					"spans": []any{
						map[string]any{"t": "evidence_id: ", "s": "dim"},
						map[string]any{"t": sum.evidenceID, "s": "mono"},
					},
				},
			})
		}
		if len(body) == 0 {
			body = append(body, tern.WireNode{
				ID: id + ".out",
				K:  tern.KindCode,
				P: map[string]any{
					"lang": "text",
					"text": strings.TrimSpace(tool.Output),
				},
			})
		}
	}

	tone := ""
	if tool.Status == fe.ToolError {
		tone = "error"
	}

	return ternfe.ToolPresentation{
		Kind:       tern.KindTool,
		Role:       "rea.tool",
		Title:      "REA " + label,
		Target:     target,
		TargetKind: targetKind,
		Badges:     badges,
		Meta:       meta,
		Tone:       tone,
		Body:       body,
	}, true
}

func reaToolLabel(tool string) string {
	fam, _, ok := strings.Cut(tool, "_")
	if ok && fam != "" && fam != tool {
		return fam + "/" + tool
	}
	return tool
}

func reaExtractTarget(args map[string]any) string {
	for _, k := range reaTargetKeys {
		if v, ok := args[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if v, ok := args[k].(string); ok {
			v = strings.TrimSpace(v)
			if v != "" && !strings.ContainsAny(v, "\n\r") && (strings.HasPrefix(v, "/") || strings.HasPrefix(v, "~/") || strings.Contains(v, "://")) {
				return v
			}
		}
	}
	return ""
}

type reaResultSummary struct {
	counted      bool
	evidence     int
	limitations  int
	evidenceID   string
	hasMore      bool
	pageCount    int
	partialCount int
	errText      string
}

func reaSummarizeOutput(output string) reaResultSummary {
	var sum reaResultSummary
	trimmed := strings.TrimSpace(output)
	if trimmed == "" {
		return sum
	}
	if nl := strings.IndexByte(trimmed, '\n'); nl >= 0 {
		sum.errText = strings.TrimSpace(trimmed[:nl])
	} else {
		sum.errText = trimmed
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(trimmed), &doc); err != nil || doc == nil {
		return sum
	}
	if inner, ok := doc["result"].(map[string]any); ok {
		doc = inner
	}
	if errObj, ok := doc["error"].(map[string]any); ok {
		if msg, ok := errObj["message"].(string); ok && strings.TrimSpace(msg) != "" {
			sum.errText = strings.TrimSpace(msg)
		}
	}
	if ev, ok := doc["evidence"].([]any); ok {
		sum.counted = true
		sum.evidence = len(ev)
	}
	if lim, ok := doc["limitations"].([]any); ok {
		sum.counted = true
		sum.limitations = len(lim)
	}
	if id, ok := doc["evidence_id"].(string); ok {
		sum.evidenceID = strings.TrimSpace(id)
	} else if id, ok := doc["evidenceId"].(string); ok {
		sum.evidenceID = strings.TrimSpace(id)
	}
	if hm, ok := doc["has_more"].(bool); ok && hm {
		sum.hasMore = true
	} else if hm, ok := doc["hasMore"].(bool); ok && hm {
		sum.hasMore = true
	}
	if pc, ok := doc["page_count"].(float64); ok && pc > 0 {
		sum.pageCount = int(pc)
	}
	if po, ok := doc["partial_observations"].([]any); ok {
		sum.partialCount = len(po)
	}
	return sum
}

// reaDockLinesMapper renders rea-dashboard's live investigation calls widget
// (components/rea/extensions/rea-dashboard/widget.go:97-129, key "rea-calls")
// as structured native Tern rows instead of raw ANSI lines.
func reaDockLinesMapper(ctx ternfe.DockLinesContext) ([]tern.Element, bool) {
	if ctx.ID != "rea-calls" && !isREACallsWidget(ctx.Lines.Lines) {
		return nil, false
	}
	var rows []tern.Element
	for i, raw := range ctx.Lines.Lines {
		plain := strings.TrimSpace(tui.StripTerminalSequences(raw))
		if plain == "" {
			continue
		}
		tone := ui.Tone("")
		switch {
		case strings.Contains(plain, "✓"):
			tone = ui.ToneSuccess
		case strings.Contains(plain, "✗"):
			tone = ui.ToneError
		case strings.ContainsAny(plain, "◐◓◑◒"):
			tone = ui.ToneAccent
		}
		rows = append(rows, ui.Text{
			Common: ui.Common{
				Key:  fmt.Sprintf("call.%d", i),
				Role: "rea.widget.call",
				Tone: tone,
			},
			Spans: []ui.Span{{T: plain, S: "mono"}},
		})
	}
	if len(rows) == 0 {
		return nil, true
	}
	return []tern.Element{
		ui.Col{
			Common:   ui.Common{Key: "rea.calls", Role: "rea.widget"},
			Children: rows,
		},
	}, true
}

func isREACallsWidget(lines []string) bool {
	for _, raw := range lines {
		plain := strings.TrimSpace(tui.StripTerminalSequences(raw))
		if strings.HasPrefix(plain, "↳✓ ") || strings.HasPrefix(plain, "↳✗ ") ||
			strings.HasPrefix(plain, "↳◐ ") || strings.HasPrefix(plain, "↳◓ ") ||
			strings.HasPrefix(plain, "↳◑ ") || strings.HasPrefix(plain, "↳◒ ") ||
			strings.Contains(plain, "earlier REA calls · /rea or alt+r") {
			return true
		}
	}
	return false
}

// reaOverlayMapper renders capturing overlays (including the /rea 4-tab
// dashboard overlay from components/rea/extensions/rea-dashboard/overlay.go:128-181)
// as a native Tern overlay sheet built from the overlay's parsed content (title,
// tab bar, body rows, key hints) rather than wrapping the 160-column ASCII box
// in a code block.
func reaOverlayMapper(ctx ternfe.OverlayContext) (tern.Element, bool) {
	if ctx.Overlay.NonCapturing {
		return nil, false
	}
	parsed := parseREAOverlay(ctx.Overlay.Lines)
	head := parsed.title
	if head == "" {
		head = "REA"
	}

	var children []tern.Element
	if len(parsed.tabs) > 0 {
		tabs := make([]ui.Tab, 0, len(parsed.tabs))
		for _, tb := range parsed.tabs {
			tabs = append(tabs, ui.Tab{ID: tb.id, Label: ui.T(tb.label)})
		}
		children = append(children, ui.Tabs{
			Common: ui.Common{
				Key:  "tabs",
				Role: "rea.overlay.tabs",
				OnSelect: func(ev *tern.Select) {
					if ctx.Click == nil {
						return
					}
					for _, tb := range parsed.tabs {
						if tb.id == ev.Item {
							ctx.Click(tb.row, tb.col)
							return
						}
					}
				},
			},
			Items:   tabs,
			Active:  parsed.activeTab,
			Variant: ui.TabsUnderline,
		})
	}

	if len(parsed.rows) > 0 {
		hasSelectable := false
		for _, r := range parsed.rows {
			if r.selectable {
				hasSelectable = true
				break
			}
		}
		if hasSelectable {
			var items []tern.Element
			selectedID := ""
			rowByKey := make(map[string]reaOverlayRow, len(parsed.rows))
			for i, r := range parsed.rows {
				if !r.selectable {
					children = append(children, ui.Text{
						Common: ui.Common{Key: fmt.Sprintf("hdr.%d", i), Role: "rea.overlay.note"},
						Spans:  []ui.Span{{T: r.text, S: "muted"}},
					})
					continue
				}
				key := fmt.Sprintf("r%d", i)
				rowByKey[key] = r
				if r.selected {
					selectedID = fmt.Sprintf("layer.%s.list.%s", ctx.ID, key)
				}
				items = append(items, ui.Item{
					Common: ui.Common{Key: key, Role: "rea.overlay.row"},
					Label:  ui.T(r.text),
				})
			}
			if len(items) > 0 {
				children = append(children, ui.List{
					CommonWithoutMax: ui.CommonWithoutMax{
						Key:  "list",
						Role: "rea.overlay.list",
						OnSelect: func(ev *tern.Select) {
							if ctx.Click == nil {
								return
							}
							key := ev.Item
							if idx := strings.LastIndexByte(key, '.'); idx >= 0 {
								key = key[idx+1:]
							}
							if r, ok := rowByKey[key]; ok {
								ctx.Click(r.lineIdx, r.col)
							}
						},
						OnActivate: func(ev *tern.Activate) {
							if ctx.Confirm != nil {
								ctx.Confirm()
							}
						},
					},
					Selected: selectedID,
					Max:      ui.MaxLines(14),
					Children: items,
				})
			}
		} else {
			bodyRows := make([]tern.Element, 0, len(parsed.rows))
			for i, r := range parsed.rows {
				style := ""
				if r.dim {
					style = "muted"
				}
				bodyRows = append(bodyRows, ui.Text{
					Common: ui.Common{Key: fmt.Sprintf("line.%d", i), Role: "rea.overlay.line"},
					Spans:  []ui.Span{{T: r.text, S: style}},
				})
			}
			children = append(children, ui.Col{
				Common:   ui.Common{Key: "body", Role: "rea.overlay.body"},
				Gap:      ui.GapXS,
				Children: bodyRows,
			})
		}
	}

	if parsed.hint != "" {
		children = append(children, ui.Text{
			Common: ui.Common{Key: "hint", Role: "rea.overlay.hint"},
			Spans:  []ui.Span{{T: parsed.hint, S: "dim"}},
		})
	}

	var buttons []tern.Element
	if ctx.Confirm != nil {
		confirm := ctx.Confirm
		buttons = append(buttons, ui.Button{
			Common: ui.Common{
				Key:     "confirm",
				Role:    "rea.overlay.confirm",
				Tone:    ui.ToneAccent,
				OnClick: func(*tern.Action) { confirm() },
			},
			Text: "Confirm",
		})
	}
	if ctx.Dismiss != nil {
		dismiss := ctx.Dismiss
		buttons = append(buttons, ui.Button{
			Common: ui.Common{
				Key:     "close",
				Role:    "rea.overlay.close",
				OnClick: func(*tern.Action) { dismiss() },
			},
			Text:    "Close",
			Variant: ui.ButtonQuiet,
		})
	}
	var foot tern.Element
	if len(buttons) > 0 {
		foot = ui.Row{
			Common:   ui.Common{Key: "actions", Role: "rea.overlay.actions"},
			Gap:      ui.GapSM,
			Justify:  ui.JustifyEnd,
			Children: buttons,
		}
	}

	return ui.Overlay{
		Common:   ui.Common{Key: ctx.ID, Role: "rea.overlay"},
		Anchor:   ui.AnchorCenter,
		Size:     ui.SizeLG,
		Modal:    true,
		Head:     ui.T(head),
		Foot:     foot,
		Children: children,
	}, true
}

type reaOverlayTab struct {
	id    string
	label string
	row   int
	col   int
}

type reaOverlayRow struct {
	text       string
	lineIdx    int
	col        int
	selected   bool
	selectable bool
	dim        bool
}

type reaOverlayParsed struct {
	title     string
	tabs      []reaOverlayTab
	activeTab string
	rows      []reaOverlayRow
	hint      string
}

// parseREAOverlay extracts structured title, tabs, rows, and key hints from
// PiG's framed ASCII overlay lines (stripping outer box-drawing borders and
// trailing blank padding lines).
func parseREAOverlay(rawLines []string) reaOverlayParsed {
	var out reaOverlayParsed
	type innerLine struct {
		raw     string
		plain   string
		trimmed string
		lineIdx int
		colBase int
	}
	inner := make([]innerLine, 0, len(rawLines))
	for i, raw := range rawLines {
		plain := tui.StripTerminalSequences(raw)
		t := strings.TrimSpace(plain)
		if t == "" {
			continue
		}
		// Top box border: "┌ REA ───────┐"
		if strings.HasPrefix(t, "┌") && strings.HasSuffix(t, "┐") {
			title := strings.TrimSpace(strings.Trim(strings.TrimSuffix(strings.TrimPrefix(t, "┌"), "┐"), "─ "))
			if title != "" && out.title == "" {
				out.title = title
			}
			continue
		}
		// Bottom box border: "└────────────┘"
		if strings.HasPrefix(t, "└") && strings.HasSuffix(t, "┘") {
			continue
		}
		// Strip side box borders "│...│".
		colBase := 0
		content := plain
		if strings.HasPrefix(t, "│") && strings.HasSuffix(t, "│") {
			left := strings.Index(plain, "│")
			right := strings.LastIndex(plain, "│")
			if right > left {
				content = plain[left+len("│") : right]
				colBase = left + 1
			}
		}
		trimmed := strings.TrimSpace(content)
		// Skip pure horizontal rule lines ("───────").
		if trimmed == "" || strings.Trim(trimmed, "─━═-") == "" {
			continue
		}
		inner = append(inner, innerLine{
			raw:     raw,
			plain:   content,
			trimmed: trimmed,
			lineIdx: i,
			colBase: colBase,
		})
	}
	if len(inner) == 0 {
		return out
	}

	start := 0
	// Detect the /rea 4-tab bar ("Investigation  Targets  Providers  About").
	if tabs, active, ok := parseREATabBar(inner[0].raw, inner[0].plain, inner[0].lineIdx, inner[0].colBase); ok {
		out.tabs = tabs
		out.activeTab = active
		start = 1
	}

	end := len(inner)
	if end > start && isREAHintLine(inner[end-1].trimmed) {
		out.hint = inner[end-1].trimmed
		end--
	}

	for _, ln := range inner[start:end] {
		selected := strings.Contains(ln.raw, "\x1b[7m") || strings.Contains(ln.raw, "\x1b[7;") || strings.Contains(ln.raw, ";7m")
		selectable := selected || isREASelectableRow(ln.trimmed)
		dim := strings.Contains(ln.raw, "\x1b[2m") || strings.Contains(ln.raw, "\x1b[90m")
		out.rows = append(out.rows, reaOverlayRow{
			text:       ln.trimmed,
			lineIdx:    ln.lineIdx,
			col:        ln.colBase + 1,
			selected:   selected,
			selectable: selectable,
			dim:        dim,
		})
	}
	return out
}

func parseREATabBar(raw, plain string, lineIdx, colBase int) ([]reaOverlayTab, string, bool) {
	candidates := [][]string{
		{"Investigation", "Targets", "Providers", "About"},
		{"Inv", "Tgt", "Prov", "About"},
	}
	for _, names := range candidates {
		tabs := make([]reaOverlayTab, 0, len(names))
		searchFrom := 0
		allFound := true
		for _, name := range names {
			idx := strings.Index(plain[searchFrom:], name)
			if idx < 0 {
				allFound = false
				break
			}
			pos := searchFrom + idx
			tabs = append(tabs, reaOverlayTab{
				id:    strings.ToLower(name),
				label: name,
				row:   lineIdx,
				col:   colBase + pos,
			})
			searchFrom = pos + len(name)
		}
		if !allFound {
			continue
		}
		active := tabs[0].id
		// Active tab is rendered with reverse video (\x1b[7;1m or \x1b[7m).
		for _, tb := range tabs {
			if idx := strings.Index(raw, tb.label); idx > 0 {
				prefix := raw[max(0, idx-16):idx]
				if strings.Contains(prefix, "\x1b[7") || strings.Contains(prefix, ";7m") {
					active = tb.id
					break
				}
			}
		}
		return tabs, active, true
	}
	return nil, "", false
}

func isREAHintLine(line string) bool {
	return strings.Contains(line, "Esc/q close") ||
		strings.Contains(line, "q close") ||
		(strings.Contains(line, "Tab/") && strings.Contains(line, "·"))
}

func isREASelectableRow(trimmed string) bool {
	if strings.HasPrefix(trimmed, "▸ ") || strings.HasPrefix(trimmed, "✓ ") ||
		strings.HasPrefix(trimmed, "✗ ") || strings.HasPrefix(trimmed, "○ ") ||
		strings.HasPrefix(trimmed, "? ") {
		return true
	}
	// Targets list rows look like "3× /path/to/bin".
	if idx := strings.Index(trimmed, "× "); idx > 0 && idx <= 5 {
		allDigits := true
		for _, r := range trimmed[:idx] {
			if r < '0' || r > '9' {
				allDigits = false
				break
			}
		}
		if allDigits {
			return true
		}
	}
	return false
}

// reaFooterFilter keeps human-readable extension statuses (such as "REA 7.0.0"
// from components/rea/extensions/rea/extension.go:132) and strips any blank
// entries from the status strip.
func reaFooterFilter(f fe.Footer) fe.Footer {
	if len(f.ExtensionStatuses) == 0 {
		return f
	}
	filtered := make([]string, 0, len(f.ExtensionStatuses))
	for _, s := range f.ExtensionStatuses {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			filtered = append(filtered, trimmed)
		}
	}
	f.ExtensionStatuses = filtered
	return f
}
