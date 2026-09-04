package gosqlutils

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractTables_BasicSelect(t *testing.T) {
	refs := ExtractTables(`SELECT * FROM users WHERE id = 1`)
	if len(refs) != 1 {
		t.Fatalf("expected 1 ref, got %d: %+v", len(refs), refs)
	}
	if refs[0].Table != "users" || refs[0].Op != "select" {
		t.Errorf("got %+v", refs[0])
	}
}

func TestExtractTables_JoinClauses(t *testing.T) {
	refs := ExtractTables(`SELECT u.name FROM users u JOIN orders o ON u.id = o.user_id`)
	if len(refs) != 2 {
		t.Fatalf("expected 2 refs, got %d: %+v", len(refs), refs)
	}
	got := map[string]bool{}
	for _, r := range refs {
		got[r.Table] = true
	}
	if !got["users"] || !got["orders"] {
		t.Errorf("missing refs: %v", got)
	}
}

func TestExtractTables_InsertUpdateDelete(t *testing.T) {
	cases := []struct {
		query string
		op    string
		table string
	}{
		{`INSERT INTO users (id, name) VALUES (1, 'a')`, "insert", "users"},
		{`UPDATE accounts SET balance = 0 WHERE id = 1`, "update", "accounts"},
		{`DELETE FROM sessions WHERE expired = true`, "delete", "sessions"},
		{`TRUNCATE TABLE logs`, "truncate", "logs"},
		{`TRUNCATE logs2`, "truncate", "logs2"},
	}
	for _, c := range cases {
		refs := ExtractTables(c.query)
		if len(refs) != 1 {
			t.Fatalf("%q → %d refs, want 1", c.query, len(refs))
		}
		if refs[0].Op != c.op || refs[0].Table != c.table {
			t.Errorf("%q → %+v, want op=%q table=%q", c.query, refs[0], c.op, c.table)
		}
	}
}

func TestExtractTables_QuotedIdentifiers(t *testing.T) {
	cases := []string{
		`SELECT * FROM "users" WHERE id = 1`, // ANSI
		"SELECT * FROM `users` WHERE id = 1", // MySQL backticks
		`SELECT * FROM [users] WHERE id = 1`, // T-SQL brackets
	}
	for _, q := range cases {
		refs := ExtractTables(q)
		if len(refs) != 1 || refs[0].Table != "users" {
			t.Errorf("%q → %+v, want table=users", q, refs)
		}
	}
}

func TestExtractTables_SchemaQualified(t *testing.T) {
	refs := ExtractTables(`SELECT * FROM public.users JOIN auth.sessions ON id = session_id`)
	if len(refs) != 2 {
		t.Fatalf("expected 2 refs, got %d", len(refs))
	}
	got := map[string]string{} // table → schema
	for _, r := range refs {
		got[r.Table] = r.Schema
	}
	if got["users"] != "public" {
		t.Errorf("users schema = %q, want public", got["users"])
	}
	if got["sessions"] != "auth" {
		t.Errorf("sessions schema = %q, want auth", got["sessions"])
	}
}

func TestExtractTables_DeduplicatesSameOpAndTable(t *testing.T) {
	refs := ExtractTables(`SELECT * FROM users JOIN users u2 ON 1=1`)
	// Both users references share op=select, schema="" — should dedupe.
	if len(refs) != 1 {
		t.Errorf("expected dedup to single users ref, got %d", len(refs))
	}
}

func TestExtractTables_MixedOps(t *testing.T) {
	q := `WITH x AS (SELECT * FROM source)
INSERT INTO target SELECT * FROM x`
	refs := ExtractTables(q)
	// `source` (select) + `target` (insert) + `x` (select) = 3
	if len(refs) != 3 {
		t.Errorf("expected 3 refs, got %d: %+v", len(refs), refs)
	}
}

func TestExtractTables_Empty(t *testing.T) {
	if r := ExtractTables(""); len(r) != 0 {
		t.Errorf("empty query should yield no refs")
	}
	if r := ExtractTables("SELECT 1"); len(r) != 0 {
		t.Errorf("no-table query should yield no refs")
	}
}

func TestStripQuoting(t *testing.T) {
	cases := []struct{ in, want string }{
		{`"users"`, "users"},
		{"`users`", "users"},
		{"[users]", "users"},
		{"users", "users"},
		{`"`, `"`},
	}
	for _, c := range cases {
		if got := stripQuoting(c.in); got != c.want {
			t.Errorf("stripQuoting(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSplitSchemaTable(t *testing.T) {
	cases := []struct {
		in            string
		schema, table string
	}{
		{"users", "", "users"},
		{"public.users", "public", "users"},
		{"db.public.users", "public", "users"}, // database segment dropped
		{`"public"."users"`, "public", "users"},
	}
	for _, c := range cases {
		s, t2 := splitSchemaTable(c.in)
		if s != c.schema || t2 != c.table {
			t.Errorf("splitSchemaTable(%q) = (%q,%q), want (%q,%q)", c.in, s, t2, c.schema, c.table)
		}
	}
}

func TestExtractCreateTables_Basic(t *testing.T) {
	src := `CREATE TABLE users (
    id BIGINT PRIMARY KEY,
    email TEXT UNIQUE
);

CREATE TABLE IF NOT EXISTS sessions (
    user_id BIGINT REFERENCES users(id),
    token TEXT
);
`
	refs := ExtractCreateTables(src)
	if len(refs) != 2 {
		t.Fatalf("expected 2 refs, got %d: %+v", len(refs), refs)
	}
	got := map[string]bool{}
	for _, r := range refs {
		got[r.Table] = true
		if r.Op != "create" {
			t.Errorf("op = %q, want create", r.Op)
		}
	}
	if !got["users"] || !got["sessions"] {
		t.Errorf("missing tables: %v", got)
	}
}

func TestExtractCreateTables_Variants(t *testing.T) {
	src := `
CREATE TEMPORARY TABLE t1 (id INT);
CREATE TEMP TABLE t2 (id INT);
CREATE GLOBAL TEMPORARY TABLE t3 (id INT);
CREATE UNLOGGED TABLE t4 (id INT);
CREATE TABLE IF NOT EXISTS t5 (id INT);
CREATE TABLE "quoted_name" (id INT);
CREATE TABLE auth.tokens (id INT);
`
	refs := ExtractCreateTables(src)
	if len(refs) != 7 {
		t.Fatalf("expected 7 refs, got %d: %+v", len(refs), refs)
	}
	gotSchemas := map[string]string{}
	for _, r := range refs {
		gotSchemas[r.Table] = r.Schema
	}
	if gotSchemas["tokens"] != "auth" {
		t.Errorf("auth.tokens schema = %q", gotSchemas["tokens"])
	}
	if gotSchemas["quoted_name"] != "" {
		t.Errorf("quoted-name should have no schema, got %q", gotSchemas["quoted_name"])
	}
}

func TestExtractCreateTables_DedupesSameSchemaTable(t *testing.T) {
	src := `
CREATE TABLE users (id INT);
CREATE TABLE users (id INT);
`
	refs := ExtractCreateTables(src)
	if len(refs) != 1 {
		t.Errorf("expected 1 deduped ref, got %d", len(refs))
	}
}

func TestExtractCreateTables_IgnoresAlterAndDrop(t *testing.T) {
	src := `
ALTER TABLE users ADD COLUMN name TEXT;
DROP TABLE sessions;
`
	if got := ExtractCreateTables(src); len(got) != 0 {
		t.Errorf("alter/drop should not produce CREATE refs, got %+v", got)
	}
}

func TestIsMigrationPath(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"db/migrate/001_create_users.sql", true},
		{"db/migrations/2024_01_init.sql", true},
		{"migrations/v1.sql", true},
		{"internal/db/migrations/init.sql", true},
		{"pkg/queries/select.sql", false},
		{"main.go", false},
		{"docs/migration_guide.md", false}, // not .sql
	}
	for _, c := range cases {
		if got := IsMigrationPath(c.path); got != c.want {
			t.Errorf("IsMigrationPath(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestMigrationNodeID(t *testing.T) {
	if got := MigrationNodeID("db/migrate/001_init.sql"); got != "migration::db/migrate/001_init.sql" {
		t.Errorf("got %q", got)
	}
}

func TestExtractColumns_InsertWrites(t *testing.T) {
	got := ExtractColumns("INSERT INTO users (id, email, name) VALUES ($1, $2, $3)")
	wantCols := map[string]bool{"id": false, "email": false, "name": false}
	for _, c := range got {
		if c.Op != "write" {
			t.Errorf("expected write op, got %q for %q", c.Op, c.Column)
		}
		if c.Table != "users" {
			t.Errorf("expected table users, got %q", c.Table)
		}
		if _, ok := wantCols[c.Column]; ok {
			wantCols[c.Column] = true
		}
	}
	for col, found := range wantCols {
		if !found {
			t.Errorf("expected column %q in result, got %v", col, got)
		}
	}
}

func TestExtractColumns_UpdateWrites(t *testing.T) {
	got := ExtractColumns("UPDATE users SET email = $1, updated_at = NOW() WHERE id = $2")
	wantCols := map[string]bool{"email": false, "updated_at": false}
	for _, c := range got {
		if c.Op != "write" {
			continue
		}
		if _, ok := wantCols[c.Column]; ok {
			wantCols[c.Column] = true
		}
	}
	for col, found := range wantCols {
		if !found {
			t.Errorf("expected SET column %q to surface as write; got %v", col, got)
		}
	}
}

func TestExtractColumns_SingleTableSelectReads(t *testing.T) {
	got := ExtractColumns("SELECT id, email, name FROM users WHERE id = $1")
	want := map[string]bool{"id": false, "email": false, "name": false}
	for _, c := range got {
		if c.Op != "read" {
			continue
		}
		if c.Table != "users" {
			continue
		}
		if _, ok := want[c.Column]; ok {
			want[c.Column] = true
		}
	}
	for col, found := range want {
		if !found {
			t.Errorf("expected read column %q; got %v", col, got)
		}
	}
}

func TestExtractColumns_StarSelectNoColumns(t *testing.T) {
	got := ExtractColumns("SELECT * FROM users")
	for _, c := range got {
		if c.Op == "read" {
			t.Errorf("SELECT * should not produce read columns; got %v", got)
		}
	}
}

func TestExtractColumns_JoinSelectReturnsNoColumns(t *testing.T) {
	got := ExtractColumns("SELECT u.id, o.id FROM users u JOIN orders o ON o.user_id = u.id")
	for _, c := range got {
		if c.Op == "read" {
			t.Errorf("multi-table SELECT should not emit columns in v1; got %v", got)
		}
	}
}

func TestColumnNodeID(t *testing.T) {
	cases := []struct {
		dialect, schema, table, column, wantPkg, wantType, wantQual string
	}{
		{"postgres", "public", "users", "email", "postgres", "public.users", "public.users.email"},
		{"", "", "users", "email", "generic", "users", "users.email"},
	}
	for _, c := range cases {
		got := ColumnNodeID(c.dialect, c.schema, c.table, c.column)
		parsed := basetypes.ToNodeFromID(got)
		if parsed.NodeKind != basetypes.KindColumn || parsed.Name != c.column || !parsed.IsResolved {
			t.Fatalf("ColumnNodeID parsed as %+v", parsed)
		}
		if parsed.PkgName != c.wantPkg || parsed.TypeName != c.wantType || parsed.QualName != c.wantQual {
			t.Errorf("ColumnNodeID fields = pkg:%q type:%q qual:%q, want pkg:%q type:%q qual:%q",
				parsed.PkgName, parsed.TypeName, parsed.QualName, c.wantPkg, c.wantType, c.wantQual)
		}
	}
}

func TestTableNodeID(t *testing.T) {
	cases := []struct {
		dialect, schema, table, wantPkg, wantQual string
	}{
		{"postgres", "public", "users", "postgres", "public.users"},
		{"", "", "users", "generic", "users"},
		{"mysql", "", "orders", "mysql", "orders"},
	}
	for _, c := range cases {
		got := TableNodeID(c.dialect, c.schema, c.table)
		parsed := basetypes.ToNodeFromID(got)
		if parsed.NodeKind != basetypes.KindTable || parsed.Name != c.table || !parsed.IsResolved {
			t.Fatalf("TableNodeID parsed as %+v", parsed)
		}
		if parsed.PkgName != c.wantPkg || parsed.QualName != c.wantQual {
			t.Errorf("TableNodeID fields = pkg:%q qual:%q, want pkg:%q qual:%q",
				parsed.PkgName, parsed.QualName, c.wantPkg, c.wantQual)
		}
	}
}

func TestProjectionColumns(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  []string
	}{
		{"plain columns", "SELECT id, name FROM users", []string{"id", "name"}},
		{"table-qualified", "SELECT u.id, u.name FROM users u", []string{"id", "name"}},
		{"alias wins", "SELECT total AS order_total, id FROM orders", []string{"order_total", "id"}},
		{"expression alias", "SELECT count(*) AS n, max(x) AS m FROM t", []string{"n", "m"}},
		{"cast inner AS ignored", "SELECT cast(zip AS text) AS zip_code FROM t", []string{"zip_code"}},
		{"unaliased expr dropped", "SELECT count(*), id FROM t", []string{"id"}},
		{"star yields nothing", "SELECT * FROM t", nil},
		{"final select of CTE", "WITH a AS (SELECT p FROM raw) SELECT x, y FROM a", []string{"x", "y"}},
		{"no from clause", "SELECT 1 AS id, 2 AS qty", []string{"id", "qty"}},
		{"empty", "", nil},
		{"dedup", "SELECT id, id FROM t", []string{"id"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ProjectionColumns(c.query)
			if len(got) != len(c.want) {
				t.Fatalf("ProjectionColumns(%q) = %v, want %v", c.query, got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Fatalf("ProjectionColumns(%q) = %v, want %v", c.query, got, c.want)
				}
			}
		})
	}
}

func TestExtractCreateTablesWithColumns(t *testing.T) {
	ddl := `
CREATE TABLE public.users (
    id bigint NOT NULL,
    email text NOT NULL,
    balance NUMERIC(10,2),
    PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS "events" (
    "id" BIGSERIAL PRIMARY KEY,
    name VARCHAR(255),
    CONSTRAINT uq_name UNIQUE (name),
    FOREIGN KEY (id) REFERENCES users (id)
);
`
	tables := ExtractCreateTablesWithColumns(ddl)
	if len(tables) != 2 {
		t.Fatalf("tables = %d, want 2: %+v", len(tables), tables)
	}

	byName := map[string]CreateTableDef{}
	for _, tb := range tables {
		byName[tb.Table] = tb
	}

	users, ok := byName["users"]
	if !ok {
		t.Fatal("users table not extracted")
	}
	if users.Schema != "public" {
		t.Errorf("users schema = %q, want public", users.Schema)
	}
	if got := colNames(users.Columns); !eqStrs(got, []string{"id", "email", "balance"}) {
		t.Errorf("users columns = %v, want [id email balance] (PRIMARY KEY skipped)", got)
	}
	// The inner comma of NUMERIC(10,2) must not split the column entry.
	for _, c := range users.Columns {
		if c.Name == "balance" && c.Type != "NUMERIC(10,2)" {
			t.Errorf("balance type = %q, want NUMERIC(10,2)", c.Type)
		}
	}

	events := byName["events"]
	if got := colNames(events.Columns); !eqStrs(got, []string{"id", "name"}) {
		t.Errorf("events columns = %v, want [id name] (CONSTRAINT/FOREIGN KEY skipped)", got)
	}
}
func colNames(cols []CreateColumn) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = c.Name
	}
	return out
}

func eqStrs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
