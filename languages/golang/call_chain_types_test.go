package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoStdlibChainReceiverTypeTracksRequestURLQuery verifies position-sensitive receiver types.
func TestGoStdlibChainReceiverTypeTracksRequestURLQuery(t *testing.T) {
	source := []byte(`package demo
import "net/http"
func handler(r *http.Request) string {
	return r.URL.Query().Get("cmd")
}`)
	result, err := NewGoExtractor().Extract("handler.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	seenQuery, seenGet := false, false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		method := basetypes.ToNodeFromID(edge.To).Method
		switch method {
		case "Query":
			seenQuery = edge.Meta[basetypes.MetaReceiverType] == "URL" && edge.Meta[basetypes.MetaImportPath] == "net/url" &&
				edge.Meta[basetypes.MetaReceiverEvidence] == basetypes.ReceiverEvidenceTyped
		case "Get":
			seenGet = edge.Meta[basetypes.MetaReceiverType] == "Values" && edge.Meta[basetypes.MetaImportPath] == "net/url" &&
				edge.Meta[basetypes.MetaReceiverEvidence] == basetypes.ReceiverEvidenceTyped
		}
	}
	if !seenQuery || !seenGet {
		t.Fatalf("request chain receiver evidence missing: query=%t get=%t", seenQuery, seenGet)
	}
}

// TestGoStdlibChainReceiverTypeTracksExecCommand verifies factory-to-method type flow.
func TestGoStdlibChainReceiverTypeTracksExecCommand(t *testing.T) {
	source := []byte(`package demo
import "os/exec"
func run(command string) []byte {
	output, _ := exec.Command("sh", "-c", command).CombinedOutput()
	return output
}`)
	result, err := NewGoExtractor().Extract("run.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Method != "CombinedOutput" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] != "Cmd" || edge.Meta[basetypes.MetaImportPath] != "os/exec" {
			t.Fatalf("factory receiver evidence = %#v", edge.Meta)
		}
		return
	}
	t.Fatal("CombinedOutput call not found")
}
