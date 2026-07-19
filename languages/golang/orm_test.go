package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoORM_GormTag(t *testing.T) {
	src := []byte(`package foo

type User struct {
	ID   uint   ` + "`" + `gorm:"primaryKey" json:"id"` + "`" + `
	Name string ` + "`" + `gorm:"column:name" json:"name"` + "`" + `
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// 验证 KindTable 节点已生成
	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	if len(tables) == 0 {
		t.Fatal("expected at least one KindTable node")
	}

	// 验证表名是 snake_case + 复数
	found := false
	var tableNames []string
	for _, n := range tables {
		tableNames = append(tableNames, n.Name)
		if n.Name == "users" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected table name 'users', got: %v", tableNames)
	}

	// 验证 EdgeModelsTable 边
	modelEdges := edgesOfKind(result.Edges, basetypes.EdgeModelsTable)
	if len(modelEdges) == 0 {
		t.Fatal("expected EdgeModelsTable edge")
	}
}

func TestGoORM_GormModelEmbed(t *testing.T) {
	src := []byte(`package foo

type User struct {
	gorm.Model
	Name string
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	if len(tables) == 0 {
		t.Fatal("expected KindTable node from gorm.Model embed")
	}

	modelEdges := edgesOfKind(result.Edges, basetypes.EdgeModelsTable)
	if len(modelEdges) == 0 {
		t.Fatal("expected EdgeModelsTable edge")
	}

	// 验证 binding 是 gorm-embed
	if modelEdges[0].Meta == nil {
		t.Fatal("expected Meta on EdgeModelsTable edge")
	}
	if binding, ok := modelEdges[0].Meta[basetypes.MetaBinding].(string); !ok || binding != "gorm-embed" {
		t.Errorf("expected binding 'gorm-embed', got %v", modelEdges[0].Meta[basetypes.MetaBinding])
	}
}

func TestGoORM_TableNameOverride(t *testing.T) {
	src := []byte(`package foo

type User struct {
	Name string ` + "`" + `gorm:"column:name"` + "`" + `
}

func (u User) TableName() string {
	return "custom_users"
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	var tableNames []string
	for _, n := range tables {
		tableNames = append(tableNames, n.Name)
	}
	// TableName override 在索引阶段由 ResolveORMTableNameOverrides 处理，
	// 提取阶段直接使用约定表名
	found := false
	for _, n := range tables {
		if n.Name == "users" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected table name 'users' (convention), got: %v", tableNames)
	}

	// 验证 derivation 是 convention（提取阶段使用约定表名，override 在索引阶段处理）
	modelEdges := edgesOfKind(result.Edges, basetypes.EdgeModelsTable)
	if len(modelEdges) > 0 && modelEdges[0].Meta != nil {
		if deriv, ok := modelEdges[0].Meta[basetypes.MetaDerivation].(string); !ok {
			t.Errorf("missing derivation meta")
		} else if deriv != "convention" && deriv != "override" {
			t.Errorf("expected derivation 'convention' or 'override', got %v", modelEdges[0].Meta[basetypes.MetaDerivation])
		}
	}
}

func TestGoORM_NoORM(t *testing.T) {
	src := []byte(`package foo

type Config struct {
	Host string
	Port int
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	if len(tables) > 0 {
		t.Errorf("expected no KindTable nodes for non-ORM struct, got %d", len(tables))
	}
}

func TestGoORM_MultipleTables(t *testing.T) {
	src := []byte(`package foo

type User struct {
	gorm.Model
	Name string
}

type Order struct {
	gorm.Model
	UserID uint
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	if len(tables) < 2 {
		t.Errorf("expected at least 2 KindTable nodes, got %d", len(tables))
	}

	modelEdges := edgesOfKind(result.Edges, basetypes.EdgeModelsTable)
	if len(modelEdges) < 2 {
		t.Errorf("expected at least 2 EdgeModelsTable edges, got %d", len(modelEdges))
	}
}

func TestGoORM_CamelToSnake(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"User", "user"},
		{"OrderLine", "order_line"},
		{"HTTPHandler", "http_handler"},
		{"XMLParser", "xml_parser"},
		{"Simple", "simple"},
		{"ALLCAPS", "allcaps"},
	}
	for _, tt := range tests {
		result := camelToSnake(tt.input)
		if result != tt.expected {
			t.Errorf("camelToSnake(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestGoORM_Pluralize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"user", "users"},
		{"order", "orders"},
		{"class", "classes"},
		{"box", "boxes"},
		{"wish", "wishes"},
		{"city", "cities"},
		{"boy", "boys"},
		{"person", "persons"},
	}
	for _, tt := range tests {
		result := pluralize(tt.input)
		if result != tt.expected {
			t.Errorf("pluralize(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestGoORM_TableNodeID(t *testing.T) {
	result := ormTableNodeID("users", nil)
	expected := basetypes.ToNode{NodeKind: basetypes.KindTable, Name: "users", PkgName: "orm", IsResolved: true}.ToNodeID()
	if result != expected {
		t.Errorf("ormTableNodeID('users') = %q, want %q", result, expected)
	}
}

func TestGoORM_DialectMeta(t *testing.T) {
	src := []byte(`package foo

type User struct {
	gorm.Model
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	if len(tables) == 0 {
		t.Fatal("expected KindTable node")
	}

	if tables[0].Meta == nil {
		t.Fatal("expected Meta on KindTable node")
	}
	if dialect, ok := tables[0].Meta[basetypes.MetaDialect].(string); !ok || dialect != "orm" {
		t.Errorf("expected dialect 'orm', got %v", tables[0].Meta[basetypes.MetaDialect])
	}
	if source, ok := tables[0].Meta[basetypes.MetaSource].(string); !ok || source != "go-orm" {
		t.Errorf("expected source 'go-orm', got %v", tables[0].Meta[basetypes.MetaSource])
	}
}
