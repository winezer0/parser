package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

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
