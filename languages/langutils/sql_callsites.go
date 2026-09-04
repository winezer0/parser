package langutils

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

const SQLCallsiteVia = basetypes.ViaSQLCallsite

var (
	sqlRPCRe       = regexp.MustCompile(`\.rpc\s*\(\s*['"` + "`" + `]([A-Za-z_][\w]*)['"` + "`" + `]`)
	sqlAlchemyFnRe = regexp.MustCompile(`\bfunc\.([A-Za-z_]\w*)\s*\(`)
	sqlJavaRe      = regexp.MustCompile(`\b(createNativeQuery|createSQLQuery|prepareStatement|executeQuery|executeUpdate|query)\s*\(\s*['"]`)
	sqlCSharpRe    = regexp.MustCompile(`\b(FromSqlRaw|FromSqlInterpolated|ExecuteSqlRaw|ExecuteSqlInterpolated)\s*\(\s*[$@]?['"]`)
	sqlPHPRe       = regexp.MustCompile(`\b(DB::(?:select|statement|insert|update|delete)|query|exec)\s*\(\s*['"]`)
	sqlRustRe      = regexp.MustCompile(`\b(query|query_as|execute|sqlx::query|diesel::sql_query)!?\s*\(\s*['"]`)
)

// SQLCallPlaceholderWithContext generates a placeholder node ID for an SQL function call with ParserContext.
func SQLCallPlaceholderWithContext(fn string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fn, QualName: "sqlfn", IsResolved: false},
		pc,
	)
}

// EmitSQLCallsiteEdges emits SQL callsite edges whose targets use ParserContext-aware unresolved ToNode values.
func EmitSQLCallsiteEdges(src []byte, callerFor func(line int) string, em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil || callerFor == nil {
		return
	}
	language := em.Language
	filePath := em.FilePath
	result := em.Result
	type site struct {
		fn   string
		line int
	}
	var sites []site
	for _, m := range sqlRPCRe.FindAllSubmatchIndex(src, -1) {
		sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: LineAt(src, m[0])})
	}
	if language == "python" { // TODO: the language string is hardcoded here.
		for _, m := range sqlAlchemyFnRe.FindAllSubmatchIndex(src, -1) {
			sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: LineAt(src, m[0])})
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
			sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: LineAt(src, m[0])})
		}
	}
	for _, s := range sites {
		if s.fn == "" {
			continue
		}
		caller := callerFor(s.line)
		if caller == "" {
			continue
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: caller,
			To:   basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: s.fn, QualName: "sqlfn", IsResolved: false},
			Kind: basetypes.EdgeCalls, SourceFile: filePath, Line: s.line,
			Origin: basetypes.OriginASTInferred, Vias: []string{SQLCallsiteVia},
			Meta: map[string]any{basetypes.MetaSQLFunction: s.fn},
		}))
	}
}
