package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoSQL_DetectSQLCall(t *testing.T) {
	src := []byte(`package foo

import "database/sql"

func GetUser(db *sql.DB) {
	db.Query("SELECT id, name FROM users WHERE id = ?", 1)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	if len(tables) == 0 {
		t.Fatal("expected KindTable node for 'users'")
	}
	found := false
	for _, n := range tables {
		if n.Name == "users" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected table 'users' in KindTable nodes")
	}

	queries := edgesOfKind(result.Edges, basetypes.EdgeQueries)
	if len(queries) == 0 {
		t.Fatal("expected EdgeQueries edge")
	}
	queryTarget := result.EdgeTargetIdentity(queries[0])
	if queryTarget.NodeKind != basetypes.KindTable || queryTarget.Name != "users" || !queryTarget.IsResolved {
		t.Fatalf("query target parsed as %+v", queryTarget)
	}
}

func TestGoSQL_DialectInference(t *testing.T) {
	tests := []struct {
		importPath string
		expected   string
	}{
		{"github.com/lib/pq", "postgres"},
		{"github.com/go-sql-driver/mysql", "mysql"},
		{"github.com/mattn/go-sqlite3", "sqlite"},
		{"modernc.org/sqlite", "sqlite"},
		{"github.com/microsoft/go-mssqldb", "mssql"},
		{"github.com/unknown/driver", "generic"},
	}
	for _, tt := range tests {
		imports := map[string]string{"db": tt.importPath}
		dialect := inferGoSQLDialect(imports)
		if dialect != tt.expected {
			t.Errorf("inferGoSQLDialect(%q) = %q, want %q", tt.importPath, dialect, tt.expected)
		}
	}
}

func TestGoSQL_DialectPrefixLookup(t *testing.T) {
	imports := map[string]string{"db": "github.com/jackc/pgx/v5/pool"}
	dialect := inferGoSQLDialect(imports)
	if dialect != "postgres" {
		t.Errorf("expected 'postgres' for pgx/v5/pool, got %q", dialect)
	}
}

func TestGoSQL_NoSQLCall(t *testing.T) {
	src := []byte(`package foo

func DoSomething() {
	fmt.Println("hello")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	if len(tables) > 0 {
		t.Errorf("expected no KindTable nodes for non-SQL code, got %d", len(tables))
	}
}

func TestGoSQL_DynamicQuerySkipped(t *testing.T) {
	src := []byte(`package foo

func GetUser(db *sql.DB, query string) {
	db.Query(query)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tables := nodesOfKind(result.Nodes, basetypes.KindTable)
	if len(tables) > 0 {
		t.Errorf("expected no KindTable nodes for dynamic query, got %d", len(tables))
	}
}

func TestGoSQL_MultipleTables(t *testing.T) {
	src := []byte(`package foo

func Join(db *sql.DB) {
	db.Query("SELECT u.name, o.total FROM users u JOIN orders o ON u.id = o.user_id")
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
}

func TestGoSQL_ColumnNodes(t *testing.T) {
	src := []byte(`package foo

func GetUser(db *sql.DB) {
	db.Query("SELECT id, name FROM users")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	columns := nodesOfKind(result.Nodes, basetypes.KindColumn)
	if len(columns) == 0 {
		t.Fatal("expected KindColumn nodes")
	}

	foundID, foundName := false, false
	for _, n := range columns {
		if n.StartLine != 4 || n.EndLine != 4 {
			t.Errorf("column %q location = %d-%d, want 4-4", n.Name, n.StartLine, n.EndLine)
		}
		if n.Name == "id" {
			foundID = true
		}
		if n.Name == "name" {
			foundName = true
		}
	}
	if !foundID {
		t.Error("expected column 'id'")
	}
	if !foundName {
		t.Error("expected column 'name'")
	}
	readColumns := edgesOfKind(result.Edges, basetypes.EdgeReadsCol)
	if len(readColumns) == 0 {
		t.Fatal("expected EdgeReadsCol edges")
	}
	for _, edge := range readColumns {
		toNode := result.EdgeTargetIdentity(edge)
		if toNode.NodeKind != basetypes.KindColumn || !toNode.IsResolved {
			t.Fatalf("reads_col target parsed as %+v", toNode)
		}
	}
}

func TestGoSQL_DialectMeta(t *testing.T) {
	src := []byte(`package foo

import "github.com/go-sql-driver/mysql"

func GetUser(db *sql.DB) {
	db.Query("SELECT id FROM users")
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
	if dialect, ok := tables[0].Meta[basetypes.MetaDialect].(string); !ok || dialect != "mysql" {
		t.Errorf("expected dialect 'mysql', got %v", tables[0].Meta[basetypes.MetaDialect])
	}
}
