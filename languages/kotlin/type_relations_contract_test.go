package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinQualifiedGenericRelations preserves inheritance and enum facts.
func TestKotlinQualifiedGenericRelations(t *testing.T) {
	const source = `interface Carrier
open class Parent<T>
class Child : demo.Parent<String>(), Carrier
enum class Color { RED, GREEN }
`
	result, err := NewKotlinExtractor().Extract("Relations.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var childID, colorID string
	memberIDs := map[string]string{}
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		if node.Kind == basetypes.KindType && node.Name == "Child" {
			childID = node.ID
		}
		if node.Kind == basetypes.KindType && node.Name == "Color" {
			colorID = node.ID
		}
		if node.Kind == basetypes.KindEnumMember {
			memberIDs[node.Name] = node.ID
		}
	}
	if childID == "" || colorID == "" || memberIDs["RED"] == "" || memberIDs["GREEN"] == "" {
		t.Fatalf("missing declared relation nodes: child=%q color=%q entries=%#v", childID, colorID, memberIDs)
	}
	var extends, implements, members int
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if edge.From == childID && edge.Kind == basetypes.EdgeExtends && result.EdgeTargetIdentity(edge).SymbolName() == "Parent" {
			extends++
		}
		if edge.From == childID && edge.Kind == basetypes.EdgeImplements && result.EdgeTargetIdentity(edge).SymbolName() == "Carrier" {
			implements++
		}
		if edge.Kind == basetypes.EdgeMemberOf && edge.To == colorID && (edge.From == memberIDs["RED"] || edge.From == memberIDs["GREEN"]) {
			members++
		}
	}
	if extends != 1 || implements != 1 || members != 2 {
		t.Fatalf("extends=%d implements=%d members=%d", extends, implements, members)
	}
}
