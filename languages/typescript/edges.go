package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/annotations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- Edge generation logic ---

// emitTSClassHeritage emits class inheritance edges
func (h *TSHandler) emitTSClassHeritage(classNode *sitter.Node, src []byte, filePath string, classID string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if classNode == nil {
		return
	}
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "class_heritage", "extends_type_clause", "implements_type_clause":
			h.emitTSHeritageClause(child, src, filePath, classID, result, em)
		}
	}
}

// emitTSInterfaceHeritage emits interface inheritance edges
func (h *TSHandler) emitTSInterfaceHeritage(interfaceNode *sitter.Node, src []byte, filePath string, interfaceID string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if interfaceNode == nil {
		return
	}
	if clause, line, ok := tsInterfaceExtendsClauseFromAST(interfaceNode, src); ok {
		h.emitTSClauseTargets(clause, basetypes.EdgeExtends, filePath, interfaceID, line, result, em)
	}
}

func tsInterfaceExtendsClauseFromAST(interfaceNode *sitter.Node, src []byte) (string, int, bool) {
	for i := 0; i < int(interfaceNode.NamedChildCount()); i++ {
		child := interfaceNode.NamedChild(i)
		if child == nil {
			continue
		}
		if isTSInterfaceExtendsClause(child) {
			return child.Content(src), int(child.StartPoint().Row) + 1, true
		}
	}
	return "", 0, false
}

func isTSInterfaceExtendsClause(child *sitter.Node) bool {
	if child == nil {
		return false
	}
	return child.Type() == "extends_clause" || child.Type() == "extends_type_clause"
}

// emitTSHeritageClause emits heritage clause edges
func (h *TSHandler) emitTSHeritageClause(heritage *sitter.Node, src []byte, filePath string, fromID string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if heritage == nil {
		return
	}
	text := strings.TrimSpace(heritage.Content(src))
	if text == "" {
		return
	}
	line := int(heritage.StartPoint().Row) + 1

	if idx := strings.Index(text, " implements "); idx >= 0 {
		h.emitTSClauseTargets(text[:idx], basetypes.EdgeExtends, filePath, fromID, line, result, em)
		h.emitTSClauseTargets(text[idx+1:], basetypes.EdgeImplements, filePath, fromID, line, result, em)
		return
	}

	kind := basetypes.EdgeExtends
	if strings.HasPrefix(text, "implements ") || heritage.Type() == "implements_type_clause" {
		kind = basetypes.EdgeImplements
	}
	h.emitTSClauseTargets(text, kind, filePath, fromID, line, result, em)
}

// emitTSClauseTargets emits clause target edges
func (h *TSHandler) emitTSClauseTargets(clause string, kind basetypes.EdgeKind, filePath string, fromID string, line int, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	clause = strings.TrimSpace(clause)
	clause = strings.TrimPrefix(clause, "extends ")
	clause = strings.TrimPrefix(clause, "implements ")
	for _, part := range tsSplitHeritageTargets(clause) {
		name := tsHeritageTargetNameFromText(part)
		if name == "" {
			continue
		}
		if targetID := findTSHeritageTargetID(result, filePath, name); targetID != "" {
			toNode := basetypes.ToNode{ID: targetID, IsResolved: true}
			edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: kind, Line: line, Meta: tsHeritageRelationMeta(kind)})
			result.AddEdge(edge)
			continue
		}
		targetKind := basetypes.KindType
		if kind == basetypes.EdgeImplements {
			targetKind = basetypes.KindInterface
		}
		toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageTypeScript, NodeKind: targetKind, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: kind, Line: line, Meta: tsHeritageRelationMeta(kind)})
		result.AddEdge(edge)
	}
}

// tsSplitHeritageTargets separates only top-level heritage entries.
func tsSplitHeritageTargets(clause string) []string {
	var parts []string
	start, depth := 0, 0
	for i, ch := range clause {
		switch ch {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, clause[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, clause[start:])
}

func tsHeritageRelationMeta(kind basetypes.EdgeKind) map[string]any {
	if kind == basetypes.EdgeImplements {
		return basetypes.RelationSubtypeMeta(basetypes.RelationSubtypeInterfaceImpl)
	}
	return nil
}

func findTSHeritageTargetID(result *basetypes.ExtractionResult, filePath, name string) string {
	if result == nil || name == "" {
		return ""
	}
	var match string
	for _, node := range result.Nodes {
		if !isTSHeritageTargetNode(node, filePath, name) {
			continue
		}
		if match != "" {
			return ""
		}
		match = node.ID
	}
	return match
}

func isTSHeritageTargetNode(node *basetypes.Node, filePath, name string) bool {
	if node == nil || node.FilePath != filePath || node.Name != name {
		return false
	}
	return node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface
}

// tsHeritageTargetNameFromText extracts the heritage target name from text
func tsHeritageTargetNameFromText(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if idx := strings.Index(raw, "<"); idx >= 0 {
		raw = raw[:idx]
	}
	return strings.TrimSpace(raw)
}

// emitTSMethodAnnotationEdges emits method-level decorator annotation edges
// find decorator nodes preceding method nodes in class_body
func (h *TSHandler) emitTSMethodAnnotationEdges(methodNode *sitter.Node, ownerID string, em *tsemitter.NodeEmitter, src []byte, seen map[string]bool) {
	if methodNode == nil {
		return
	}
	parent := methodNode.Parent()
	if parent == nil {
		return
	}
	// find decorator nodes preceding method in class_body
	methodStart := int(methodNode.StartPoint().Row)
	for i := 0; i < int(parent.NamedChildCount()); i++ {
		child := parent.NamedChild(i)
		if child == nil || child.Type() != "decorator" {
			continue
		}
		// decorator must precede the method (same line or immediately above)
		decEnd := int(child.EndPoint().Row)
		if decEnd < methodStart || (decEnd == methodStart && child.EndPoint().Row <= methodNode.StartPoint().Row) {
			// collect function names called inside the decorator
			for j := 0; j < int(child.NamedChildCount()); j++ {
				sub := child.NamedChild(j)
				if sub == nil {
					continue
				}
				if sub.Type() == "call_expression" {
					fn := sub.ChildByFieldName("function")
					if fn != nil {
						name := fn.Content(src)
						args := annotations.ExtractParenArgs(sub.Content(src))
						emitTSAnnotationEdge(ownerID, name, args, int(sub.StartPoint().Row)+1, em, seen)
					}
					break
				}
				// simple decorator @name without arguments
				if sub.Type() == "identifier" {
					name := sub.Content(src)
					emitTSAnnotationEdge(ownerID, name, "", int(sub.StartPoint().Row)+1, em, seen)
				}
			}
		}
	}
}

// emitTSAnnotationEdges emits annotation edges
func (h *TSHandler) emitTSAnnotationEdges(decorators []*sitter.Node, ownerID string, em *tsemitter.NodeEmitter, src []byte, seen map[string]bool) {
	for _, dec := range decorators {
		call := nestDecoratorCall(dec)
		if call == nil {
			continue
		}
		if call.Type() == "decorator" {
			if name := call.NamedChild(0); name != nil && name.Type() == "identifier" {
				emitTSAnnotationEdge(ownerID, name.Content(src), "", int(dec.StartPoint().Row)+1, em, seen)
			}
			continue
		}
		fn := call.ChildByFieldName("function")
		if fn == nil {
			continue
		}
		name := fn.Content(src)
		args := annotations.ExtractParenArgs(call.Content(src))
		emitTSAnnotationEdge(ownerID, name, args, int(dec.StartPoint().Row)+1, em, seen)
	}
}

func emitTSAnnotationEdge(ownerID, name, args string, line int, em *tsemitter.NodeEmitter, seen map[string]bool) {
	edgeID := ownerID + "::ann::" + name
	if seen[edgeID] {
		return
	}
	seen[edgeID] = true
	annotations.EmitAnnotationEdge(ownerID, basetypes.LanguageTypeScript, name, args, line, em, seen)
}

// classDecorators gets the list of class decorators
func classDecorators(classNode *sitter.Node) []*sitter.Node {
	if classNode == nil {
		return nil
	}
	// Exported class decorators can be siblings under export_statement.
	if parent := classNode.Parent(); parent != nil && parent.Type() == "export_statement" {
		classNode = parent
	}
	var decorators []*sitter.Node
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child != nil && child.Type() == "decorator" {
			decorators = append(decorators, child)
		}
	}
	return decorators
}

// nestDecoratorCall gets the nested decorator call
func nestDecoratorCall(dec *sitter.Node) *sitter.Node {
	if dec == nil {
		return nil
	}
	for i := 0; i < int(dec.NamedChildCount()); i++ {
		child := dec.NamedChild(i)
		if child != nil && child.Type() == "call_expression" {
			return child
		}
	}
	return dec
}
