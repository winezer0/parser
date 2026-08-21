package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSFieldExtractionWithVisibility verifies class properties are extracted as field nodes with correct visibility
func TestTSFieldExtractionWithVisibility(t *testing.T) {
	src := []byte(`class User {
  private name: string;
  protected age: number;
  public email: string;
  title: string;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// collect all field nodes
	fields := map[string]*basetypes.Node{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			fields[n.Name] = n
		}
	}

	// verify all 4 properties are extracted as field nodes
	for _, name := range []string{"name", "age", "email", "title"} {
		if fields[name] == nil {
			t.Errorf("expected field node %q not found", name)
		}
	}

	// verify visibility correctness (using ParseUnifiedNodeID to parse IDs)
	if f := fields["name"]; f != nil {
		if f.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPrivate {
			t.Errorf("name: expected visibility private, got %#v", f.Meta[basetypes.MetaVisibility])
		}
		if f.Meta[basetypes.MetaReceiver] != "User" {
			t.Errorf("name: expected receiver User, got %#v", f.Meta[basetypes.MetaReceiver])
		}
		// verify ID is parseable
		parsed := basetypes.ParseUnifiedNodeID(f.ID)
		if parsed.NodeKind != basetypes.KindField {
			t.Errorf("name: expected KindField, got %s", parsed.NodeKind)
		}
	}

	if f := fields["age"]; f != nil {
		if f.Meta[basetypes.MetaVisibility] != basetypes.VisibilityProtected {
			t.Errorf("age: expected visibility protected, got %#v", f.Meta[basetypes.MetaVisibility])
		}
	}

	if f := fields["email"]; f != nil {
		if f.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPublic {
			t.Errorf("email: expected visibility public, got %#v", f.Meta[basetypes.MetaVisibility])
		}
	}

	// title has no modifier, TypeScript defaults to public
	if f := fields["title"]; f != nil {
		if f.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPublic {
			t.Errorf("title: expected visibility public (default), got %#v", f.Meta[basetypes.MetaVisibility])
		}
	}

	// verify member_of edge (field -> type)
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf {
			fromParsed := basetypes.ParseToNode(e.From)
			if fromParsed.NodeKind == basetypes.KindField {
				return // found field -> type member_of edge
			}
		}
	}
	t.Error("expected member_of edge for field not found")
}

// TestTSClassExportVisibility verifies export class carries visibility=public
func TestTSClassExportVisibility(t *testing.T) {
	src := []byte(`export class Config {
  host: string;
}

class Internal {
  secret: string;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Config" {
			if n.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPublic {
				t.Errorf("Config: expected visibility public (exported), got %#v", n.Meta[basetypes.MetaVisibility])
			}
			// verify ID is parseable
			parsed := basetypes.ParseUnifiedNodeID(n.ID)
			if parsed.NodeKind != basetypes.KindType {
				t.Errorf("Config: expected KindType, got %s", parsed.NodeKind)
			}
		}
		if n.Kind == basetypes.KindType && n.Name == "Internal" {
			if n.Meta != nil {
				if v, ok := n.Meta[basetypes.MetaVisibility]; ok && v != basetypes.VisibilityPrivate {
					t.Errorf("Internal: expected no visibility or private, got %#v", v)
				}
			}
		}
	}
}

// TestTSInterfaceExportVisibility verifies export interface carries visibility=public
func TestTSInterfaceExportVisibility(t *testing.T) {
	src := []byte(`export interface Readable {
  read(): string;
}

interface Internal {
  close(): void;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Readable" {
			if n.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPublic {
				t.Errorf("Readable: expected visibility public (exported), got %#v", n.Meta[basetypes.MetaVisibility])
			}
		}
	}
}

// TestTSTypeAliasExportVisibility verifies export type carries visibility=public
func TestTSTypeAliasExportVisibility(t *testing.T) {
	src := []byte(`export type ID = string;

type InternalID = number;
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "ID" {
			if n.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPublic {
				t.Errorf("ID: expected visibility public (exported), got %#v", n.Meta[basetypes.MetaVisibility])
			}
			if n.Meta[basetypes.MetaTypeAlias] != true {
				t.Errorf("ID: expected alias=true, got %#v", n.Meta[basetypes.MetaTypeAlias])
			}
		}
	}
}

// TestTSFieldWithComplexType verifies extraction of complex type fields
func TestTSFieldWithComplexType(t *testing.T) {
	src := []byte(`class Service {
  private items: Array<string>;
  protected callback: (x: number) => void;
  public readonly enabled: boolean = true;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fields := map[string]*basetypes.Node{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			fields[n.Name] = n
		}
	}

	if fields["items"] == nil {
		t.Fatal("expected field 'items'")
	}
	// verify field_type exists (exact format depends on normalizeTypeName implementation)
	if fields["items"].Meta[basetypes.MetaFieldType] == "" {
		t.Errorf("items: expected non-empty field_type, got empty")
	}
	if fields["items"].Meta[basetypes.MetaVisibility] != basetypes.VisibilityPrivate {
		t.Errorf("items: expected private, got %#v", fields["items"].Meta[basetypes.MetaVisibility])
	}

	if fields["callback"] == nil {
		t.Fatal("expected field 'callback'")
	}
	if fields["callback"].Meta[basetypes.MetaVisibility] != basetypes.VisibilityProtected {
		t.Errorf("callback: expected protected, got %#v", fields["callback"].Meta[basetypes.MetaVisibility])
	}
}
