package golang

import (
	"strconv"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoConstAliasDoesNotBorrowOtherFunctionShadow checks alias scope.
func TestGoConstAliasDoesNotBorrowOtherFunctionShadow(t *testing.T) {
	src := []byte(`package sample
const Base = "GLOBAL"
func first() { const Alias = Base; _ = Alias }
func second() { const Base = "LOCAL"; _ = Base }
`)
	result, err := NewGoExtractor().Extract("const_scope.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	aliases := map[string]string{}
	for _, cv := range result.ConstValues {
		for _, node := range result.Nodes {
			if node.ID == cv.NodeID && node.Kind == basetypes.KindConstant && node.Name == "Alias" {
				aliases[node.Name] = cv.Value
			}
		}
	}
	if aliases["Alias"] != "GLOBAL" {
		facts := []basetypes.ConstValue{}
		for _, value := range result.ConstValues {
			facts = append(facts, *value)
		}
		t.Fatalf("Alias value=%q, all=%+v", aliases["Alias"], facts)
	}
}

// TestGoConstAliasChainsResolveByLexicalScope checks forward and local aliases.
func TestGoConstAliasChainsResolveByLexicalScope(t *testing.T) {
	src := []byte(`package sample
const First = Second
const Second = "GLOBAL"
func one() { const Second = "LOCAL"; const Third = Second; _ = Third }
func two() { const Third = First; _ = Third }
`)
	result, err := NewGoExtractor().Extract("const_chain.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]string)
	for _, value := range result.ConstValues {
		byID[value.NodeID] = value.Value
	}
	got := make(map[string]string)
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindConstant {
			continue
		}
		got[node.Name+"@"+strconv.Itoa(node.StartLine)] = byID[node.ID]
	}
	for key, want := range map[string]string{
		"First@2": "GLOBAL", "Second@3": "GLOBAL", "Second@4": "LOCAL",
		"Third@4": "LOCAL", "Third@5": "GLOBAL",
	} {
		if got[key] != want {
			t.Fatalf("%s=%q, want %q; all=%v", key, got[key], want, got)
		}
	}
}
