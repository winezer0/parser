package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTypeScriptDataflow_ReadsThisField(t *testing.T) {
	src := []byte(`class User {
  name: string;

  getName() {
    return this.name;
  }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing read edge for this.name")
	}
}

func TestTypeScriptDataflow_WritesTypedObjectField(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function rename(user: User) {
  user.name = "next";
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeWrites) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing write edge for user.name")
	}
}

func TestTypeScriptDataflow_WritesFieldFromNewExpressionType(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function build() {
  const user = new User();
  user.name = "ok";
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeWrites) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing write edge for new User().name")
	}
}

func TestTypeScriptDataflow_ReadsThisFieldIntoLocalValueFlow(t *testing.T) {
	src := []byte(`class User {
  name: string;

  getName() {
    const value = this.name;
    return value;
  }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	var hasFieldToValue bool
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow) {
		if edge.From == fieldID && strings.Contains(edge.To, "::[value]::[") {
			hasFieldToValue = true
			break
		}
	}
	if !hasFieldToValue {
		t.Fatal("missing field User.name -> local value flow for this.name")
	}
}

func TestTypeScriptDataflow_ReadsTypedFieldIntoLocalValueFlow(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function pick(user: User) {
  const value = user.name;
  return value;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	var hasFieldToValue bool
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow) {
		if basetypes.ToNodeFromID(edge.From).Name == "$access_value" && strings.Contains(edge.To, "::[value]::[") {
			hasFieldToValue = true
			break
		}
	}
	if !hasFieldToValue {
		t.Fatal("missing actual user.name read -> local value flow")
	}
}

func TestTypeScriptDataflow_ReadsThisFieldInDirectReturn(t *testing.T) {
	src := []byte(`class User {
  name: string;

  getName() {
    return this.name;
  }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing read edge for direct return this.name")
	}
}

func TestTypeScriptDataflow_ReadsTypedFieldInDirectReturn(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function getName(user: User) {
  return user.name;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	found := false
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing read edge for direct return user.name")
	}
}

func TestTypeScriptDataflow_ReadsStaticField(t *testing.T) {
	src := []byte(`class User {
  static version: string;

  getVersion() {
    return User.version;
  }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "version")
	if fieldID == "" {
		t.Fatal("expected field node User.version")
	}
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			if edge.Meta[basetypes.MetaIsStaticAccess] != true {
				t.Fatalf("expected static access metadata, got %#v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing read edge for User.version")
}

func TestTypeScriptDataflow_ReadsFieldThroughStringSubscript(t *testing.T) {
	src := []byte(`class User {
  name: string;
}

function getName(user: User) {
  return user["name"];
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "User", "name")
	if fieldID == "" {
		t.Fatal("expected field node User.name")
	}
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "User" && edge.To == fieldID {
			return
		}
	}
	t.Fatal("missing read edge for user[\"name\"]")
}

func TestTypeScriptDataflow_ReadsFieldThroughOptionalChain(t *testing.T) {
	src := []byte(`class User {
  profile: Profile;
}

class Profile {
  name: string;
}

function getName(user: User) {
  return user?.profile?.name;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldID := tsFindFieldNodeID(result, "Profile", "name")
	if fieldID == "" {
		t.Fatal("expected field node Profile.name")
	}
	for _, edge := range tsEdgesOfKind(result.Edges, basetypes.EdgeReads) {
		if edge.Meta[basetypes.MetaReceiverType] == "Profile" && edge.To == fieldID {
			return
		}
	}
	t.Fatal("missing read edge for user?.profile?.name")
}
