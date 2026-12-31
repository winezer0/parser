package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoAssertionChainUsesFinalReceiver checks method calls after a type assertion.
func TestGoAssertionChainUsesFinalReceiver(t *testing.T) {
	src := []byte(`package main
type Parent struct{}
type Child struct{}
func (*Parent) Next() *Child { return &Child{} }
func (*Child) Run() {}
func work(value any) { value.(*Parent).Next().Run() }
`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(mode.opts).Extract("assertion.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Line != 6 || result.EdgeTargetIdentity(edge).SymbolName() != "Run" {
					continue
				}
				if got := edge.Meta[basetypes.MetaReceiverType]; got != "Child" {
					t.Fatalf("Run receiver_type=%v, want Child", got)
				}
				return
			}
			t.Fatal("missing Run call")
		})
	}
}
