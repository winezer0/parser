package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoObservability_LogInfoEvent(t *testing.T) {
	src := []byte(`package foo

import "log/slog"

func Handler() {
	slog.Info("user.signup")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) == 0 {
		t.Fatal("expected KindEvent node")
	}

	found := false
	for _, n := range events {
		if n.Name == "user.signup" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected event name 'user.signup'")
	}

	emits := edgesOfKind(result.Edges, basetypes.EdgeEmits)
	if len(emits) == 0 {
		t.Fatal("expected EdgeEmits edge")
	}
}

func TestGoObservability_LogErrorEvent(t *testing.T) {
	src := []byte(`package foo

import "log/slog"

func Handler() {
	slog.Error("connection.failed")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) == 0 {
		t.Fatal("expected KindEvent node")
	}

	found := false
	for _, n := range events {
		if n.Name == "connection.failed" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected event name 'connection.failed'")
	}
}

func TestGoObservability_DynamicLogSkipped(t *testing.T) {
	src := []byte(`package foo

import "log/slog"

func Handler(msg string) {
	slog.Info(msg)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) > 0 {
		t.Errorf("expected no KindEvent nodes for dynamic log message, got %d", len(events))
	}
}

func TestGoObservability_NonLogMethodIgnored(t *testing.T) {
	src := []byte(`package foo

type Service struct{}

func (s *Service) Process() {}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) > 0 {
		t.Errorf("expected no KindEvent nodes for non-log method, got %d", len(events))
	}
}

func TestGoObservability_EventMeta(t *testing.T) {
	src := []byte(`package foo

import "log/slog"

func Handler() {
	slog.Info("user.login")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) == 0 {
		t.Fatal("expected KindEvent node")
	}

	if events[0].Meta == nil {
		t.Fatal("expected Meta on KindEvent node")
	}
	if kind, ok := events[0].Meta[basetypes.MetaEventKind].(string); !ok || kind != "log" {
		t.Errorf("expected event_kind 'log', got %v", events[0].Meta[basetypes.MetaEventKind])
	}
}

func TestGoObservability_EmitsEdgeMeta(t *testing.T) {
	src := []byte(`package foo

import "log/slog"

func Handler() {
	slog.Info("user.login")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	emits := edgesOfKind(result.Edges, basetypes.EdgeEmits)
	if len(emits) == 0 {
		t.Fatal("expected EdgeEmits edge")
	}

	if emits[0].Meta == nil {
		t.Fatal("expected Meta on EdgeEmits edge")
	}
	if method, ok := emits[0].Meta[basetypes.MetaMethod].(string); !ok || method != "Info" {
		t.Errorf("expected method 'Info', got %v", emits[0].Meta[basetypes.MetaMethod])
	}
}

func TestGoObservability_EventNodeID(t *testing.T) {
	result := goEventNodeID("user.signup", nil)
	expected := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: "user.signup", Language: "log", IsResolved: false}.ToNodeID()
	if result != expected {
		t.Errorf("goEventNodeID('user.signup') = %q, want %q", result, expected)
	}
}
