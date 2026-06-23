package langutils

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
)

const SQLCallsiteVia = "sql.callsite"

var (
	sqlRPCRe       = regexp.MustCompile(`\.rpc\s*\(\s*['"` + "`" + `]([A-Za-z_][\w]*)['"` + "`" + `]`)
	sqlAlchemyFnRe = regexp.MustCompile(`\bfunc\.([A-Za-z_]\w*)\s*\(`)
)

func SQLCallPlaceholder(fn string) string {
	return string(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fn, QualName: "sqlfn", IsResolved: false}.ToNodeID())
}

func EmitSQLCallsiteEdges(src []byte, language string, callerFor func(line int) string, filePath string, result *basetypes.ExtractionResult) {
	type site struct {
		fn   string
		line int
	}
	var sites []site
	for _, m := range sqlRPCRe.FindAllSubmatchIndex(src, -1) {
		sites = append(sites, site{fn: string(src[m[2]:m[3]]), line: LineAt(src, m[0])})
	}
	if language == "python" {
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
		result.Edges = append(result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(caller), To: basetypes.NodeString(SQLCallPlaceholder(s.fn)), Kind: basetypes.EdgeCalls,
			SourceFile: filePath, Line: s.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{"via": SQLCallsiteVia, basetypes.MetaSQLFunction: s.fn},
		})
	}
}
