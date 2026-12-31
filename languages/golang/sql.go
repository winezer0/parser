package golang

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sqlutils2 "github.com/winezer0/parser/languages/gosqlutils"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goSQLExecMethods is a collection of Go database driver method names, and its first string parameter is treated as SQL
var goSQLExecMethods = map[string]struct{}{
	"Query": {}, "QueryContext": {}, "QueryRow": {}, "QueryRowContext": {},
	"Exec": {}, "ExecContext": {}, "Prepare": {}, "PrepareContext": {},
	"Get": {}, "GetContext": {}, "Select": {}, "SelectContext": {},
	"NamedExec": {}, "NamedQuery": {}, "MustExec": {},
	"QueryRowContextScan": {},
}

// goSQLEvent Lazy logging of a detected SQL call site
type goSQLEvent struct {
	method  string
	tables  []sqlutils2.TableRef
	columns []sqlutils2.ColumnRef
	query   string
	line    int
	offset  uint32
}

// goSQLDriverDialects maps Go SQL driver import paths to dialect tags
var goSQLDriverDialects = map[string]string{
	"github.com/lib/pq": "postgres", "github.com/jackc/pgx": "postgres",
	"github.com/jackc/pgx/v4": "postgres", "github.com/jackc/pgx/v5": "postgres",
	"github.com/jackc/pgconn": "postgres", "github.com/jackc/pgxpool": "postgres",
	"github.com/go-sql-driver/mysql": "mysql", "github.com/go-mysql-org/go-mysql": "mysql",
	"github.com/mattn/go-sqlite3": "sqlite", "github.com/glebarez/go-sqlite": "sqlite",
	"modernc.org/sqlite":              "sqlite",
	"github.com/microsoft/go-mssqldb": "mssql", "github.com/denisenkom/go-mssqldb": "mssql",
}

// detectGoSQLCall detects SQL calls from call expressions
func detectGoSQLCall(callExpr *sitter.Node, method string, src []byte) ([]sqlutils2.TableRef, []sqlutils2.ColumnRef, string, bool) {
	if callExpr == nil {
		return nil, nil, "", false
	}
	if _, hit := goSQLExecMethods[method]; !hit {
		return nil, nil, "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil {
		return nil, nil, "", false
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		t := c.Type()
		if t != "interpreted_string_literal" && t != "raw_string_literal" {
			continue
		}
		query := strings.Trim(c.Content(src), "\"`")
		refs := sqlutils2.ExtractTables(query)
		if len(refs) == 0 {
			return nil, nil, "", false
		}
		cols := sqlutils2.ExtractColumns(query)
		return refs, cols, query, true
	}
	return nil, nil, "", false
}

// inferGoSQLDialect infers the SQL dialect based on the import path
func inferGoSQLDialect(imports map[string]string) string {
	for _, path := range imports {
		if dialect, ok := goSQLDriverDialects[path]; ok {
			return dialect
		}
		p := path
		for {
			i := lastSegmentSlash(p)
			if i < 0 {
				break
			}
			p = p[:i]
			if dialect, ok := goSQLDriverDialects[p]; ok {
				return dialect
			}
		}
	}
	return "generic"
}

func lastSegmentSlash(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '/' {
			return i
		}
	}
	return -1
}

// emitGoSQLEvents Convert deferred SQL records to KindTable/KindColumn nodes and edges
func (h *GoHandler) emitGoSQLEvents(events []goSQLEvent, dialect string, callerLookup func(offset uint32) string, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	if dialect == "" {
		dialect = "generic"
	}
	seenNodes := make(map[string]struct{})
	for _, e := range events {
		callerID := callerLookup(e.offset)
		if callerID == "" {
			continue
		}
		for _, ref := range e.tables {
			tableID := sqlutils2.TableNodeID(dialect, ref.Schema, ref.Table)
			if _, ok := seenNodes[tableID]; !ok {
				seenNodes[tableID] = struct{}{}
				meta := map[string]any{basetypes.MetaTable: ref.Table, basetypes.MetaDialect: dialect}
				if ref.Schema != "" {
					meta[basetypes.MetaSchema] = ref.Schema
				}
				em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
					ID: tableID, Kind: basetypes.KindTable, Name: ref.Table,
					FilePath: em.FilePath, Language: basetypes.LanguageGo, Meta: meta,
					StartLine: e.line, EndLine: e.line,
				}))
			}
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: callerID, To: basetypes.ToNode{ID: tableID, IsResolved: true}, Kind: basetypes.EdgeQueries,
				SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginTextMatched,
				Meta: map[string]any{basetypes.MetaOp: ref.Op, basetypes.MetaMethod: e.method},
			}))
		}
		for _, col := range e.columns {
			colID := sqlutils2.ColumnNodeID(dialect, col.Schema, col.Table, col.Column)
			if _, ok := seenNodes[colID]; !ok {
				seenNodes[colID] = struct{}{}
				meta := map[string]any{
					basetypes.MetaTable:   col.Table,
					basetypes.MetaColumn:  col.Column,
					basetypes.MetaDialect: dialect,
				}
				if col.Schema != "" {
					meta[basetypes.MetaSchema] = col.Schema
				}
				em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
					ID: colID, Kind: basetypes.KindColumn, Name: col.Column,
					FilePath: em.FilePath, Language: basetypes.LanguageGo, Meta: meta,
					StartLine: e.line, EndLine: e.line,
				}))
			}
			edgeKind := basetypes.EdgeReadsCol
			if col.Op == "write" {
				edgeKind = basetypes.EdgeWritesCol
			}
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: callerID, To: basetypes.ToNode{ID: colID, IsResolved: true}, Kind: edgeKind,
				SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginTextMatched,
				Meta: map[string]any{basetypes.MetaMethod: e.method},
			}))
		}
	}
}

// goSQLRPCPattern matches SQL function calls of client.rpc('fn_name', ...)
var goSQLRPCPattern = regexp.MustCompile(`\.rpc\s*\(\s*['"\x60]([A-Za-z_][\w]*)['"\x60]`)

// emitGoSQLCallsiteEdges scans the SQL function call site (such as client.rpc('fn')) in the source code,
// Emit placeholder EdgeCalls to sqlfn::<name> in UNRS::format for subsequent indexing stages to parse and land on the SQL function node
func (h *GoHandler) emitGoSQLCallsiteEdges(src []byte, callerLookup func(offset int) string, em *tsemitter.NodeEmitter) {
	type site struct {
		fn     string
		line   int
		col    int
		offset int
	}
	var sites []site
	for _, m := range goSQLRPCPattern.FindAllSubmatchIndex(src, -1) {
		sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: goLineAt(src, m[0]), col: srcutils.ColumnAt(src, m[0]), offset: m[0]})
	}
	for _, s := range sites {
		if s.fn == "" {
			continue
		}
		callerID := callerLookup(s.offset)
		if callerID == "" {
			continue
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: s.fn, QualName: "sqlfn", IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: s.line, SourceCol: s.col, Vias: []string{basetypes.ViaSQLCallsite}, Meta: map[string]any{basetypes.MetaSQLFunction: s.fn}, Origin: basetypes.OriginASTInferred})

		em.Result.AddEdge(edge)
	}
}

// goLineAt calculates the line number where the byte offset is located (1-based)
func goLineAt(src []byte, offset int) int {
	line := 1
	for i := 0; i < offset && i < len(src); i++ {
		if src[i] == '\n' {
			line++
		}
	}
	return line
}
