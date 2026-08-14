package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// isCurrentFileKotlinType reports whether a name resolves to a type in the current file.
func (w *ktFlowWalker) isCurrentFileKotlinType(name string) bool {
	if w.em.Result != nil && w.em.Result.FileAnalysisIndex != nil {
		for _, node := range w.em.Result.FileAnalysisIndex.TypesNamed(name) {
			if node != nil && node.Kind == basetypes.KindType && node.FilePath == w.filePath {
				return true
			}
		}
		return false
	}
	for _, node := range w.em.Result.Nodes {
		if node == nil {
			continue
		}
		if node.Kind == basetypes.KindType && node.Name == name && node.FilePath == w.filePath {
			return true
		}
	}
	return false
}

// ktUnderlyingCallExpression recursively obtains the underlying call_expression node.
func ktUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "call_expression" {
		return node
	}
	if node.Type() == "parenthesized_expression" && node.NamedChildCount() > 0 {
		return ktUnderlyingCallExpression(node.NamedChild(0))
	}
	if node.Type() == "if_expression" {
		consequence := node.ChildByFieldName("consequence")
		if c := ktUnderlyingCallExpression(consequence); c != nil {
			return c
		}
		return ktUnderlyingCallExpression(node.ChildByFieldName("alternative"))
	}
	return nil
}

// kotlinCallTarget extracts the call target from call_expression.
func (w *ktFlowWalker) kotlinCallTarget(node *sitter.Node) basetypes.ToNode {
	if node == nil || node.Type() != "call_expression" {
		return basetypes.ToNode{}
	}
	fnExpr := node.NamedChild(0)
	if fnExpr == nil {
		return basetypes.ToNode{}
	}
	if fnExpr.Type() == "navigation_expression" {
		name := kotlinNavigationFieldName(fnExpr, w.src)
		if name == "" {
			return basetypes.ToNode{}
		}
		if receiver := kotlinNavigationReceiver(fnExpr); receiver != nil {
			if recvType := w.resolveKotlinExprType(receiver); recvType != "" {
				if w.em.Result != nil && w.em.Result.FileAnalysisIndex != nil {
					for _, candidate := range w.em.Result.FileAnalysisIndex.FunctionsNamed(name) {
						if candidate == nil || candidate.FilePath != w.filePath || candidate.Kind != basetypes.KindFunction {
							continue
						}
						candidateReceiver, _ := candidate.Meta[basetypes.MetaReceiver].(string)
						if candidateReceiver == recvType {
							return basetypes.ToNode{ID: candidate.ID, NodeKind: candidate.Kind, Name: candidate.Name, Language: basetypes.LanguageKotlin, IsResolved: true}
						}
					}
				}
				return basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: name, TypeName: recvType, Language: basetypes.LanguageKotlin, IsResolved: false}
			}
		}
		return basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: name, TypeName: "*", Language: basetypes.LanguageKotlin, IsResolved: false}
	}
	name := fnExpr.Content(w.src)
	if name == "" {
		return basetypes.ToNode{}
	}
	return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageKotlin, IsResolved: false}
}

// kotlinFunctionReferenceSources preserves callable references such as ::inc
// as function-valued sources for higher-order argument flow.
func (w *ktFlowWalker) kotlinFunctionReferenceSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	name := strings.TrimSpace(node.Content(w.src))
	name = strings.TrimPrefix(name, "::")
	if idx := strings.LastIndex(name, "::"); idx >= 0 {
		name = name[idx+2:]
	}
	if name == "" {
		return nil
	}
	if w.em.Result != nil && w.em.Result.FileAnalysisIndex != nil {
		candidates := w.em.Result.FileAnalysisIndex.FunctionsNamed(name)
		var local *basetypes.Node
		for _, candidate := range candidates {
			if candidate == nil || candidate.FilePath != w.filePath {
				continue
			}
			if local != nil {
				local = nil
				break
			}
			local = candidate
		}
		if local != nil {
			return []string{local.ID}
		}
	}
	return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       name,
		Language:   basetypes.LanguageKotlin,
		IsResolved: false,
	}, w.em.Context)}
}

// kotlinNavigationReceiver gets the receiver node of navigation_expression.
func kotlinNavigationReceiver(node *sitter.Node) *sitter.Node {
	if node == nil || node.Type() != "navigation_expression" {
		return nil
	}
	return node.NamedChild(0)
}

// kotlinNavigationFieldName gets the field name of navigation_expression.
func kotlinNavigationFieldName(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "navigation_expression" {
		return ""
	}
	for i := 1; i < int(node.NamedChildCount()); i++ {
		suffix := node.NamedChild(i)
		if suffix == nil || suffix.Type() != "navigation_suffix" {
			continue
		}
		for j := 0; j < int(suffix.NamedChildCount()); j++ {
			child := suffix.NamedChild(j)
			if child != nil && child.Type() == "simple_identifier" {
				return child.Content(src)
			}
		}
	}
	return ""
}

// kotlinFindValueArguments finds value_arguments in a call expression.
func kotlinFindValueArguments(node *sitter.Node) *sitter.Node {
	if node == nil || node.Type() != "call_expression" {
		return nil
	}
	callSuffix := kotlinFindChild(node, "call_suffix")
	if callSuffix != nil {
		return kotlinFindChild(callSuffix, "value_arguments")
	}
	return kotlinFindChild(node, "value_arguments")
}

// dedupeStrings removes empty and duplicate strings while preserving order.
func dedupeStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
