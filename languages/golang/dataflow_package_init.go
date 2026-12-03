package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoPackageInitializerDataflows handles only package var specs whose RHS invokes a function literal.
// The file node owns this evaluation; package declarations remain canonical Variable nodes.
func (h *GoHandler) emitGoPackageInitializerDataflows(src []byte, em *tsemitter.NodeEmitter, imports map[string]string, tenv typeEnv, paramsByFunc map[string]typeEnv, bodies *functions.FunctionBodyIndex, mode goFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool) {
	if em == nil || em.Root == nil || em.Result == nil || em.Result.LexicalIndex == nil || mode == goFlowBase && facts == nil {
		return
	}
	topLevelFuncs := make(map[string]struct{})
	for _, node := range em.Result.Nodes {
		if node.Kind == basetypes.KindFunction && node.FilePath == em.FilePath {
			topLevelFuncs[node.Name] = struct{}{}
		}
	}
	walkGoNodes(em.Root, func(spec *sitter.Node) bool {
		if spec.Type() != "var_spec" || !isGoPackageVarSpec(spec) {
			return true
		}
		values := expressionList(spec.ChildByFieldName("value"))
		if len(values) != 1 || values[0].Type() != "call_expression" {
			return true
		}
		call := values[0]
		function := goCallableBase(call.ChildByFieldName("function"))
		if function == nil || function.Type() != operationSyntaxFunctionLiteral {
			return true
		}
		walker := &goFlowWalker{
			handler: h, ownerID: em.FileID, filePath: em.FilePath, src: src,
			scope: newGoFlowScope(), em: em, emittedLocals: map[string]string{},
			imports: imports, tenv: tenv, paramsByFunc: paramsByFunc,
			topLevelFuncs: topLevelFuncs, mode: mode, facts: facts, functionBodies: bodies,
		}
		if mode == goFlowFull && len(candidates) > 0 {
			literalID := em.Result.NodeByID(walker.literalCallableID(function))
			if !goFullFlowCandidateSelected(literalID, candidates) {
				return true
			}
		}
		names := goVarSpecNames(spec)
		targets := make([]string, len(names))
		for i, name := range names {
			targets[i] = goPackageVariableTarget(name, src, em)
		}
		walker.handleCall(call, targets, false)
		return true
	})
}

// goPackageVariableTarget returns only a proven file-scope Variable declaration.
func goPackageVariableTarget(name *sitter.Node, src []byte, em *tsemitter.NodeEmitter) string {
	if name == nil || name.Type() != "identifier" || em == nil || em.Result == nil || em.Result.LexicalIndex == nil || em.Result.LexicalSnapshot == nil {
		return ""
	}
	selected := em.Result.LexicalIndex.Lookup(name.Content(src), goLexicalPositionAt(name))
	if !basetypes.HasLexicalStorageBinding(selected) {
		return ""
	}
	for _, scope := range em.Result.LexicalSnapshot.Scopes {
		if scope.ID == selected.Binding.ScopeID && scope.Kind == basetypes.LexicalFile {
			node := goFlowDeclarationNode(em, selected.Binding)
			if node != nil && node.Kind == basetypes.KindVariable {
				return node.ID
			}
			return ""
		}
	}
	return ""
}
