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
				target := basetypes.ParseToNode(edge.To)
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
