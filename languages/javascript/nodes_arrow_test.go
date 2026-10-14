package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSArrowMembersPreserveCallableIdentity checks object and class field arrows.
func TestJSArrowMembersPreserveCallableIdentity(t *testing.T) {
	source := []byte("const service = { run: (value) => value };\nclass Box {\n  run = (value) => value;\n}\n")
	result, err := NewJavaScriptExtractor().Extract("arrow_members.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var objectArrow, classArrow, box *basetypes.Node
	for _, node := range result.Nodes {
		if node.Name == "run" && node.Kind == basetypes.KindFunction && node.StartLine == 1 {
			objectArrow = node
		}
		if node.Name == "run" && node.Kind == basetypes.KindMethod && node.StartLine == 3 {
			classArrow = node
		}
		if node.Name == "Box" && node.Kind == basetypes.KindType {
			box = node
		}
	}
	if objectArrow == nil || objectArrow.ArgCount == nil || !objectArrow.ArgCount.Contains(1) {
		t.Errorf("object arrow = %#v", objectArrow)
	}
	if classArrow == nil || classArrow.ArgCount == nil || !classArrow.ArgCount.Contains(1) || classArrow.Meta[basetypes.MetaReceiver] != "Box" {
		t.Errorf("class arrow = %#v", classArrow)
	}
	if box == nil || classArrow == nil {
		return
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == classArrow.ID && edge.To == box.ID {
			return
		}
	}
	t.Errorf("missing class arrow member_of %q -> %q", classArrow.ID, box.ID)
}

// TestJSXNamespacedComponentKeepsQualifiedName checks namespaced JSX rendering.
func TestJSXNamespacedComponentKeepsQualifiedName(t *testing.T) {
	source := []byte("function Page() { return <Svg:Icon />; }\n")
	result, err := NewJavaScriptExtractor().Extract("namespace.jsx", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeRendersChild && basetypes.ToNodeFromID(edge.From).Name == "Page" {
			seen++
			if basetypes.ToNodeFromID(edge.To).Name != "Svg:Icon" {
				t.Errorf("rendered component = %#v", edge)
			}
		}
	}
	if seen != 1 {
		t.Errorf("namespaced render facts = %d", seen)
	}
}

// TestJSQualifiedInheritanceAndJSXMembers retains qualified source evidence.
func TestJSQualifiedInheritanceAndJSXMembers(t *testing.T) {
	source := []byte("class Child extends pkg.Base {}\nfunction Page() { return <UI.Button />; }\n")
	result, err := NewJavaScriptExtractor().Extract("qualified.jsx", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var childID, pageID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Child" {
			childID = node.ID
		}
		if node.Kind == basetypes.KindFunction && node.Name == "Page" {
			pageID = node.ID
		}
	}
	if childID == "" || pageID == "" {
		t.Fatalf("missing Child/Page nodes: %q %q", childID, pageID)
	}
	inheritance, render := false, false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeExtends && edge.From == childID && basetypes.ToNodeFromID(edge.To).Name == "Base" && edge.Line == 1 {
			inheritance = true
		}
		if edge.Kind == basetypes.EdgeRendersChild && edge.From == pageID && basetypes.ToNodeFromID(edge.To).Name == "UI.Button" && edge.Line == 2 {
			render = true
		}
	}
	if !inheritance || !render {
		t.Errorf("qualified inheritance/render = %v/%v", inheritance, render)
	}
}

// TestJSXRenderEdgesIgnoreIntrinsicsAndDeduplicateComponents checks rendered children.
func TestJSXRenderEdgesIgnoreIntrinsicsAndDeduplicateComponents(t *testing.T) {
	source := []byte("function Page() { return <div><UI.Button /><Button></Button><span /><Button /></div>; }\n")
	result, err := NewJavaScriptExtractor().Extract("page.jsx", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"UI.Button": 1, "Button": 1}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeRendersChild || basetypes.ToNodeFromID(edge.From).Name != "Page" {
			continue
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		if _, ok := want[name]; !ok {
			t.Errorf("unexpected rendered component %q", name)
			continue
		}
		want[name]--
	}
	for name, remaining := range want {
		if remaining != 0 {
			t.Errorf("%s remaining render edges = %d", name, remaining)
		}
	}
}
