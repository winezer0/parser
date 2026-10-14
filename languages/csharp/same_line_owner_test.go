package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpSameLineMethodsKeepFieldOwners checks AST callable ownership.
func TestCSharpSameLineMethodsKeepFieldOwners(t *testing.T) {
	const source = `class Alpha { public int value; }
class Beta { public int value; }
class Service {
    void First() { Alpha item = new Alpha(); item.value = 1; } void Second() { Beta item = new Beta(); int n = item.value; }
}`
	result, err := NewCSharpExtractor().Extract("same-line-owner.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "First" || node.Name == "Second") {
			owners[node.Name] = node.ID
		}
	}
	if owners["First"] == "" || owners["Second"] == "" {
		t.Fatalf("missing methods: %v", owners)
	}
	read, write := false, false
	for _, edge := range result.Edges {
		if edge.Line != 4 {
			continue
		}
		if edge.Kind == basetypes.EdgeWrites {
			if edge.From != owners["First"] || edge.Meta[basetypes.MetaReceiverType] != "Alpha" {
				t.Fatalf("field write owner/type=%q/%v, want First/Alpha", edge.From, edge.Meta)
			}
			write = true
		}
		if edge.Kind == basetypes.EdgeReads {
			if edge.From != owners["Second"] || edge.Meta[basetypes.MetaReceiverType] != "Beta" {
				t.Fatalf("field read owner/type=%q/%v, want Second/Beta", edge.From, edge.Meta)
			}
			read = true
		}
	}
	if !read || !write {
		t.Fatalf("same-line read=%t write=%t", read, write)
	}
}

// TestCSharpSameLineMethodsKeepCallOwners checks distinct method call sources.
func TestCSharpSameLineMethodsKeepCallOwners(t *testing.T) {
	const source = `class Alpha { public void Ping() {} }
class Beta { public void Pong() {} }
class Service {
    void First() { Alpha item = new Alpha(); item.Ping(); } void Second() { Beta item = new Beta(); item.Pong(); }
}`
	result, err := NewCSharpExtractor().Extract("same-line-calls.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "First" || node.Name == "Second") {
			owners[node.Name] = node.ID
		}
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 4 {
			continue
		}
		for _, node := range result.Nodes {
			if node.ID != edge.To || node.Kind != basetypes.KindMethod {
				continue
			}
			wantOwner, wantType := owners["First"], "Alpha"
			if node.Name == "Pong" {
				wantOwner, wantType = owners["Second"], "Beta"
			} else if node.Name != "Ping" {
				continue
			}
			seen[node.Name] = true
			if edge.From != wantOwner || edge.Meta[basetypes.MetaReceiverType] != wantType {
				t.Fatalf("%s call owner=%q receiver=%v, want %q/%s", node.Name, edge.From, edge.Meta, wantOwner, wantType)
			}
		}
	}
	if !seen["Ping"] || !seen["Pong"] {
		t.Fatalf("same-line resolved calls=%v, want Ping and Pong", seen)
	}
}
