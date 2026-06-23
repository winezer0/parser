package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractImplMethodMemberOf(t *testing.T) {
	src := []byte(`struct User {}

impl User {
    fn name(&self) -> String {
        String::from("u")
    }
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "name" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected impl method node 'name' not found")
	}
	if methodNode.ArgCount == nil || *methodNode.ArgCount != 1 {
		t.Fatalf("expected method arg count 1, got %#v", methodNode.ArgCount)
	}
	params, ok := methodNode.Meta[basetypes.MetaParams].([]string)
	if !ok || len(params) != 1 || params[0] != "self" {
		t.Fatalf("unexpected method params meta: %#v", methodNode.Meta[basetypes.MetaParams])
	}
	if methodNode.Meta[basetypes.MetaReturnType] != "String" {
		t.Fatalf("expected method return_type String, got %#v", methodNode.Meta[basetypes.MetaReturnType])
	}
	if methodNode.Meta[basetypes.MetaReceiver] != "User" {
		t.Fatalf("expected receiver User, got %#v", methodNode.Meta[basetypes.MetaReceiver])
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == methodNode.ID {
			return
		}
	}
	t.Fatal("expected member_of edge for impl method not found")
}

func TestExtractImplTraitEdge(t *testing.T) {
	src := []byte(`trait Readable {
    fn read(&self) -> String;
}

struct User {}

impl Readable for User {
    fn read(&self) -> String {
        String::from("u")
    }
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeImplements {
			return
		}
	}
	t.Fatal("expected implements edge for impl trait not found")
}

func TestExtractImplPathTraitEdge(t *testing.T) {
	src := []byte(`mod api {
    pub trait Readable {
        fn read(&self) -> String;
    }
}

mod model {
    pub struct User {}
}

impl crate::api::Readable for crate::model::User {
    fn read(&self) -> String {
        String::from("u")
    }
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
	if err != nil {
		t.Fatal(err)
	}
	var implMethodNode, traitMethodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindMethod || n.Name != "read" {
			continue
		}
		recv, _ := n.Meta[basetypes.MetaReceiver].(string)
		if recv == "crate::model::User" {
			implMethodNode = n
		}
		if recv == "Readable" {
			traitMethodNode = n
		}
	}
	if implMethodNode == nil {
		t.Fatal("expected impl method node 'read' with receiver crate::model::User")
	}
	if traitMethodNode == nil {
		t.Fatal("expected trait method node 'read' with receiver Readable")
	}
	if implMethodNode.Meta[basetypes.MetaImplTrait] != "crate::api::Readable" {
		t.Fatalf("expected impl_trait crate::api::Readable, got %#v", implMethodNode.Meta[basetypes.MetaImplTrait])
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeImplements {
			return
		}
	}
	t.Fatal("expected implements edge for path impl trait not found")
}

func TestExtractResolvedMethodCallEdge(t *testing.T) {
	src := []byte(`struct User {}

impl User {
    fn name(&self) -> String {
        String::from("u")
    }
}

fn read_name() -> String {
    let user: User = todo!();
    user.name()
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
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
	t.Fatal("expected resolved calls edge from read_name to User::name not found")
}

func TestExtractResolvedPathMethodCallEdge(t *testing.T) {
	src := []byte(`mod model {
    pub struct User {}
}

impl crate::model::User {
    fn name(&self) -> String {
        String::from("u")
    }
}

fn read_name() -> String {
    let user: crate::model::User = todo!();
    user.name()
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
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
	t.Fatal("expected resolved calls edge from read_name to crate::model::User::name not found")
}

func TestExtractResolvedAssociatedFunctionCallEdge(t *testing.T) {
	src := []byte(`struct User {}

impl User {
    fn new() -> User {
        User {}
    }
}

fn build_user() {
    User::new();
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "build_user" {
			funcNode = n
		}
		if n.Kind == basetypes.KindMethod && n.Name == "new" {
			methodNode = n
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'build_user' not found")
	}
	if methodNode == nil {
		t.Fatal("expected method node 'new' not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcNode.ID && edge.To == methodNode.ID {
			if edge.ArgCount == nil || *edge.ArgCount != 0 {
				t.Fatalf("expected call arg count 0, got %#v", edge.ArgCount)
			}
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected resolved calls edge from build_user to User::new not found")
}

func TestExtractResolvedAssociatedPathFunctionCallEdge(t *testing.T) {
	src := []byte(`mod model {
    pub struct User {}
}

impl crate::model::User {
    fn new() -> crate::model::User {
        crate::model::User {}
    }
}

fn build_user() {
    crate::model::User::new();
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "build_user" {
			funcNode = n
		}
		if n.Kind == basetypes.KindMethod && n.Name == "new" {
			methodNode = n
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'build_user' not found")
	}
	if methodNode == nil {
		t.Fatal("expected method node 'new' not found")
	}
	if methodNode.Meta[basetypes.MetaReceiver] != "crate::model::User" {
		t.Fatalf("expected path receiver crate::model::User, got %#v", methodNode.Meta[basetypes.MetaReceiver])
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcNode.ID && edge.To == methodNode.ID {
			if edge.ArgCount == nil || *edge.ArgCount != 0 {
				t.Fatalf("expected call arg count 0, got %#v", edge.ArgCount)
			}
			if edge.Meta[basetypes.MetaReceiverType] != "crate::model::User" {
				t.Fatalf("expected receiver_type crate::model::User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected resolved calls edge from build_user to crate::model::User::new not found")
}

func TestExtractUseAliasResolvedAssociatedCallEdge(t *testing.T) {
	src := []byte(`mod model {
    pub struct User {}
}

use crate::model::User as Account;

impl crate::model::User {
    fn new() -> crate::model::User {
        crate::model::User {}
    }
}

fn build_user() {
    Account::new();
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	var methodNode *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "build_user" {
			funcNode = node
		}
		if node.Kind == basetypes.KindMethod && node.Name == "new" {
			methodNode = node
		}
	}
	if funcNode == nil || methodNode == nil {
		t.Fatal("expected build_user function and new method")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcNode.ID && edge.To == methodNode.ID {
			if edge.Meta[basetypes.MetaReceiverType] != "crate::model::User" {
				t.Fatalf("expected alias receiver_type crate::model::User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected resolved alias associated call edge not found")
}

func TestExtractFieldReadEdge(t *testing.T) {
	src := []byte(`struct User {
    name: String,
}

fn read_name() -> String {
    let user: User = todo!();
    user.name
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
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
	t.Fatal("expected reads edge from read_name to User.name not found")
}

func TestExtractFieldWriteEdge(t *testing.T) {
	src := []byte(`struct User {
    name: String,
}

fn write_name() {
    let user: User = todo!();
    user.name = String::from("x");
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src)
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
		if edge.Kind == basetypes.EdgeReads && edge.From == funcNode.ID && edge.To == fieldNode.ID {
			t.Fatal("did not expect assignment lhs to produce reads edge")
		}
	}
	if !foundWrite {
		t.Fatal("expected writes edge from write_name to User.name not found")
	}
}
