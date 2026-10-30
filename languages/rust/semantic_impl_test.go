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
	result, err := extractor.Extract("test.rs", src, nil)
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
	if methodNode.ArgCount == nil || !methodNode.ArgCount.IsExact() || methodNode.ArgCount.Min != 0 || methodNode.Meta[basetypes.MetaReceiverBinding] != basetypes.CallReceiverBound {
		t.Fatalf("expected zero ordinary arguments and a bound receiver, got %#v", methodNode)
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
	result, err := extractor.Extract("test.rs", src, nil)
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
	result, err := extractor.Extract("test.rs", src, nil)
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
