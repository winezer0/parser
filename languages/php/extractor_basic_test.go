package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractUseImports(t *testing.T) {
	tests := []struct {
		name         string
		src          []byte
		path         string
		alias        string
		importType   string
		importedName string
	}{
		{name: "alias use", src: []byte("<?php\nuse App\\Services\\Mailer as MailAlias;"), path: "App\\Services\\Mailer", alias: "MailAlias", importType: basetypes.ImportTypeModule, importedName: "Mailer"},
		{name: "function use", src: []byte("<?php\nuse function App\\Helpers\\slugify;"), path: "App\\Helpers\\slugify", alias: "", importType: "function", importedName: "slugify"},
		{name: "const use", src: []byte("<?php\nuse const App\\Config\\APP_ENV;"), path: "App\\Config\\APP_ENV", alias: "", importType: "const", importedName: "APP_ENV"},
		{name: "group use first member", src: []byte("<?php\nuse App\\Http\\{Request, Response as Resp};"), path: "App\\Http\\Request", alias: "", importType: basetypes.ImportTypeModule, importedName: "Request"},
		{name: "group use aliased member", src: []byte("<?php\nuse App\\Http\\{Request, Response as Resp};"), path: "App\\Http\\Response", alias: "Resp", importType: basetypes.ImportTypeModule, importedName: "Response"},
		{name: "group function use", src: []byte("<?php\nuse function App\\Helpers\\{slugify, sanitize as clean};"), path: "App\\Helpers\\sanitize", alias: "clean", importType: "function", importedName: "sanitize"},
		{name: "group const use", src: []byte("<?php\nuse const App\\Config\\{APP_ENV, APP_DEBUG as DEBUG};"), path: "App\\Config\\APP_DEBUG", alias: "DEBUG", importType: "const", importedName: "APP_DEBUG"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewPHPExtractor()
			result, err := extractor.Extract("test.php", tt.src)
			if err != nil {
				t.Fatal(err)
			}
			var matchedNode *basetypes.Node
			for _, n := range result.Nodes {
				if n.Kind != basetypes.KindImport || n.Meta[basetypes.MetaPath] != tt.path {
					continue
				}
				matchedNode = n
				break
			}
			if matchedNode == nil {
				t.Fatalf("expected import node path=%s not found", tt.path)
			}
			if tt.alias != "" && matchedNode.Meta[basetypes.MetaAlias] != tt.alias {
				t.Fatalf("expected alias %s, got %v", tt.alias, matchedNode.Meta[basetypes.MetaAlias])
			}
			for _, e := range result.Edges {
				if e.Kind != basetypes.EdgeImports {
					continue
				}
				toNode := basetypes.ParseToNode(e.To)
				if toNode.Name != tt.importedName || toNode.ImportType != tt.importType {
					continue
				}
				return
			}
			t.Fatalf("expected import edge importedName=%s importType=%s not found", tt.importedName, tt.importType)
		})
	}
}

func TestExtractClass(t *testing.T) {
	src := []byte(`<?php
class User {
    private string $name;
    
    public function getName(): string {
        return $this->name;
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var classNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			classNode = n
			break
		}
	}
	if classNode == nil {
		t.Fatal("expected class node 'User' not found")
	}
}

func TestExtractMethod(t *testing.T) {
	src := []byte(`<?php
class User {
    public function getName(): string {
        return "user";
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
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
	if methodNode.ArgCount == nil || *methodNode.ArgCount != 0 {
		t.Fatalf("expected method arg count 0, got %#v", methodNode.ArgCount)
	}
}

func TestExtractFunctionArgCount(t *testing.T) {
	src := []byte(`<?php
function loadUser($id, $active) {
    return $id;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "loadUser" {
			if node.ArgCount == nil || *node.ArgCount != 2 {
				t.Fatalf("expected function arg count 2, got %#v", node.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected function node 'loadUser' not found")
}

func TestExtractTopLevelCall(t *testing.T) {
	src := []byte(`<?php
function greet($name) {
    return "Hello " . $name;
}

function run() {
    greet("World");
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundCall bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls {
			continue
		}
		if e.From != runFunc.ID {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		if toNode.Name != "greet" {
			continue
		}
		foundCall = true
		if e.ArgCount == nil || *e.ArgCount != 1 {
			t.Fatalf("expected call edge arg count 1, got %#v", e.ArgCount)
		}
	}
	if !foundCall {
		t.Fatal("expected call edge from 'run' to 'greet' not found")
	}
}

func TestExtractMethodCall(t *testing.T) {
	src := []byte(`<?php
class User {
    public function getName() {
        return "user";
    }

    public function greet($salute, $name) {
        return $salute . " " . $name;
    }
}

function run() {
    $u = new User();
    $u->getName();
    $u->greet("Hello", "World");
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundGetName, foundGreet bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls || e.From != runFunc.ID {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		// 成员方法调用的方法名在 Method 字段中
		methodName := toNode.Method
		if methodName == "" {
			methodName = toNode.Name
		}
		switch methodName {
		case "getName":
			foundGetName = true
			if e.ArgCount == nil || *e.ArgCount != 0 {
				t.Fatalf("expected getName call edge arg count 0, got %#v", e.ArgCount)
			}
		case "greet":
			foundGreet = true
			if e.ArgCount == nil || *e.ArgCount != 2 {
				t.Fatalf("expected greet call edge arg count 2, got %#v", e.ArgCount)
			}
		}
	}
	if !foundGetName {
		t.Fatal("expected call edge to 'getName' not found")
	}
	if !foundGreet {
		t.Fatal("expected call edge to 'greet' not found")
	}
}

func TestExtractStaticCall(t *testing.T) {
	src := []byte(`<?php
class MathHelper {
    public static function add($a, $b, $c) {
        return $a + $b + $c;
    }
}

function run() {
    MathHelper::add(1, 2, 3);
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundCall bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls || e.From != runFunc.ID {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		methodName := toNode.Method
		if methodName == "" {
			methodName = toNode.Name
		}
		if methodName == "add" && e.ArgCount != nil && *e.ArgCount == 3 {
			foundCall = true
		}
	}
	if !foundCall {
		t.Fatal("expected static call edge from 'run' to 'MathHelper::add' with arg count 3 not found")
	}
}

func TestExtractNewCall(t *testing.T) {
	src := []byte(`<?php
class User {
    public function __construct($name, $age) {
    }
}

function run() {
    $u = new User("Alice", 30);
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundCall bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls || e.From != runFunc.ID {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		if toNode.Name == "User" && e.ArgCount != nil && *e.ArgCount == 2 {
			foundCall = true
			break
		}
	}
	if !foundCall {
		t.Fatal("expected new call edge from 'run' to 'User' with arg count 2 not found")
	}
}

func TestExtractMethodBodyCalls(t *testing.T) {
	src := []byte(`<?php
class User {
    public function getName() {
        return $this->format("user");
    }

    private function format($value) {
        return trim($value);
    }
}

function trim($str) {
    return $str;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	// getName 方法体内部有 $this->format("user") 调用
	var getNameNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "getName" {
			getNameNode = n
			break
		}
	}
	if getNameNode == nil {
		t.Fatal("expected method node 'getName' not found")
	}

	var foundCall bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls || e.From != getNameNode.ID {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		methodName := toNode.Method
		if methodName == "" {
			methodName = toNode.Name
		}
		if methodName == "format" && e.ArgCount != nil && *e.ArgCount == 1 {
			foundCall = true
			break
		}
	}
	if !foundCall {
		t.Fatal("expected call edge from 'getName' to 'format' with arg count 1 not found")
	}
}


