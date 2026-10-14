package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinNamedCompanionIdentity links a named companion to its owning class.
func TestKotlinNamedCompanionIdentity(t *testing.T) {
	const source = `class Factory {
 companion object Named {
  fun make(): Factory = Factory()
 }
}`
	result, err := NewKotlinExtractor().Extract("Factory.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var classID, companionID string
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindType {
			continue
		}
		if node.Name == "Factory" {
			classID = node.ID
		}
		if node.Name == "Named" && node.Meta[basetypes.MetaKind] == basetypes.SubKindCompanionObject && node.Meta[basetypes.MetaReceiver] == "Factory" {
			companionID = node.ID
		}
	}
	if classID == "" || companionID == "" {
		t.Fatalf("missing class or companion node: %q %q", classID, companionID)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeContains && edge.From == classID && edge.To == companionID {
			return
		}
	}
	t.Fatal("named companion is not owned by Factory")
}

// TestKotlinUnnamedCompanionsHaveSeparateOwners preserves identity across classes.
func TestKotlinUnnamedCompanionsHaveSeparateOwners(t *testing.T) {
	const source = `class First {
 companion object {
  fun make(): First = First()
 }
}
class Second {
 companion object {
  fun make(): Second = Second()
 }
}`
	result, err := NewKotlinExtractor().Extract("Companions.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{}
	companions := map[string]string{}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindType {
			continue
		}
		if node.Name == "First" || node.Name == "Second" {
			classes[node.Name] = node.ID
		}
		if node.Name == "Companion" && node.Meta[basetypes.MetaKind] == basetypes.SubKindCompanionObject {
			owner, _ := node.Meta[basetypes.MetaReceiver].(string)
			companions[owner] = node.ID
		}
	}
	if len(classes) != 2 || len(companions) != 2 || companions["First"] == companions["Second"] {
		t.Fatalf("classes=%#v companions=%#v", classes, companions)
	}
	for owner, companionID := range companions {
		found := false
		for _, edge := range result.Edges {
			if edge != nil && edge.Kind == basetypes.EdgeContains && edge.From == classes[owner] && edge.To == companionID {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing %s companion containment", owner)
		}
	}
}
