package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFieldRead(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $x = $u->name;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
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

	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReads || e.From != runFunc.ID {
			continue
		}
		// After parsing $u = new User(), the type of $u is User, so the field endpoint can resolve to a real Field node.
		if phpFieldEndpointMatches(result, e.To, "name", "User") && e.Meta[basetypes.MetaReceiverType] == "User" {
			foundRead = true
			break
		}
	}
	if !foundRead {
		t.Fatal("expected reads edge from 'run' to 'UNRS::User.name' with receiver_type=User not found")
	}
}

func TestExtractFieldWrite(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $u->name = "Alice";
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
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

	var foundWrite bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeWrites || e.From != runFunc.ID {
			continue
		}
		// After parsing $u = new User(), the type of $u is User, so the field endpoint can resolve to a real Field node.
		if phpFieldEndpointMatches(result, e.To, "name", "User") && e.Meta[basetypes.MetaReceiverType] == "User" {
			foundWrite = true
			break
		}
	}
	if !foundWrite {
		t.Fatal("expected writes edge from 'run' to 'UNRS::User.name' with receiver_type=User not found")
	}
}

func TestExtractFieldReadWithTypeEnv(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $x = $u->name;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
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

	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReads || e.From != runFunc.ID {
			continue
		}
		// $u = new User() => tenv["$u"] = "User" => the field endpoint can resolve to a real Field node.
		if phpFieldEndpointMatches(result, e.To, "name", "User") && e.Meta[basetypes.MetaReceiverType] == "User" {
			foundRead = true
			break
		}
	}
	if !foundRead {
		t.Fatal("expected reads edge from 'run' to 'UNRS::User.name' with receiver_type=User not found")
	}
}

func TestExtractFieldWriteWithTypeEnv(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $u->name = "Alice";
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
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

	var foundWrite bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeWrites || e.From != runFunc.ID {
			continue
		}
		if phpFieldEndpointMatches(result, e.To, "name", "User") && e.Meta[basetypes.MetaReceiverType] == "User" {
			foundWrite = true
			break
		}
	}
	if !foundWrite {
		t.Fatal("expected writes edge from 'run' to 'UNRS::User.name' with receiver_type=User not found")
	}
}

func TestExtractFieldReadInsideMethod(t *testing.T) {
	src := []byte(`<?php
class User {
    private string $name;

    public function getName() {
        return $this->name;
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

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

	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReads || e.From != getNameNode.ID {
			continue
		}
		if phpFieldEndpointMatches(result, e.To, "name", "$this") {
			foundRead = true
			break
		}
	}
	if !foundRead {
		t.Fatalf("expected reads edge from 'getName' to 'UNRS::$this.name'")
	}
}

func TestExtractFieldBothReadAndWrite(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $u->name = "Alice";
    $x = $u->name;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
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

	var foundWrite, foundRead bool
	for _, e := range result.Edges {
		if e.From != runFunc.ID {
			continue
		}
		if e.Kind == basetypes.EdgeWrites && phpFieldEndpointMatches(result, e.To, "name", "User") {
			foundWrite = true
		}
		if e.Kind == basetypes.EdgeReads && phpFieldEndpointMatches(result, e.To, "name", "User") {
			foundRead = true
		}
	}
	if !foundWrite {
		t.Fatal("expected writes edge not found")
	}
	if !foundRead {
		t.Fatal("expected reads edge not found")
	}
}

func phpFieldEndpointMatches(result *basetypes.ExtractionResult, id string, name string, typeName string) bool {
	oldID := basetypes.ToNode{
		NodeKind: basetypes.KindField,
		Name:     name,
		TypeName: typeName,
	}.ToNodeID()
	if id == oldID {
		return true
	}
	for _, node := range result.Nodes {
		if node != nil && node.ID == id && node.Kind == basetypes.KindField && node.Name == name {
			return true
		}
	}
	return false
}

// TestPhpDocPropertyVar tests property @var type edges.
func TestPhpDocPropertyVar(t *testing.T) {
	src := []byte(`<?php
class User {
    /**
     * @var string $name
     */
    private string $name;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "name" {
			fieldNode = n
			break
		}
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'name' not found")
	}

	var foundTypedAs bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs && e.From == fieldNode.ID {
			toNode := basetypes.ToNodeFromID(e.To)
			if toNode.Name == "string" {
				foundTypedAs = true
				break
			}
		}
	}
	if !foundTypedAs {
		t.Fatal("expected TypedAs edge from field 'name' to 'string' (from @var string)")
	}
}
