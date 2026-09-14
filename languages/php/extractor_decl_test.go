package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractInterface(t *testing.T) {
	src := []byte(`<?php
interface Reader {
    public function read(): string;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var ifaceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Reader" {
			ifaceNode = n
			break
		}
	}
	if ifaceNode == nil {
		t.Fatal("expected interface node 'Reader' not found")
	}
	var methodNode *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "read" && node.TypeName == "Reader" {
			methodNode = node
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected interface method 'Reader.read' not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == methodNode.ID && edge.To == ifaceNode.ID {
			return
		}
	}
	t.Fatal("expected interface method member_of edge not found")
}

func TestExtractTrait(t *testing.T) {
	src := []byte(`<?php
trait Loggable {
    public function log($msg) {
        echo $msg;
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var traitNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Loggable" {
			traitNode = n
			break
		}
	}
	if traitNode == nil {
		t.Fatal("expected trait node 'Loggable' not found")
	}
}

func TestExtractNamespace(t *testing.T) {
	src := []byte(`<?php
namespace App\Services;

class UserService {
    public function find() {}
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var classNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "UserService" {
			classNode = n
			break
		}
	}
	if classNode == nil {
		t.Fatal("expected class node 'UserService' under namespace not found")
	}
}

func TestExtractRequireInclude(t *testing.T) {
	src := []byte(`<?php
require_once 'config.php';
include 'helpers.php';
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 2 || result.ImportBindingFacts[0].BindingKind != basetypes.ImportBindingKindInclude || result.ImportBindingFacts[1].BindingKind != basetypes.ImportBindingKindInclude {
		t.Fatalf("include bindings = %#v", result.ImportBindingFacts)
	}
}

func TestExtractRequireIncludeEvaluatesStaticPathExpressions(t *testing.T) {
	src := []byte(`<?php
require_once __DIR__ . '/cmd_exec/InterfaceImpl.php';
require_once __DIR__ . '/common/VulnChild.php';
require dirname(__FILE__) . '/config.php';
require(__DIR__ . '/parenthesized.php');
include $dynamicPath;
`)
	result, err := NewPHPExtractor().Extract("FuncCall.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cmd_exec/InterfaceImpl.php", "common/VulnChild.php", "config.php", "parenthesized.php"}
	if len(result.ImportBindingFacts) != len(want) {
		t.Fatalf("include bindings = %#v", result.ImportBindingFacts)
	}
	for index, importPath := range want {
		fact := result.ImportBindingFacts[index]
		if fact.ImportPath != importPath || fact.UnitHint.LogicalPath != importPath || fact.ModuleClass != basetypes.ModuleLocalProject {
			t.Fatalf("binding[%d] = %#v, want local path %q", index, fact, importPath)
		}
	}
}

func TestExtractPhpEnum(t *testing.T) {
	src := []byte(`<?php
enum Status {
    case Active;
    case Inactive;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Status" {
			enumNode = n
			break
		}
	}
	if enumNode == nil {
		t.Fatal("expected enum type node 'Status' not found")
	}
}
