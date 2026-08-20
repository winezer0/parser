package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type rustMethodIndex map[string]string

func normalizeRustTypeName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	for strings.HasPrefix(s, "&") {
		s = strings.TrimSpace(strings.TrimPrefix(s, "&"))
	}
	for {
		switch {
		case strings.HasPrefix(s, "mut "):
			s = strings.TrimSpace(strings.TrimPrefix(s, "mut "))
		case strings.HasPrefix(s, "dyn "):
			s = strings.TrimSpace(strings.TrimPrefix(s, "dyn "))
		case strings.HasPrefix(s, "impl "):
			s = strings.TrimSpace(strings.TrimPrefix(s, "impl "))
		default:
			goto normalizedPrefix
		}
	}

normalizedPrefix:
	if i := strings.Index(s, " where "); i >= 0 {
		s = s[:i]
	}
	if i := strings.Index(s, "="); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

func resolveRustTypeForMembers(typeName string) string {
	normalized := normalizeRustTypeName(typeName)
	if normalized == "" {
		return ""
	}
	if inner := unwrapRustSingleTypeArg(normalized); inner != "" {
		return inner
	}
	return stripRustGenericArgs(normalized)
}

func unwrapRustSingleTypeArg(typeName string) string {
	base, args := splitRustGeneric(typeName)
	if base == "" || len(args) != 1 {
		return ""
	}
	switch base {
	case "Option", "Box", "Rc", "Arc", "Vec", "Cell", "RefCell", "Mutex", "RwLock":
		return resolveRustTypeForMembers(args[0])
	default:
		return ""
	}
}

func stripRustGenericArgs(typeName string) string {
	base, _ := splitRustGeneric(typeName)
	if base != "" {
		return base
	}
	return strings.TrimSpace(typeName)
}

func splitRustGeneric(typeName string) (string, []string) {
	typeName = strings.TrimSpace(typeName)
	start := strings.Index(typeName, "<")
	if start < 0 || !strings.HasSuffix(typeName, ">") {
		return typeName, nil
	}
	base := strings.TrimSpace(typeName[:start])
	inner := strings.TrimSpace(typeName[start+1 : len(typeName)-1])
	if inner == "" {
		return base, nil
	}
	args := splitRustTopLevelArgs(inner)
	return base, args
}

func splitRustTopLevelArgs(raw string) []string {
	var args []string
	depth := 0
	start := 0
	for i, r := range raw {
		switch r {
		case '<', '(', '[', '{':
			depth++
		case '>', ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				args = append(args, strings.TrimSpace(raw[start:i]))
				start = i + 1
			}
		}
	}
	args = append(args, strings.TrimSpace(raw[start:]))
	return compactRustArgs(args)
}

func compactRustArgs(args []string) []string {
	result := make([]string, 0, len(args))
	for _, arg := range args {
		arg = strings.TrimSpace(arg)
		if arg != "" {
			result = append(result, arg)
		}
	}
	return result
}

func rustFindImplBody(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "declaration_list" {
			return child
		}
	}
	return nil
}

func (h *RustHandler) buildRustFuncRanges(result *basetypes.ExtractionResult) *basetypes.FuncRangeIndex {
	return basetypes.BuildFuncRangeIndex(result)
}

func findEnclosingRustFunc(ranges *basetypes.FuncRangeIndex, line int) string {
	if ranges == nil {
		return ""
	}
	return ranges.FindEnclosingFunc(line)
}

func splitRustPathReceiverAndMethod(path string) (string, string) {
	path = normalizeRustTypeName(path)
	if path == "" {
		return "", ""
	}
	idx := strings.LastIndex(path, "::")
	if idx < 0 {
		return "", path
	}
	receiver := strings.TrimSpace(path[:idx])
	method := strings.TrimSpace(path[idx+2:])
	if receiver == "" || method == "" {
		return "", ""
	}
	return receiver, method
}

func (h *RustHandler) buildRustMethodIndex(result *basetypes.ExtractionResult) rustMethodIndex {
	index := make(rustMethodIndex)
	nodes := result.Nodes
	if result != nil && result.FileAnalysisIndex != nil {
		nodes = result.FileAnalysisIndex.FunctionNodes
	}
	for _, node := range nodes {
		if node == nil {
			continue
		}
		if node.Kind != basetypes.KindMethod {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" || node.Name == "" {
			continue
		}
		key := receiver + "::" + node.Name
		if existing, ok := index[key]; ok && existing != node.ID {
			// Ambiguous: two methods with same receiver and name -> clear.
			index[key] = ""
			continue
		}
		index[key] = node.ID
	}
	return index
}

func findRustMethodNodeID(index rustMethodIndex, receiverType string, methodName string) string {
	return index[receiverType+"::"+methodName]
}

func resolveRustTypeAlias(raw string, aliases rustAliasMap) string {
	name := normalizeRustTypeName(raw)
	if name == "" {
		return ""
	}
	if aliases != nil {
		if resolved := aliases[name]; resolved != "" {
			return resolved
		}
		if idx := strings.LastIndex(name, "::"); idx >= 0 {
			prefix := name[:idx]
			suffix := name[idx:]
			if resolved := aliases[prefix]; resolved != "" {
				return resolved + suffix
			}
		}
	}
	return name
}

func rustArgCountByName(result *basetypes.ExtractionResult, name string) *basetypes.ArityRange {
	if result == nil {
		return nil
	}
	nodes := result.Nodes
	if result.FileAnalysisIndex != nil {
		nodes = result.FileAnalysisIndex.FunctionsNamed(name)
	}
	for _, node := range nodes {
		if node == nil {
			continue
		}
		if node.Name == name && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) {
			return node.ArgCount
		}
	}
	return nil
}

func rustMethodArgCount(result *basetypes.ExtractionResult, id string) *basetypes.ArityRange {
	if result == nil {
		return nil
	}
	if result.FileAnalysisIndex != nil {
		if node := result.FileAnalysisIndex.Node(id); node != nil {
			return node.ArgCount
		}
		return nil
	}
	for _, node := range result.Nodes {
		if node != nil && node.ID == id {
			return node.ArgCount
		}
	}
	return nil
}

// findTypeNodeInAST Finds struct/trait/enum definition nodes from the syntax tree root by path.
// Path format: simple name "User" or qualified path "crate::model::User".
// Returns node pointer, start line (0-based), start column (0-based), node kind (KindType/KindInterface).
// Only drills down by mod for qualified paths; otherwise searches at root level,
// avoiding false positives from short name fallback (same name in different scopes within the same file).
func findTypeNodeInAST(root *sitter.Node, path string, src []byte) (*sitter.Node, int, int, basetypes.NodeKind) {
	if root == nil || path == "" {
		return nil, 0, 0, ""
	}
	segments := strings.Split(path, "::")
	start := 0
	if len(segments) > 1 && segments[0] == "crate" {
		start = 1
	}
	// Only simple name (no ::) or only one segment after skipping crate -> search directly at root level
	if len(segments)-start <= 1 {
		name := segments[len(segments)-1]
		return findTypeDefInNode(root, name, src)
	}
	// Qualified path: drill down by mod level
	current := root
	for i := start; i < len(segments)-1; i++ {
		current = findModBody(current, segments[i], src)
		if current == nil {
			return nil, 0, 0, ""
		}
	}
	name := segments[len(segments)-1]
	return findTypeDefInNode(current, name, src)
}

// findModBody Finds a mod_item with the specified name under parent, returns its body child node.
func findModBody(parent *sitter.Node, name string, src []byte) *sitter.Node {
	for i := 0; i < int(parent.NamedChildCount()); i++ {
		child := parent.NamedChild(i)
		if child == nil || child.Type() != "mod_item" {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode != nil && nameNode.Content(src) == name {
			return child.ChildByFieldName("body")
		}
	}
	return nil
}

// findTypeDefInNode Finds a struct/trait/enum definition node with the specified name under parent.
func findTypeDefInNode(parent *sitter.Node, name string, src []byte) (*sitter.Node, int, int, basetypes.NodeKind) {
	for i := 0; i < int(parent.NamedChildCount()); i++ {
		child := parent.NamedChild(i)
		if child == nil {
			continue
		}
		var nameNode *sitter.Node
		var kind basetypes.NodeKind
		switch child.Type() {
		case "struct_item", "enum_item":
			nameNode = child.ChildByFieldName("name")
			kind = basetypes.KindType
		case "trait_item":
			nameNode = child.ChildByFieldName("name")
			kind = basetypes.KindInterface
		default:
			continue
		}
		if nameNode != nil && nameNode.Content(src) == name {
			return child, int(child.StartPoint().Row), int(child.StartPoint().Column), kind
		}
	}
	return nil, 0, 0, ""
}

// findRustTypeOwnerID Joint lookup for type nodes: prefers emitted nodes, falls back to AST search or creates unresolved target.
func findRustTypeOwnerID(em *tsemitter.NodeEmitter, root *sitter.Node, typeName string, src []byte) basetypes.ToNode {
	// 1. Prefer lookup from emitted nodes (exact ID, avoids construction mismatch)
	if typeID := em.FindNodeID(basetypes.KindType, typeName); typeID != "" {
		return basetypes.ToNode{ID: typeID, IsResolved: true}
	}
	if typeID := em.FindNodeID(basetypes.KindInterface, typeName); typeID != "" {
		return basetypes.ToNode{ID: typeID, IsResolved: true}
	}
	// 2. Fallback: AST search for exact position
	if root != nil && typeName != "" {
		if _, line, col, kind := findTypeNodeInAST(root, typeName, src); kind != "" {
			shortName := typeName
			if idx := strings.LastIndex(typeName, "::"); idx >= 0 {
				shortName = typeName[idx+2:]
			}
			return basetypes.ToNode{
				ID: basetypes.ToNodeIDWithContext(basetypes.ToNode{
					FilePath:   em.FilePath,
					Name:       shortName,
					NodeKind:   kind,
					StartLine:  line + 1,
					StartCol:   col,
					PkgName:    em.PkgName,
					IsResolved: true,
				}, em.Context),
				Name:       shortName,
				NodeKind:   kind,
				FilePath:   em.FilePath,
				StartLine:  line + 1,
				StartCol:   col,
				IsResolved: true,
			}
		}
	}
	// 3. Final fallback: create unresolved target
	return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: typeName, IsResolved: false}
}
