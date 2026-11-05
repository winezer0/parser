package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/jsts"
	sitter "github.com/winezer0/parser/tsitter"
)

// locationFlow adapts the current lexical scope to the shared JS/TS location model.
func (w *tsFlowWalker) locationFlow() *jsts.LocationFlow {
	if w.locations == nil {
		w.locations = jsts.NewLocationFlow(jsts.LocationFlowConfig{Emitter: w.em, Owner: w.ownerID, Source: w.src,
			Resolve: func(name string) []string { return w.scope.bindings[name] }, Sources: w.exprSources,
			BindCall: func(value *sitter.Node, target string) bool {
				if tsUnderlyingCallExpression(value) == nil {
					return false
				}
				w.recordTSCallResult(value, target, basetypes.SourceLineFromTreeSitterRow(value.StartPoint().Row))
				return true
			}})
	}
	return w.locations
}
