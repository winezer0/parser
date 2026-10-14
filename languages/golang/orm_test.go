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

	// Verify that the KindTable node has been generated
	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	if len(tables) == 0 {
		t.Fatal("expected at least one KindTable node")
	}

	// Verify that the table name is snake_case + plural
	found := false
	var tableNames []string
	for _, n := range tables {
		tableNames = append(tableNames, n.Name)
		if n.Name == "users" {
			if n.StartLine != 3 || n.EndLine != 6 {
				t.Errorf("table node location = %d-%d, want 3-6", n.StartLine, n.EndLine)
			}
			found = true
		}
	}
	if !found {
		t.Errorf("expected table name 'users', got: %v", tableNames)
	}

	// Validate EdgeModelsTable edges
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

	// Verify binding is gorm-embed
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
	found := false
	for _, n := range tables {
		if n.Name == "custom_users" {
			if derivation, ok := n.Meta[basetypes.MetaDerivation].(string); !ok || derivation != "override" {
				t.Errorf("table derivation = %v, want override", n.Meta[basetypes.MetaDerivation])
			}
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected table name 'custom_users', got: %v", tableNames)
	}

	modelEdges := edgesOfKind(result.Edges, basetypes.EdgeModelsTable)
	if len(modelEdges) != 1 {
		t.Fatalf("models_table edges = %d, want 1", len(modelEdges))
	}
	if modelEdges[0].To == "" || modelEdges[0].To != tables[0].ID {
		t.Errorf("models_table target = %q, want overridden table node", modelEdges[0].To)
	}
	if tableName, ok := modelEdges[0].Meta[basetypes.MetaTableName].(string); !ok || tableName != "custom_users" {
		t.Errorf("models_table table_name = %v, want custom_users", modelEdges[0].Meta[basetypes.MetaTableName])
	}
	if derivation, ok := modelEdges[0].Meta[basetypes.MetaDerivation].(string); !ok || derivation != "override" {
		t.Errorf("models_table derivation = %v, want override", modelEdges[0].Meta[basetypes.MetaDerivation])
	}
}

// TestGoORMPointerTableNameOverride verifies pointer receiver overrides with raw string returns.
func TestGoORMPointerTableNameOverride(t *testing.T) {
	src := []byte("package foo\n\n" +
		"type User struct { Name string `gorm:\"column:name\"` }\n\n" +
		"func (*User) TableName() string { return `pointer_users` }\n")
	result, err := NewGoExtractor().Extract("pointer-table.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindTable && node.Name == "pointer_users" {
			if derivation, ok := node.Meta[basetypes.MetaDerivation].(string); !ok || derivation != "override" {
				t.Errorf("table derivation = %v, want override", node.Meta[basetypes.MetaDerivation])
			}
			return
		}
	}
	t.Fatal("missing pointer receiver table override")
}

// TestGoORMConditionalTableNameDoesNotOverride verifies divergent TableName returns remain conservative.
func TestGoORMConditionalTableNameDoesNotOverride(t *testing.T) {
	src := []byte(`package foo

type User struct { Name string ` + "`" + `gorm:"column:name"` + "`" + ` }

func (User) TableName() string {
	if enabled { return "active_users" }
	return "users"
}
`)
	result, err := NewGoExtractor().Extract("conditional-table.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindTable || node.Name != "users" {
			continue
		}
		if derivation, ok := node.Meta[basetypes.MetaDerivation].(string); !ok || derivation != "tag" {
			t.Fatalf("table derivation = %v, want tag", node.Meta[basetypes.MetaDerivation])
		}
		return
	}
	t.Fatal("missing conventional users table")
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
		{"leaf", "leaves"},
		{"knife", "knives"},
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
