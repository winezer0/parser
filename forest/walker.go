package forest

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractByWalker is the fallback parsing strategy when the grammar does not provide a tags.scm query script.
// Principle: recursively traverse all named nodes in the syntax tree and perform heuristic matching
// via node name prefix/suffix rules.
// Adapts to the Tree-sitter community naming convention:
// node names ending in _definition / _declaration / _specifier represent various code definition nodes.
//
// Design intent: uses simple, general-purpose logic to serve the large number of long-tail grammars
// that lack dedicated query scripts (~440 languages). Performs basic code-signature extraction without
// writing per-language query rules. If the heuristic gives poor results, upstream can supply a tags.scm
// script, or a custom per-language parser can be implemented in an internal subdirectory.
func (e *Extractor) extractByWalker(
	root *sitter.Node, src []byte, em *tsemitter.NodeEmitter,
) {
	var containerStack []string
	var funcStack []string

	var walk func(n *sitter.Node, parentType string)
	walk = func(n *sitter.Node, parentType string) {
		if n == nil {
			return
		}

		nodeType := n.Type()

		// First priority: call-expression detection (must run before classifyKind to prevent
		// method_invocation etc. from being misclassified as definitions)
		if isCallLikeNode(nodeType) {
			if callName := extractCallName(n, src); callName != "" {
				callerID := em.FileID
				if len(funcStack) > 0 {
					callerID = funcStack[len(funcStack)-1]
				}
				// Skip self-calls (recursion)
				if parseNodeName(callerID) != callName {
					em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callName, IsResolved: false}, Kind: basetypes.EdgeCalls, Line: int(n.StartPoint().Row) + 1}))
				}
			}
			// Do not return: continue recursing into children to capture nested calls
		} else if kind := classifyKind(e.language, nodeType); kind != "" {
			// Import nodes are handled uniformly by extractImports (executed inside Extract())
			if kind == basetypes.KindImport {
				return
			}

			// Haskell type constructor filter: //TODO code structure here is not elegant.
			// In tree-sitter-haskell, _qtype_function (type-level function application) and
			// function (function definition) share the node type name "function". When a
			// "function" node appears inside a signature (type signature), it represents a
			// type constructor (e.g. Int, Maybe), not a real function definition.
			// Skip these misidentified nodes to prevent type names from being incorrectly
			// classified as KindFunction.
			if e.language == "haskell" && kind == basetypes.KindFunction {
				if parentType == "signature" || strings.HasPrefix(parentType, "type_") {
					goto walkChildren
				}
			}

			if name := nodeName(n, src); name != "" {
				// Extract the node's value field (e.g. the right-side value after = in a dotenv assignment)
				var meta map[string]any
				if val := extractNodeField(n, "value", src); val != "" {
					meta = map[string]any{basetypes.MetaValue: val}
				} else if e.language == "dotenv" { //TODO code structure here is not elegant.
					// dotenv fallback: when tree-sitter-dotenv grammar has no field("value"),
					// directly extract the value after = from the node source KEY=VALUE
					if text := n.Content(src); len(text) > 0 {
						if idx := strings.IndexByte(text, '='); idx >= 0 && idx+1 < len(text) {
							meta = map[string]any{basetypes.MetaValue: strings.TrimSpace(text[idx+1:])}
						}
					}
				}

				// gotmpl template field reference handling: //TODO code structure here is not elegant.
				// {{.FieldName}} is a field reference, not a field definition. Skip emitting a
				// definition node and instead generate a references edge pointing to the existing
				// field declaration inside the define block.
				if e.language == "gotmpl" && kind == basetypes.KindField {
					em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, IsResolved: false}, Kind: basetypes.EdgeReferences, Line: int(n.StartPoint().Row) + 1}))
					goto walkChildren
				}

				id := e.emitWalkerNode(em, kind, name, n, meta)
				if id == "" {
					return
				}
				// Maintain function stack for attributing calls to the current function
				if isFuncKindWalker(kind) {
					funcStack = append(funcStack, id)
					defer func() { funcStack = funcStack[:len(funcStack)-1] }()
				}
				// Maintain container stack (class/struct/interface) for generating EdgeMemberOf membership edges
				if isContainerKindWalker(kind) {
					containerStack = append(containerStack, id)
					defer func() { containerStack = containerStack[:len(containerStack)-1] }()
				} else if len(containerStack) > 0 && isMemberKindWalker(kind) {
					em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: containerStack[len(containerStack)-1], IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: int(n.StartPoint().Row) + 1}))
				}
			}
		}

	walkChildren:
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i), nodeType)
		}
	}
	walk(root, "")
}

// extractNodeField extracts the text content of a named child node for the given field.
// Works with tree-sitter's field("xxx", ...) syntax definitions
// (e.g. dotenv's field("value", $.value) or field("name", $.identifier)).
// Returns an empty string when no matching field is found.
func extractNodeField(n *sitter.Node, fieldName string, src []byte) string {
	if child := n.ChildByFieldName(fieldName); child != nil {
		return strings.TrimSpace(child.Content(src))
	}
	return ""
}

// isCallLikeNode checks whether a node type is a call expression.
// Covers common call-node naming patterns across the Tree-sitter ecosystem.
// Must be checked before classifyKind to prevent method_invocation/function_call
// from being misclassified as definitions.
func isCallLikeNode(typeName string) bool {
	lower := strings.ToLower(typeName)
	switch {
	case strings.Contains(lower, "call_expression"),
		strings.Contains(lower, "method_invocation"),
		strings.Contains(lower, "function_call"),
		strings.Contains(lower, "emit_statement"):
		return true
	case lower == "apply" || lower == "application":
		return true
	}
	return false
}

// extractCallName extracts the called target name from a call-expression node.
// Prefers the function field (standard call_expression structure), falling back to
// the first named child node. For Solidity emit_statement, extracts the event name
// from the function field of the child call_expression.
func extractCallName(n *sitter.Node, src []byte) string {
	// Solidity emit_statement: extract function from child call_expression node
	if strings.Contains(strings.ToLower(n.Type()), "emit_statement") && n.NamedChildCount() > 0 {
		if callExpr := n.NamedChild(0); callExpr != nil {
			if fn := callExpr.ChildByFieldName("function"); fn != nil {
				return strings.TrimSpace(fn.Content(src))
			}
		}
	}
	if fn := n.ChildByFieldName("function"); fn != nil {
		return strings.TrimSpace(fn.Content(src))
	}
	if n.NamedChildCount() > 0 {
		if c := n.NamedChild(0); c != nil {
			return strings.TrimSpace(c.Content(src))
		}
	}
	return ""
}

// isContainerKindWalker checks whether a node type is a container that can hold members.
// Container types include: types (class/struct/enum/union), interfaces, and packages/modules.
func isContainerKindWalker(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindType || kind == basetypes.KindInterface || kind == basetypes.KindPackage
}

// isMemberKindWalker checks whether a node type is a member that can belong to a container.
// Member types include: methods and fields.
func isMemberKindWalker(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindMethod || kind == basetypes.KindField
}

// isFuncKindWalker checks whether a node type is a function/method definition.
// Used for function-call attribution tracking.
func isFuncKindWalker(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindFunction || kind == basetypes.KindMethod
}

// extractImportPathWalker extracts the import path from an import declaration node.
// Searches child nodes for a string literal or identifier to use as the path.
func extractImportPathWalker(n *sitter.Node, src []byte) string {
	for i := 0; i < int(n.NamedChildCount()); i++ {
		c := n.NamedChild(i)
		if c == nil {
			continue
		}
		typ := c.Type()
		if strings.Contains(typ, "string") ||
			strings.Contains(typ, "path") ||
			strings.Contains(typ, "module") ||
			strings.Contains(typ, "identifier") ||
			strings.Contains(typ, "name") {
			return strings.TrimSpace(c.Content(src))
		}
	}
	// Fallback: extract the path following import/use/include from the full node text.
	// Applicable when the import path is an anonymous node (e.g. Solidity string_literal).
	text := strings.TrimSpace(n.Content(src))
	for _, kw := range []string{"import", "use", "include"} {
		if idx := strings.Index(text, kw); idx >= 0 {
			after := strings.TrimSpace(text[idx+len(kw):])
			if after != "" {
				end := strings.IndexAny(after, " \n\r\t;")
				if end < 0 {
					end = len(after)
				}
				path := strings.Trim(strings.TrimSpace(after[:end]), "\";'")
				if path != "" {
					return path
				}
			}
		}
	}
	return ""
}

// emitImportEdgeWalker generates an import node along with its EdgeImports and EdgeContains edges.
func emitImportEdgeWalker(em *tsemitter.NodeEmitter, importPath string, n *sitter.Node) {
	startLine := int(n.StartPoint().Row) + 1
	endLine := int(n.EndPoint().Row) + 1

	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindImport, Name: importPath, StartLine: startLine, StartCol: 0, EndLine: endLine, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeImports, Line: startLine}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeContains, Line: startLine}))
}

// emitWalkerNode is a node-emission method adapted for syntax-tree traversal.
// Functionally equivalent to emitDefinition; the difference is that this method obtains
// position information directly from the native sitter.Node instead of a query-captured
// CapturedNode. Returns the generated node ID, or an empty string if the node was deduplicated.
func (e *Extractor) emitWalkerNode(
	em *tsemitter.NodeEmitter, kind basetypes.NodeKind, name string,
	n *sitter.Node, meta map[string]any,
) string {
	startLine := int(n.StartPoint().Row) + 1
	endLine := int(n.EndPoint().Row) + 1

	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}

	nodeAuto249 := em.Node(tsemitter.NodeSpec{Kind: kind, Name: name, StartLine: startLine, StartCol: 0, EndLine: endLine, EndCol: 0, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto249)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto249.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	return nodeAuto249.ID
}

// classifyKind maps a Tree-sitter native node type name to the system's standard
// graph.NodeKind. The mapping logic is processed in two priority layers:
//
//  1. Language-specific mapping (highest priority)
//     Implemented via languageKindMap[language][nodeType] for per-language adaptation,
//     specifically handling grammars with non-standard naming conventions:
//     e.g. Erlang uses fun_decl / function_clause, Haskell uses function / signature,
//     Crystal uses class_def / method_def, etc.
//     These special mappings are pre-analyzed and configured via the dump_kinds_test tool.
//
//  2. Generic suffix matching (fallback)
//     Targets the majority of long-treesitter grammars that follow the community naming
//     convention, matching standard suffixes like *_definition, *_declaration, *_specifier.
//
// Suffix matching order matters: **longer / more specific rules take priority**.
// For example, function_declaration is matched before the generic _declaration rule
// to prevent short rules from incorrectly intercepting longer ones.
