package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSFieldExtractionWithVisibility 验证 class 属性提取为 field 节点并携带正确 visibility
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

	// 收集所有 field 节点
	fields := map[string]*basetypes.Node{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			fields[n.Name] = n
		}
	}

	// 验证 4 个属性都被提取为 field 节点
	for _, name := range []string{"name", "age", "email", "title"} {
		if fields[name] == nil {
			t.Errorf("expected field node %q not found", name)
		}
	}

	// 验证 visibility 正确性（使用 ParseUnifiedNodeID 解析 ID）
	if f := fields["name"]; f != nil {
		if f.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPrivate {
			t.Errorf("name: expected visibility private, got %#v", f.Meta[basetypes.MetaVisibility])
		}
		if f.Meta[basetypes.MetaReceiver] != "User" {
			t.Errorf("name: expected receiver User, got %#v", f.Meta[basetypes.MetaReceiver])
		}
		// 验证 ID 可解析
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

	// title 无修饰符，TypeScript 默认 public
	if f := fields["title"]; f != nil {
		if f.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPublic {
			t.Errorf("title: expected visibility public (default), got %#v", f.Meta[basetypes.MetaVisibility])
		}
	}

	// 验证 member_of 边（field → type）
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf {
			fromParsed := basetypes.ParseToNode(e.From)
			if fromParsed.NodeKind == basetypes.KindField {
				return // 找到 field → type 的 member_of 边
			}
		}
	}
	t.Error("expected member_of edge for field not found")
}

// TestTSClassExportVisibility 验证 export class 携带 visibility=public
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
			// 验证 ID 可解析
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

// TestTSInterfaceExportVisibility 验证 export interface 携带 visibility=public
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

// TestTSTypeAliasExportVisibility 验证 export type 携带 visibility=public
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
			if n.Meta[basetypes.MetaAlias] != true {
				t.Errorf("ID: expected alias=true, got %#v", n.Meta[basetypes.MetaAlias])
			}
		}
	}
}

// TestTSFieldWithComplexType 验证复杂类型字段的提取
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
	// 验证 field_type 存在（具体格式取决于 normalizeTypeName 实现）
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
