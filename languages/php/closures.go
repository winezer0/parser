package php

import (
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// phpOrderedClosureIDs returns closure IDs in lexical source order.
func phpOrderedClosureIDs(closures map[string]*sitter.Node) []string {
	ids := make([]string, 0, len(closures))
	for id := range closures {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		left, right := closures[ids[i]], closures[ids[j]]
		if left.StartByte() != right.StartByte() {
			return left.StartByte() < right.StartByte()
		}
		return ids[i] < ids[j]
	})
	return ids
}

// walkPhpNodes recursively walks AST nodes and invokes fn for each node.
// When fn returns false, recursion stops for that node's children.
func walkPhpNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkPhpNodes(node.NamedChild(i), fn)
	}
}

// emitPhpClosureDeclarations emits closure and parameter declarations during P0.
func (h *PhpHandler) emitPhpClosureDeclarations(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, closureBodies map[string]*sitter.Node) {
	if body == nil {
		return
	}
	walkPhpNodes(body, func(n *sitter.Node) bool {
		if n != body && (n.Type() == "function_definition" || n.Type() == "method_declaration") {
			return false
		}
		if n.Type() != "anonymous_function" && n.Type() != "arrow_function" {
			return true
		}
		closureNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(int(n.StartPoint().Row) + 1), FilePath: em.FilePath,
			StartLine: int(n.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
			EndLine: int(n.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(n.EndPoint().Column),
			Language: basetypes.LanguagePHP, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		h.emitPHPFunctionShape(n, src, closureNode)
		em.Result.AddNode(closureNode)
		emitPHPClosureOwnership(ownerID, closureNode.ID, n, em)
		h.emitPHPFunctionShapeSubGraph(closureNode.ID, n, src, em, closureNode.StartLine)
		closureBodies[closureNode.ID] = n
		if closureBody := n.ChildByFieldName("body"); closureBody != nil {
			h.emitPhpClosureDeclarations(closureNode.ID, closureBody, src, em, closureBodies)
		}
		return false
	})
}

func emitPHPClosureOwnership(ownerID, closureID string, sourceNode *sitter.Node, em *tsemitter.NodeEmitter) {
	spec := tsemitter.EdgeSpec{
		From: closureID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeMemberOf,
		SourceNode: sourceNode, Origin: basetypes.OriginASTResolved,
	}
	if basetypes.ToNodeFromID(ownerID).NodeKind == basetypes.KindFile {
		spec.From = ownerID
		spec.To = basetypes.ToNodeFromID(closureID)
		spec.Kind = basetypes.EdgeDefines
	}
	em.Result.AddEdge(em.Edge(spec))
}

// emitPhpClosureCaptures projects capture facts through the shared query and exact graph declarations.
func (h *PhpHandler) emitPhpClosureCaptures(closureID string, closure *sitter.Node, expressions *phpExpressionContext, em *tsemitter.NodeEmitter) {
	if closure == nil || expressions == nil {
		return
	}
	var scopeID int
	for _, scope := range em.Result.LexicalSnapshot.Scopes {
		if scope.Kind == basetypes.LexicalFunction && scope.Start == phpPosition(closure) {
			scopeID = scope.ID
			break
		}
	}
	if scopeID == 0 {
		return
	}
	seen := map[string]bool{}
	body := closure.ChildByFieldName("body")
	if body == nil {
		return
	}
	for _, fact := range em.Result.LexicalSnapshot.Bindings {
		if fact.ScopeID != scopeID || fact.Implicit || fact.Declaration.Line == 0 || !strings.HasPrefix(fact.Name, "$") {
			continue
		}
		declaration := expressions.sites[fact.Declaration]
		if declaration == nil || declaration.StartByte() >= closure.StartByte() {
			continue
		}
		selected := expressions.lookup(fact.Name, "", body)
		if selected.Binding.Declaration != fact.Declaration {
			continue
		}
		target := expressions.graphDeclaration(selected.Binding)
		if target == "" || seen[target] {
			continue
		}
		seen[target] = true
		name := strings.TrimPrefix(fact.Name, "$")
		meta := map[string]any{basetypes.MetaCapturedVar: name, basetypes.MetaName: name}
		phpStampDeclaration(meta, fact.Declaration)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: closureID, To: basetypes.ToNodeFromID(target), Kind: basetypes.EdgeCaptures, Line: phpPosition(closure).Line, Meta: meta, Origin: basetypes.OriginASTResolved}))
	}
}
