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
	var classID, companionID, methodID string
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		if node.Kind == basetypes.KindType && node.Name == "Factory" {
			classID = node.ID
		}
		if node.Kind == basetypes.KindType && node.Name == "Named" && node.Meta[basetypes.MetaKind] == basetypes.SubKindCompanionObject && node.Meta[basetypes.MetaReceiver] == "Factory" {
			companionID = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "make" {
			methodID = node.ID
		}
	}
	if classID == "" || companionID == "" || methodID == "" {
		t.Fatalf("missing class, companion, or method node: %q %q %q", classID, companionID, methodID)
	}
	var containsCompanion, ownsMethod bool
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		containsCompanion = containsCompanion || edge.Kind == basetypes.EdgeContains && edge.From == classID && edge.To == companionID
		ownsMethod = ownsMethod || edge.Kind == basetypes.EdgeMemberOf && edge.From == methodID && edge.To == classID
	}
	if !containsCompanion || !ownsMethod {
		t.Fatalf("Factory ownership: contains companion=%t, owns method=%t", containsCompanion, ownsMethod)
	}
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
