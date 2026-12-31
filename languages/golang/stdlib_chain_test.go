package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestStdlibFactoryChainAddsReceiverMetadataWithoutSemanticAnalysis(t *testing.T) {
	src := []byte(`package main

import "html/template"

func render(value string) string {
	tpl, _ := template.New("page").Parse(value)
	return tpl.Name()
}
`)
	result, err := NewGoExtractor().Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var parseCall *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && result.EdgeTargetIdentity(edge).SymbolName() == "Parse" {
			parseCall = edge
			break
		}
	}
	if parseCall == nil {
		t.Fatal("expected template.Parse call edge")
	}
	if got := parseCall.Meta[basetypes.MetaReceiverType]; got != "Template" {
		t.Fatalf("receiver type = %v, want Template", got)
	}
	if got := parseCall.Meta[basetypes.MetaImportPath]; got != "html/template" {
		t.Fatalf("import path = %v, want html/template", got)
	}
	if got := parseCall.Meta[basetypes.MetaReceiverEvidence]; got != basetypes.ReceiverEvidenceTyped {
		t.Fatalf("receiver evidence = %v, want typed", got)
	}
}
