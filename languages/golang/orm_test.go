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
	// TableName override is handled by ResolveORMTableNameOverrides during the indexing phase,
	// In the extraction phase, the agreed table name is used directly.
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

	// Verify that derivation is convention (conventional table names are used in the extraction phase, and override is handled in the indexing phase)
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
