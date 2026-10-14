package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPMemberCallReceiverSameLine verifies exact callable ownership and assignment order.
func TestPHPMemberCallReceiverSameLine(t *testing.T) {
	const source = "<?php\nclass A { function ping() {} }\nclass B { function ping() {} }\nfunction first() { $p = new A(); $p->ping(); } function second() { $p = new B(); $p->ping(); }\nfunction temporal() { $p->ping(); $p = new B(); $p->ping(); $p = 42; $p->ping(); }\n"
	type site struct{ line, col int }
	want := map[site]struct{ owner, receiver string }{
		{4, 34}: {"first", "A"}, {4, 82}: {"second", "B"},
		{5, 23}: {"temporal", ""}, {5, 49}: {"temporal", "B"}, {5, 70}: {"temporal", ""},
	}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("same_line_call.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owners := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction {
					owners[node.Name] = node.ID
				}
			}
			seen := map[site]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method != "ping" && target.Name != "ping" {
					continue
				}
				key := site{edge.Line, edge.SourceCol}
				expected, ok := want[key]
				if !ok {
					t.Errorf("unexpected ping call at %#v: %#v", key, edge)
					continue
				}
				seen[key]++
				wantType := expected.receiver
				if wantType == "" {
					wantType = "*"
				}
				if edge.From != owners[expected.owner] || edge.SourceFile != "same_line_call.php" || target.TypeName != wantType || target.NodeKind != basetypes.KindMethod {
					t.Errorf("site %#v fact = %#v, target = %#v, want %#v", key, edge, target, expected)
				}
				if expected.receiver == "" && edge.Meta[basetypes.MetaReceiverType] != nil || expected.receiver != "" && edge.Meta[basetypes.MetaReceiverType] != expected.receiver {
					t.Errorf("site %#v receiver evidence = %#v", key, edge.Meta)
				}
			}
			for key := range want {
				if seen[key] != 1 {
					t.Errorf("site %#v calls = %d, want one", key, seen[key])
				}
			}
		})
	}
}

func TestExtractMemberCallReceiverType(t *testing.T) {
	tests := []struct {
		name         string
		src          []byte
		receiverType string
		line         int
	}{
		{
			name: "new expression receiver",
			src: []byte(`<?php
class VulnChild {
    public function run($cmd) { return $cmd; }
}
function callChild($cmd) {
    return (new VulnChild())->run($cmd);
}
`),
			receiverType: "VulnChild",
			line:         6,
		},
		{
			name: "local new assignment receiver",
			src: []byte(`<?php
class InterfaceImpl {
    public function run($cmd) { return $cmd; }
}
function callImpl($cmd) {
    $runner = new InterfaceImpl();
    return $runner->run($cmd);
}
`),
			receiverType: "InterfaceImpl",
			line:         7,
		},
		{
			name: "typed parameter receiver",
			src: []byte(`<?php
class TypedRunner {
    public function run() {}
}
function callTyped(TypedRunner $runner) {
    $runner->run();
}
`),
			receiverType: "TypedRunner",
			line:         6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NewPHPExtractor().Extract("test.php", tt.src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Line != tt.line {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method != "run" && target.Name != "run" {
					continue
				}
				if target.TypeName != "" && target.TypeName != tt.receiverType {
					t.Fatalf("expected target type %s, got %s", tt.receiverType, target.TypeName)
				}
				if edge.Meta[basetypes.MetaReceiverType] != tt.receiverType {
					t.Fatalf("expected receiver_type %s, got %v", tt.receiverType, edge.Meta[basetypes.MetaReceiverType])
				}
				return
			}
			t.Fatalf("expected run call edge with receiver_type=%s not found", tt.receiverType)
		})
	}
}

func TestExtractMemberCallReceiverTypeIsScopedAndOrdered(t *testing.T) {
	src := []byte(`<?php
function first(Alpha $runner) {
    $runner->run();
}
function second(Beta $runner) {
    $runner->run();
}
function third() {
    $runner = new Gamma();
    $runner->run();
    $runner = new Delta();
    $runner->run();
}
`)
	result, err := NewPHPExtractor().Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{3: "Alpha", 6: "Beta", 10: "Gamma", 12: "Delta"}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta == nil {
			continue
		}
		wantType, ok := want[edge.Line]
		if !ok {
			continue
		}
		if got := edge.Meta[basetypes.MetaReceiverType]; got != wantType {
			t.Fatalf("line %d receiver type = %v, want %s", edge.Line, got, wantType)
		}
		delete(want, edge.Line)
	}
	if len(want) != 0 {
		t.Fatalf("missing receiver assertions: %#v", want)
	}
}
