package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractResolvedMethodCallEdgeForOptionReceiver(t *testing.T) {
	src := []byte(`struct User {}

impl User {
    fn name(&self) -> String {
        String::from("u")
    }
}

fn read_name() -> String {
    let user: Option<User> = todo!();
    user.name()
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "read_name" {
			funcNode = n
		}
		if n.Kind == basetypes.KindMethod && n.Name == "name" {
			methodNode = n
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'read_name' not found")
	}
	if methodNode == nil {
		t.Fatal("expected method node 'name' not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcNode.ID && edge.To == methodNode.ID {
			return
		}
	}
	t.Fatal("expected resolved calls edge from read_name to User::name for Option<User> not found")
}

func TestExtractResolvedPathMethodCallEdgeForBoxReceiver(t *testing.T) {
	src := []byte(`mod model {
    pub struct User {}
}

impl crate::model::User {
    fn name(&self) -> String {
        String::from("u")
    }
}

fn read_name() -> String {
    let user: Box<crate::model::User> = todo!();
    user.name()
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "read_name" {
			funcNode = n
		}
		if n.Kind == basetypes.KindMethod && n.Name == "name" {
			methodNode = n
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'read_name' not found")
	}
	if methodNode == nil {
		t.Fatal("expected method node 'name' not found")
	}
	if methodNode.Meta[basetypes.MetaReceiver] != "crate::model::User" {
		t.Fatalf("expected path receiver crate::model::User, got %#v", methodNode.Meta[basetypes.MetaReceiver])
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcNode.ID && edge.To == methodNode.ID {
			return
		}
	}
	t.Fatal("expected resolved calls edge from read_name to crate::model::User::name for Box<crate::model::User> not found")
}

func TestExtractFieldReadEdgeForBoxReceiver(t *testing.T) {
	src := []byte(`struct User {
    name: String,
}

fn read_name() -> String {
    let user: Box<User> = todo!();
    user.name
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "read_name" {
			funcNode = n
		}
		if n.Kind == basetypes.KindField && n.Name == "name" {
			fieldNode = n
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'read_name' not found")
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'name' not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == funcNode.ID && edge.To == fieldNode.ID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected reads edge from read_name to User.name for Box<User> not found")
}

func TestExtractFieldWriteEdgeForVecReceiver(t *testing.T) {
	src := []byte(`struct User {
    name: String,
}

fn write_name() {
    let user: Vec<User> = todo!();
    user.name = String::from("x");
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "write_name" {
			funcNode = n
		}
		if n.Kind == basetypes.KindField && n.Name == "name" {
			fieldNode = n
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'write_name' not found")
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'name' not found")
	}
	var foundWrite bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.From == funcNode.ID && edge.To == fieldNode.ID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			foundWrite = true
		}
	}
	if !foundWrite {
		t.Fatal("expected writes edge from write_name to User.name for Vec<User> not found")
	}
}

func TestExtractResolvedMethodCallEdgeForOptionBoxReceiver(t *testing.T) {
	src := []byte(`struct User {}

impl User {
    fn name(&self) -> String {
        String::from("u")
    }
}

fn read_name() -> String {
    let user: Option<Box<User>> = todo!();
    user.name()
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "read_name" {
			funcNode = n
		}
		if n.Kind == basetypes.KindMethod && n.Name == "name" {
			methodNode = n
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'read_name' not found")
	}
	if methodNode == nil {
		t.Fatal("expected method node 'name' not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcNode.ID && edge.To == methodNode.ID {
			return
		}
	}
	t.Fatal("expected resolved calls edge from read_name to User::name for Option<Box<User>> not found")
}

func TestExtractGenericTypeParams(t *testing.T) {
	src := []byte(`struct Container<T, U> {
    data: T,
    extra: U,
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Container" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		t.Fatal("expected type node 'Container' not found")
	}
	params, ok := typeNode.Meta[basetypes.MetaParams].([]string)
	if !ok || len(params) != 2 || params[0] != "T" || params[1] != "U" {
		t.Fatalf("expected generic params [T U], got %#v", typeNode.Meta[basetypes.MetaParams])
	}
}

func TestRustGenericMultipleBoundsEmitTypedAsEdges(t *testing.T) {
	src := []byte(`fn copy_value<T: Clone + Send>(value: T) -> T {
    value
}
`)
	result, err := NewRustExtractor().Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var genericID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindGenericParam && node.Name == "T" {
			genericID = node.ID
			if node.Meta[basetypes.MetaBound] != "Clone + Send" {
				t.Fatalf("generic bound = %#v, want original bound", node.Meta[basetypes.MetaBound])
			}
			break
		}
	}
	if genericID == "" {
		t.Fatal("expected generic parameter T")
	}
	found := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.From != genericID || edge.Kind != basetypes.EdgeTypedAs {
			continue
		}
		found[basetypes.ToNodeFromID(edge.To).Name] = true
	}
	if !found["Clone"] || !found["Send"] {
		t.Fatalf("typed_as bounds = %#v, want Clone and Send", found)
	}
}

func TestExtractTraitMethodNodeForImplTraitReceiver(t *testing.T) {
	src := []byte(`trait Processor {
    fn process(&self, v: i32) -> i32;
}

fn run() {
    let proc: impl Processor = todo!();
    proc.process(42);
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			funcNode = n
		}
		if n.Kind == basetypes.KindMethod && n.Name == "process" {
			recv, _ := n.Meta[basetypes.MetaReceiver].(string)
			if recv == "Processor" {
				methodNode = n
			}
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'run' not found")
	}
	if methodNode == nil {
		t.Fatal("expected trait method node 'process' for Processor not found")
	}
	if methodNode.Meta[basetypes.MetaImplTrait] != "Processor" {
		t.Fatalf("expected impl_trait Processor, got %#v", methodNode.Meta[basetypes.MetaImplTrait])
	}
	// Verify that method calls on impl Trait variables resolve to the trait method
	var foundCall bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcNode.ID && edge.To == methodNode.ID {
			foundCall = true
			if edge.Meta[basetypes.MetaReceiverType] != "Processor" {
				t.Fatalf("expected receiver_type Processor, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			if edge.ArgCount == nil || !edge.ArgCount.IsExact() || edge.ArgCount.Min != 1 || edge.Meta[basetypes.MetaCallReceiverMode] != basetypes.CallReceiverBound {
				t.Fatalf("expected one ordinary argument and a bound receiver, got %#v", edge)
			}
		}
	}
	if !foundCall {
		t.Fatal("expected resolved call edge from run to Processor::process via impl Trait")
	}
}

func TestExtractFieldReadEdgeForArcRwLockReceiver(t *testing.T) {
	src := []byte(`use std::sync::{Arc, RwLock};

struct User {
    name: String,
}

fn read_name() -> String {
    let user: Arc<RwLock<User>> = todo!();
    user.name
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "read_name" {
			funcNode = n
		}
		if n.Kind == basetypes.KindField && n.Name == "name" {
			fieldNode = n
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'read_name' not found")
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'name' not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == funcNode.ID && edge.To == fieldNode.ID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected reads edge from read_name to User.name for Arc<RwLock<User>> not found")
}
