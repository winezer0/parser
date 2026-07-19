package langutils

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
)

const SQLCallsiteVia = basetypes.ViaSQLCallsite

var (
	sqlRPCRe       = regexp.MustCompile(`\.rpc\s*\(\s*['"` + "`" + `]([A-Za-z_][\w]*)['"` + "`" + `]`)
	sqlAlchemyFnRe = regexp.MustCompile(`\bfunc\.([A-Za-z_]\w*)\s*\(`)
)

func SQLCallPlaceholder(fn string) string {
	return SQLCallPlaceholderWithContext(fn, nil)
}

// SQLCallPlaceholderWithContext 生成带 ParserContext 的 SQL 函数调用占位节点 ID。
func SQLCallPlaceholderWithContext(fn string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fn, QualName: "sqlfn", IsResolved: false},
		pc,
	)
}

func EmitSQLCallsiteEdges(src []byte, language string, callerFor func(line int) string, filePath string, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	type site struct {
		fn   string
		line int
	}
	var sites []site
	for _, m := range sqlRPCRe.FindAllSubmatchIndex(src, -1) {
		sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: LineAt(src, m[0])})
	}
	if language == "python" { //TODO此处语言字符串硬编码
		for _, m := range sqlAlchemyFnRe.FindAllSubmatchIndex(src, -1) {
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
		edge := &basetypes.Edge{
			From: caller, To: SQLCallPlaceholderWithContext(s.fn, pc), Kind: basetypes.EdgeCalls,
			SourceFile: filePath, Line: s.line, Origin: basetypes.OriginASTInferred,
			Via:  SQLCallsiteVia,
			Meta: map[string]any{basetypes.MetaSQLFunction: s.fn},
		}
		basetypes.ApplyParserContextToEdge(edge, pc)
		result.AddEdge(edge)
	}
}
