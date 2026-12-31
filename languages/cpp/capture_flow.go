package cpp

import (
	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// seedCaptures projects only producer-selected capture declarations into value flow.
func (w *cppFlowWalker) seedCaptures(lambda *sitter.Node) {
	if w.declarations == nil || w.em.Result.LexicalSnapshot == nil {
		return
	}
	for _, scope := range w.em.Result.LexicalSnapshot.Scopes {
		if scope.Kind != basetypes.LexicalFunction || scope.Start != cpplexical.Position(lambda) {
			continue
		}
		w.seedCaptureScope(scope.ID, lambda)
	}
}

// seedCaptureScope distinguishes capture syntax from the lambda's own parameters and locals.
func (w *cppFlowWalker) seedCaptureScope(scopeID int, lambda *sitter.Node) {
	for _, binding := range w.em.Result.LexicalSnapshot.Bindings {
		if binding.ScopeID != scopeID || binding.Namespace != "" {
			continue
		}
		sources := w.captureSources(binding, lambda)
		if len(sources) == 0 {
			continue
		}
		w.scope.bindings[binding.Declaration] = append([]string(nil), sources...)
		for _, source := range sources {
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: w.em.Result.EndpointIdentity(source), Kind: basetypes.EdgeCaptures, SourceNode: lambda}))
		}
	}
}

// captureSources interprets only the exact capture token selected by the producer.
func (w *cppFlowWalker) captureSources(binding basetypes.LexicalBindingFact, lambda *sitter.Node) []string {
	token := w.declarations.sites[binding.Declaration]
	if token == nil {
		return nil
	}
	if token.EndByte() <= lambda.StartByte() {
		return w.scope.bindings[binding.Declaration]
	}
	parent := token.Parent()
	if parent == nil {
		return nil
	}
	if parent.Type() == "lambda_capture_initializer" {
		return w.exprSources(parent.ChildByFieldName("right"))
	}
	if parent.Type() == "lambda_capture_specifier" {
		selected := w.declarations.lookup(token, token.Content(w.src), "")
		if selected.State == basetypes.LexicalBound {
			return w.scope.bindings[selected.Binding.Declaration]
		}
	}
	return nil
}
