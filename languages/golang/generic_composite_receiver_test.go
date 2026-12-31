package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoGenericCompositeLiteralKeepsMethodReceiver verifies generic composite literals retain their declared receiver type.
func TestGoGenericCompositeLiteralKeepsMethodReceiver(t *testing.T) {
	const source = `package sample
type Box[T any] struct{}
func (Box[T]) Run() {}
func run() {
	box := Box[string]{}
	box.Run()
}`
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "default"},
		{name: "full_only", options: pipeline.ExtractOptions{EnabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("generic-composite.go", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || result.EdgeTargetIdentity(edge).Name != "Run" {
					continue
				}
				if receiver, ok := edge.Meta[basetypes.MetaReceiverType].(string); !ok || receiver != "Box" {
					t.Fatalf("Run receiver = %v, want Box; metadata=%#v", edge.Meta[basetypes.MetaReceiverType], edge.Meta)
				}
				return
			}
			t.Fatal("missing Box.Run call")
		})
	}
}
