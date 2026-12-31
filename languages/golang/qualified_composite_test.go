package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoTypeEnvQualifiedCompositeLiteralKeepsImportedReceiver verifies imported composite literals retain receiver evidence.
func TestGoTypeEnvQualifiedCompositeLiteralKeepsImportedReceiver(t *testing.T) {
	const source = `package sample
import "net/http"
func closeIdleConnections() {
	client := http.Client{}
	client.CloseIdleConnections()
}`
	result, err := NewGoExtractor().Extract("client.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || result.EdgeTargetIdentity(edge).Method != "CloseIdleConnections" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] != "Client" || edge.Meta[basetypes.MetaImportPath] != "net/http" {
			t.Fatalf("qualified composite receiver metadata = %#v", edge.Meta)
		}
		return
	}
	t.Fatalf("missing CloseIdleConnections call; edges=%#v", result.Edges)
}

// TestGoTypeEnvQualifiedGenericCompositeLiteralKeepsImportedReceiver verifies instantiated imported composites retain package evidence.
func TestGoTypeEnvQualifiedGenericCompositeLiteralKeepsImportedReceiver(t *testing.T) {
	const source = `package sample
import pkg "example.com/widgets"
func closeWorker() {
	worker := pkg.Worker[string]{}
	worker.Close()
}`
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "default"},
		{name: "full_only", options: pipeline.ExtractOptions{EnabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("generic-client.go", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || result.EdgeTargetIdentity(edge).Method != "Close" {
					continue
				}
				if edge.Meta[basetypes.MetaReceiverType] != "Worker" || edge.Meta[basetypes.MetaImportPath] != "example.com/widgets" {
					t.Fatalf("qualified generic receiver metadata = %#v", edge.Meta)
				}
				return
			}
			t.Fatal("missing Worker.Close call")
		})
	}
}
