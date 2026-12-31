package rust

import (
	"fmt"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustContainerReceiverIdentity prevents element members from becoming container members.
func TestRustContainerReceiverIdentity(t *testing.T) {
	for _, tc := range []struct{ annotation, owner string }{
		{"Vec<User>", "Vec"}, {"Option<User>", "Option"}, {"Option<Box<User>>", "Option"},
		{"Cell<User>", "Cell"}, {"RefCell<User>", "RefCell"}, {"Mutex<User>", "Mutex"},
		{"std::sync::Arc<std::sync::RwLock<User>>", "std::sync::Arc"},
	} {
		t.Run(tc.annotation, func(t *testing.T) {
			source := fmt.Sprintf("struct User { name: String } impl User { fn len(&self)->usize {0} } fn inspect(value: %s) { value.len(); value.name; }", tc.annotation)
			extractor := NewRustExtractor()
			defer extractor.Close()
			result, err := extractor.Extract("container.rs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaReceiver] != "value" {
					continue
				}
				seen = true
				if edge.Meta[basetypes.MetaReceiverType] != tc.owner || result.EdgeTargetIdentity(edge).IsResolved {
					t.Fatalf("unexpected container call: %+v", edge)
				}
			}
			if !seen {
				t.Fatal("missing container call")
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && result.EdgeTargetIdentity(edge).IsResolved && result.EdgeTargetIdentity(edge).Name == "name" {
					t.Fatalf("container selected element field: %+v", edge)
				}
			}
		})
	}
}

// TestRustSmartPointerOwnMemberPrecedesDeref preserves a source wrapper's own declaration.
func TestRustSmartPointerOwnMemberPrecedesDeref(t *testing.T) {
	source := `struct User {} impl User { fn len(&self)->usize {0} } struct Box<T> { value:T } impl<T> Box<T> { fn len(&self)->usize {1} } fn inspect(value:Box<User>) { value.len(); }`
	extractor := NewRustExtractor()
	defer extractor.Close()
	result, err := extractor.Extract("own.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaReceiver] == "value" {
			if edge.Meta[basetypes.MetaReceiverType] != "Box" || !result.EdgeTargetIdentity(edge).IsResolved {
				t.Fatalf("own member lost: %+v", edge)
			}
			return
		}
	}
	t.Fatal("missing own member call")
}

// TestRustSmartPointerDerefRequiresStandardIdentity covers real pointers and local/dependency homonyms.
func TestRustSmartPointerDerefRequiresStandardIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, annotation string
		resolved                 bool
	}{
		{"box", "", "Box<User>", true},
		{"nested box", "", "Box<Box<User>>", true},
		{"rc", "use std::rc::Rc;", "Rc<User>", true},
		{"arc", "use std::sync::Arc;", "Arc<User>", true},
		{"local box", "struct Box<T>{value:T}", "Box<User>", false},
		{"dependency box", "use vendor::Box;", "Box<User>", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.prefix + "struct User{} impl User{fn len(&self)->usize{0}} fn inspect(value:" + tc.annotation + "){value.len();}"
			extractor := NewRustExtractor()
			defer extractor.Close()
			result, err := extractor.Extract("pointer.rs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaReceiver] == "value" {
					if result.EdgeTargetIdentity(edge).IsResolved != tc.resolved {
						t.Fatalf("pointer identity mismatch: %+v", edge)
					}
					if tc.resolved && edge.Meta[basetypes.MetaReceiverType] != "User" {
						t.Fatalf("inner receiver lost: %+v", edge)
					}
					return
				}
			}
			t.Fatal("missing pointer invocation")
		})
	}
}
