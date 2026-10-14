package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaBeanProviderAndImportedParent checks declared framework and type facts.
func TestJavaBeanProviderAndImportedParent(t *testing.T) {
	const source = `import external.Base;
import external.Api;
class Box {}
class Use extends Base implements Api {
 @Bean Box provide() { return new Box(); }
}`
	result, err := NewJavaExtractor().Extract("bean-parent.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var ownerID, methodID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Use" {
			ownerID = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "provide" {
			methodID = node.ID
		}
	}
	if ownerID == "" || methodID == "" {
		t.Fatalf("missing owner=%q provider=%q", ownerID, methodID)
	}
	provides, extends, implements := 0, 0, 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeProvides && edge.From == methodID {
			provides++
			if target := basetypes.ToNodeFromID(edge.To); target.Name != "Box" || target.NodeKind != basetypes.KindType {
				t.Errorf("provided target=%#v", target)
			}
			if edge.Meta[basetypes.MetaProvidesFor] != "Box" {
				t.Errorf("provider type=%v", edge.Meta[basetypes.MetaProvidesFor])
			}
		}
		if edge.Kind == basetypes.EdgeExtends && edge.From == ownerID {
			extends++
			if basetypes.ToNodeFromID(edge.To).Name != "Base" {
				t.Errorf("parent = %#v", edge)
			}
		}
		if edge.Kind == basetypes.EdgeImplements && edge.From == ownerID {
			implements++
			if basetypes.ToNodeFromID(edge.To).Name != "Api" {
				t.Errorf("interface = %#v", edge)
			}
		}
	}
	if provides != 1 || extends != 1 || implements != 1 {
		t.Errorf("provider=%d parent=%d interface=%d", provides, extends, implements)
	}
}
