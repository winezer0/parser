package golang

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/sql"
	sitter "github.com/winezer0/parser/tsitter"
)

// goSQLExecMethods 是 Go 数据库驱动方法名集合，其第一个字符串参数被视为 SQL
var goSQLExecMethods = map[string]struct{}{
	"Query": {}, "QueryContext": {}, "QueryRow": {}, "QueryRowContext": {},
	"Exec": {}, "ExecContext": {}, "Prepare": {}, "PrepareContext": {},
	"Get": {}, "GetContext": {}, "Select": {}, "SelectContext": {},
	"NamedExec": {}, "NamedQuery": {}, "MustExec": {},
	"QueryRowContextScan": {},
}

// goSQLEvent 延迟记录一个检测到的 SQL 调用点
type goSQLEvent struct {
	method  string
	tables  []sql.TableRef
	columns []sql.ColumnRef
	query   string
	line    int
}

// goSQLDriverDialects 将 Go SQL 驱动导入路径映射到方言标签
var goSQLDriverDialects = map[string]string{
	"github.com/lib/pq": "postgres", "github.com/jackc/pgx": "postgres",
	"github.com/jackc/pgx/v4": "postgres", "github.com/jackc/pgx/v5": "postgres",
	"github.com/jackc/pgconn": "postgres", "github.com/jackc/pgxpool": "postgres",
	"github.com/go-sql-driver/mysql": "mysql", "github.com/go-mysql-org/go-mysql": "mysql",
	"github.com/mattn/go-sqlite3": "sqlite", "github.com/glebarez/go-sqlite": "sqlite",
	"modernc.org/sqlite":              "sqlite",
	"github.com/microsoft/go-mssqldb": "mssql", "github.com/denisenkom/go-mssqldb": "mssql",
}

// detectGoSQLCall 从调用表达式中检测 SQL 调用
func detectGoSQLCall(callExpr *sitter.Node, method string, src []byte) ([]sql.TableRef, []sql.ColumnRef, string, bool) {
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
		refs := sql.ExtractTables(query)
		if len(refs) == 0 {
			return nil, nil, "", false
		}
		cols := sql.ExtractColumns(query)
		return refs, cols, query, true
	}
	return nil, nil, "", false
}

// inferGoSQLDialect 根据导入路径推断 SQL 方言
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

// emitGoSQLEvents 将延迟的 SQL 记录转换为 KindTable/KindColumn 节点和边
func (h *GoHandler) emitGoSQLEvents(events []goSQLEvent, dialect string, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	if dialect == "" {
		dialect = "generic"
	}
	seenNodes := make(map[string]struct{})
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		for _, ref := range e.tables {
			tableID := sql.TableNodeID(dialect, ref.Schema, ref.Table)
			if _, ok := seenNodes[tableID]; !ok {
				seenNodes[tableID] = struct{}{}
				meta := map[string]any{basetypes.MetaTable: ref.Table, basetypes.MetaDialect: dialect}
				if ref.Schema != "" {
					meta[basetypes.MetaSchema] = ref.Schema
				}
				node := &basetypes.Node{
					ID: tableID, Kind: basetypes.KindTable, Name: ref.Table,
					FilePath: em.FilePath, Language: basetypes.LanguageGo, Meta: meta,
				}
				em.Result.AddPreparedNode(em.PrepareNodeObj(node))
			}
			edge := &basetypes.Edge{
				From: callerID, To: tableID, Kind: basetypes.EdgeQueries,
				SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginTextMatched,
				Meta: map[string]any{basetypes.MetaOp: ref.Op, basetypes.MetaMethod: e.method},
			}
			em.Result.AddEdge(em.PrepareEdgeObj(edge))
		}
		for _, col := range e.columns {
			colID := sql.ColumnNodeID(dialect, col.Schema, col.Table, col.Column)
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
				node := &basetypes.Node{
					ID: colID, Kind: basetypes.KindColumn, Name: col.Column,
					FilePath: em.FilePath, Language: basetypes.LanguageGo, Meta: meta,
				}
				em.Result.AddPreparedNode(em.PrepareNodeObj(node))
			}
			edgeKind := basetypes.EdgeReadsCol
			if col.Op == "write" {
				edgeKind = basetypes.EdgeWritesCol
			}
			edge := &basetypes.Edge{
				From: callerID, To: colID, Kind: edgeKind,
				SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginTextMatched,
				Meta: map[string]any{basetypes.MetaMethod: e.method},
			}
			em.Result.AddEdge(em.PrepareEdgeObj(edge))
		}
	}
}

// goSQLRPCPattern 匹配 client.rpc('fn_name', ...) 的 SQL 函数调用
var goSQLRPCPattern = regexp.MustCompile(`\.rpc\s*\(\s*['"\x60]([A-Za-z_][\w]*)['"\x60]`)

// goSQLCallsiteVia 标记 SQL callsite 来源
const goSQLCallsiteVia = basetypes.ViaSQLCallsite

// emitGoSQLCallsiteEdges 扫描源码中的 SQL 函数调用站点（如 client.rpc('fn')），
// 发射占位 EdgeCalls 到 UNRS::格式的 sqlfn::<name>，供后续索引阶段解析落地到 SQL 函数节点
func (h *GoHandler) emitGoSQLCallsiteEdges(src []byte, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	type site struct {
		fn   string
		line int
	}
	var sites []site
	for _, m := range goSQLRPCPattern.FindAllSubmatchIndex(src, -1) {
		sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: goLineAt(src, m[0])})
	}
	for _, s := range sites {
		if s.fn == "" {
			continue
		}
		callerID := callerLookup(s.line)
		if callerID == "" {
			continue
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: s.fn, QualName: "sqlfn", IsResolved: false}
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, s.line)
		edge.Origin = basetypes.OriginASTInferred
		edge.Via = goSQLCallsiteVia
		edge.Meta = map[string]any{basetypes.MetaSQLFunction: s.fn}
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
}

// goLineAt 计算字节偏移量所在的行号（1-based）
func goLineAt(src []byte, offset int) int {
	line := 1
	for i := 0; i < offset && i < len(src); i++ {
		if src[i] == '\n' {
			line++
		}
	}
	return line
}
