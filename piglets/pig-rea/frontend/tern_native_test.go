package frontend

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	fe "github.com/MichaelKinsy/PiG/extensions/sdk/frontend"
	"github.com/MichaelKinsy/pigpen/piglets/pig-tern/frontend/terntest"
	"github.com/stencil-hq/tern-sdk/go/tern"
)

func mustMarshalREA(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

func TestOpenDeclinesOutsideTern(t *testing.T) {
	sess, err := Frontend().Open(fe.Env{
		Getenv: func(k string) string {
			if k == "TERM_PROGRAM" {
				return "xterm-256color"
			}
			return ""
		},
	})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	if sess != nil {
		t.Fatalf("expected nil session outside Tern, got %T", sess)
	}
}

func TestTernNativeBrandWelcomeAndStatus(t *testing.T) {
	host := terntest.NewHost(t)
	sess := host.OpenReady(Frontend(), nil)

	st, ok := sess.(fe.StructuredTranscriptSession)
	if !ok {
		t.Fatalf("native session does not implement fe.StructuredTranscriptSession")
	}
	opts := st.StructuredTranscript()
	if !opts.Toasts || !opts.AssistantTurns || !opts.FormCards {
		t.Fatalf("StructuredTranscript = %+v, want all true", opts)
	}

	ops := host.ApplyOps(
		fe.Op{
			Kind:   fe.Insert,
			Region: fe.RegionDock,
			ID:     "footer",
			Index:  0,
			Node: fe.Footer{
				Model:             "gpt-6.1-sol",
				Cwd:               "/tmp/work",
				ExtensionStatuses: []string{"REA 7.0.0", "   "},
			},
		},
		fe.Op{
			Kind:   fe.Insert,
			Region: fe.RegionMain,
			ID:     "header",
			Index:  0,
			Node: fe.Lines{
				Lines: []string{"  pig v0.9.0", "  ctrl+o expand · esc interrupt"},
				Click: &fe.Area{Row: 0, Column: 0, Rows: 2, Columns: 6},
			},
		},
	)

	welcomes := terntest.NodesByRole(ops, "rea.welcome")
	if len(welcomes) != 1 {
		t.Fatalf("expected 1 rea.welcome card, got %d in %s", len(welcomes), mustMarshalREA(t, ops))
	}
	if head := terntest.StringProp(welcomes[0], "head"); !strings.Contains(head, reaBrandName) {
		t.Fatalf("welcome head = %q, want %q", head, reaBrandName)
	}

	wire := mustMarshalREA(t, ops)
	if !strings.Contains(wire, "REA 7.0.0") {
		t.Fatalf("expected REA status in wire ops, got: %s", wire)
	}
	if ignored := host.IgnoredActions(); len(ignored) != 0 {
		t.Fatalf("IgnoredActions = %+v, want empty", ignored)
	}
}

func TestTernNativeREAToolCardWidgetAndOverlay(t *testing.T) {
	host := terntest.NewHost(t)
	_ = host.OpenReady(Frontend(), nil)

	ops := host.ApplyOps(
		fe.Op{
			Kind:   fe.Insert,
			Region: fe.RegionMain,
			ID:     "tool.rea.1",
			Index:  0,
			Node: fe.ToolCard{
				Name:      "mcp__rea__inspect_artifact",
				Status:    fe.ToolDone,
				Arguments: map[string]any{"path": "/tmp/work/sample.bin"},
				Output:    `{"evidence":[{"id":"e1"}],"limitations":[],"evidence_id":"ev_123"}`,
				Elapsed:   420 * time.Millisecond,
			},
		},
		fe.Op{
			Kind:   fe.Insert,
			Region: fe.RegionDock,
			ID:     "rea-calls",
			Index:  0,
			Node: fe.Lines{
				Lines: []string{" ↳✓ inspect_artifact  /tmp/work/sample.bin  420ms · ev 1 · lim 0"},
			},
		},
		fe.Op{
			Kind:   fe.Insert,
			Region: fe.RegionOverlay,
			ID:     "overlay.rea",
			Index:  0,
			Node: fe.Overlay{
				Lines: []string{" Investigation  Targets  Providers  About ", "───", "No REA calls yet."},
			},
		},
	)

	tools := terntest.NodesByRole(ops, "rea.tool")
	if len(tools) != 1 {
		t.Fatalf("expected 1 rea.tool node, got %d in %s", len(tools), mustMarshalREA(t, ops))
	}
	if title := terntest.StringProp(tools[0], "title"); title != "REA inspect/inspect_artifact" {
		t.Fatalf("tool title = %q, want %q", title, "REA inspect/inspect_artifact")
	}
	if target := terntest.StringProp(tools[0], "target"); target != "/tmp/work/sample.bin" {
		t.Fatalf("tool target = %q, want %q", target, "/tmp/work/sample.bin")
	}

	widgets := terntest.NodesByRole(ops, "rea.widget")
	if len(widgets) != 1 {
		t.Fatalf("expected 1 rea.widget node, got %d in %s", len(widgets), mustMarshalREA(t, ops))
	}

	overlays := terntest.NodesByRole(ops, "rea.overlay")
	if len(overlays) != 1 {
		t.Fatalf("expected 1 rea.overlay node, got %d in %s", len(overlays), mustMarshalREA(t, ops))
	}

	closeButtons := terntest.NodesByRole(ops, "rea.overlay.close")
	if len(closeButtons) != 1 {
		t.Fatalf("expected 1 rea.overlay.close button, got %d", len(closeButtons))
	}
	closeID, _ := closeButtons[0]["id"].(string)
	if closeID == "" {
		t.Fatalf("close button missing id: %+v", closeButtons[0])
	}
	if !host.Event(`{"ev":"action","sf":"pig","id":` + mustMarshalREA(t, closeID) + `,"act":"click"}`) {
		t.Fatalf("action event not consumed")
	}
	host.Sync()

	actions := host.Actions()
	if len(actions) != 1 || actions[0].Kind != fe.Dismiss || actions[0].Node != "overlay.rea" {
		t.Fatalf("Actions = %+v, want single Dismiss on overlay.rea", actions)
	}
	if ignored := host.IgnoredActions(); len(ignored) != 0 {
		t.Fatalf("IgnoredActions = %+v, want empty", ignored)
	}
	_ = tern.KindTool
}
