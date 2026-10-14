package frameworks

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
)

var (
	sqlRPCRe       = regexp.MustCompile(`\.rpc\s*\(\s*['"` + "`" + `]([A-Za-z_][\w]*)['"` + "`" + `]`)
	sqlAlchemyFnRe = regexp.MustCompile(`\bfunc\.([A-Za-z_]\w*)\s*\(`)
	sqlJavaRe      = regexp.MustCompile(`\b(createNativeQuery|createSQLQuery|prepareStatement|executeQuery|executeUpdate|query)\s*\(\s*['"]`)
	sqlCSharpRe    = regexp.MustCompile(`\b(FromSqlRaw|FromSqlInterpolated|ExecuteSqlRaw|ExecuteSqlInterpolated)\s*\(\s*[$@]?['"]`)
	sqlPHPRe       = regexp.MustCompile(`\b(DB::(?:select|statement|insert|update|delete)|query|exec)\s*\(\s*['"]`)
	sqlRustRe      = regexp.MustCompile(`\b(query|query_as|execute|sqlx::query|diesel::sql_query)!?\s*\(\s*['"]`)
)

// EmitSQLCallsiteEdges emits SQL callsite edges whose targets use ParserContext-aware unresolved ToNode values.
func EmitSQLCallsiteEdges(src []byte, callerFor func(line int) string, em *tsemitter.NodeEmitter) {
	if callerFor == nil {
		return
	}
	emitSQLCallsiteEdges(src, func(line, _ int) string { return callerFor(line) }, em)
}

// EmitSQLCallsiteEdgesAt emits SQL callsite edges using each call's byte offset to resolve its owner.
func EmitSQLCallsiteEdgesAt(src []byte, callerAt func(offset int) string, em *tsemitter.NodeEmitter) {
	if callerAt == nil {
		return
	}
	emitSQLCallsiteEdges(src, func(_, offset int) string { return callerAt(offset) }, em)
}

func emitSQLCallsiteEdges(src []byte, callerFor func(line, offset int) string, em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil || callerFor == nil {
		return
	}
	language := em.Language
	filePath := em.FilePath
	result := em.Result
	type site struct {
		fn     string
		line   int
		col    int
		offset int
	}
	var sites []site
	for _, m := range sqlRPCRe.FindAllSubmatchIndex(src, -1) {
		sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: srcutils.LineAt(src, m[0]), col: srcutils.ColumnAt(src, m[0]), offset: m[0]})
	}
	if language == "python" { // TODO: the language string is hardcoded here.
		for _, m := range sqlAlchemyFnRe.FindAllSubmatchIndex(src, -1) {
			sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: srcutils.LineAt(src, m[0]), col: srcutils.ColumnAt(src, m[0]), offset: m[0]})
		}
	}
	var frameworkSQLRe *regexp.Regexp
	switch language {
	case "java":
		frameworkSQLRe = sqlJavaRe
	case "csharp":
		frameworkSQLRe = sqlCSharpRe
	case "php":
		frameworkSQLRe = sqlPHPRe
	case "rust":
		frameworkSQLRe = sqlRustRe
	}
	if frameworkSQLRe != nil {
		for _, m := range frameworkSQLRe.FindAllStringSubmatchIndex(string(src), -1) {
			if len(m) < 4 {
				continue
			}
			sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: srcutils.LineAt(src, m[0]), col: srcutils.ColumnAt(src, m[0]), offset: m[0]})
		}
	}
	for _, s := range sites {
		if s.fn == "" {
			continue
		}
		caller := callerFor(s.line, s.offset)
		if caller == "" {
			continue
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: caller,
			To:   basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: s.fn, QualName: "sqlfn", IsResolved: false},
			Kind: basetypes.EdgeCalls, SourceFile: filePath, Line: s.line, SourceCol: s.col,
			Origin: basetypes.OriginASTInferred, Vias: []string{basetypes.ViaSQLCallsite},
			Meta: map[string]any{basetypes.MetaSQLFunction: s.fn},
		}))
	}
}
