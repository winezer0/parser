package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgName_JavaMethod(t *testing.T) {
	src := []byte(`package com.example;
class User { String getName() { return "x"; } }
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "getName" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'getName' not found")
	}
	if methodNode.PkgName != "com.example" {
		t.Errorf("PkgName = %q, want %q", methodNode.PkgName, "com.example")
	}
	if methodNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", methodNode.TypeName, "User")
	}
	wantQual := "com.example.User.getName"
	if methodNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", methodNode.QualName, wantQual)
	}
}
