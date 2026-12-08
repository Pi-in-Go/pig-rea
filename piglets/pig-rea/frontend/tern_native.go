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
	return f.inner.Open(env)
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
// as a native Tern card with Confirm and Close buttons wired to PiG's overlay actions.
func reaOverlayMapper(ctx ternfe.OverlayContext) (tern.Element, bool) {
	if ctx.Overlay.NonCapturing {
		return nil, false
	}
	bodyLines := make([]string, 0, len(ctx.Overlay.Lines))
	for _, raw := range ctx.Overlay.Lines {
		bodyLines = append(bodyLines, tui.StripTerminalSequences(raw))
	}
	bodyText := strings.TrimSpace(strings.Join(bodyLines, "\n"))
	var children []tern.Element
	if bodyText != "" {
		children = append(children, ui.Code{
			Common: ui.Common{Key: "body", Role: "rea.overlay.body"},
			Lang:   "text",
			Text:   bodyText,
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
	if len(buttons) > 0 {
		children = append(children, ui.Row{
			Common:   ui.Common{Key: "actions", Role: "rea.overlay.actions"},
			Children: buttons,
		})
	}
	return ui.Card{
		Common:   ui.Common{Key: ctx.ID, Role: "rea.overlay"},
		Children: children,
	}, true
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
