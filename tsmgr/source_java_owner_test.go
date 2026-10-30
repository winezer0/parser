package tsmgr

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaReceiverTypedParameterOwner preserves the callable containing an assignment of its own class type.
func TestJavaReceiverTypedParameterOwner(t *testing.T) {
	registry := NewRegistry()
	if err := registry.RegisterAll(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := registry.Close(); err != nil {
			t.Error(err)
		}
	})
	extractor, _ := registry.GetByExtension(".java")
	source := "class BindingJava {\n static void javaReceiverCaller(BindingJava input) {\n BindingJava value = input;\n value.consume();\n }\n void consume() {}\n}"
	result, err := extractor.Extract("BindingJava.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindMethod {
			continue
		}
		if node.Name == "javaReceiverCaller" && node.StartLine == 2 && node.EndLine == 5 {
			found = true
		}
	}
	if !found {
		t.Fatal("callable source anchor missing")
	}
}
