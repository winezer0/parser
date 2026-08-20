package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTSConstructorNewCall(t *testing.T) {
	src := []byte(`class User {
    constructor(name: string) {}
}

function run() {
    const u = new User("alice");
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := e.To
			if strings.Contains(to, "User") && e.Meta != nil {
				if isCtor, ok := e.Meta[basetypes.MetaIsConstructor].(bool); ok && isCtor {
					found = true
					break
				}
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls to User constructor with is_constructor meta")
	}
}

func TestTSConstructorNewNoArgs(t *testing.T) {
	src := []byte(`class Config {}

function load() {
    const cfg = new Config();
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls && e.Meta != nil {
			if isCtor, ok := e.Meta[basetypes.MetaIsConstructor].(bool); ok && isCtor {
				found = true
				if e.ArgCount == nil || !e.ArgCount.Contains(0) {
					t.Fatalf("expected ArgCount 0, got %#v", e.ArgCount)
				}
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls for new Config() with is_constructor meta")
	}
}

func TestTSClosureNode(t *testing.T) {
	src := []byte(`function outer() {
    const fn = () => 42;
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureNode = n
			break
		}
	}
	if closureNode == nil {
		t.Fatal("expected KindClosure node for arrow function")
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatalf("expected is_closure meta on closure node")
	}
}

func TestTSClosureMemberOf(t *testing.T) {
	src := []byte(`function runner() {
    const fn = () => 1;
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && strings.Contains(e.To, "runner") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to runner")
	}
}

func TestTSClosureCaptures(t *testing.T) {
	src := []byte(`function outer() {
    const msg = "hello";
    const fn = () => msg;
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	var hasCapture bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta[basetypes.MetaName].(string); ok && name == "msg" {
				hasCapture = true
			}
		}
	}
	if !hasCapture {
		t.Fatal("expected EdgeCaptures for 'msg' on closure")
	}
}

func TestTSClosureNoCaptureParams(t *testing.T) {
	src := []byte(`function outer() {
    const fn = (s: string) => s;
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta[basetypes.MetaName].(string); ok && name == "s" {
				t.Fatalf("parameter 's' should not be captured")
			}
		}
	}
}

func TestTSClosureNoCaptureLocals(t *testing.T) {
	src := []byte(`function outer() {
    const fn = () => {
        const x = 42;
        return x;
    };
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta[basetypes.MetaName].(string); ok && name == "x" {
				t.Fatalf("local variable 'x' should not be captured")
			}
		}
	}
}
