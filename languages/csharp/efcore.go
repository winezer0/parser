package csharp

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CSharpHandler) emitEFCoreEdges(root *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	var index *basetypes.SyntaxFacts
	if result != nil && result.FileFactIndex != nil && result.FileFactIndex.SyntaxFacts() != nil {
		index = result.FileFactIndex.SyntaxFacts()
	}
	h.emitEFCoreEdgesWithIndex(index, src, filePath, result)
}

// emitEFCoreEdgesWithIndex emits EF Core facts from a shared syntax index.
func (h *CSharpHandler) emitEFCoreEdgesWithIndex(index *basetypes.SyntaxFacts, src []byte, filePath string, result *basetypes.ExtractionResult) {
	hasEFCore := false
	for _, n := range index.Nodes("using_directive") {
		if strings.Contains(n.Content(src), "Microsoft.EntityFrameworkCore") {
			hasEFCore = true
		}
	}
	if !hasEFCore {
		return
	}

	dbContextNames := findDbContextClassesFromIndex(index, src)

	for _, n := range index.Nodes("class_declaration") {
		className := extractCSharpClassName(n, src)
		if className == "" {
			continue
		}
		if isDbContextClass(n, src) {
			h.markDbContext(n, className, filePath, result)
			h.emitDbSetProperties(n, src, filePath, className, result)
		}
		if isEntityModel(n, src, dbContextNames) {
			h.markEntityModel(n, className, filePath, result)
		}
	}
}

// findDbContextClassesFromIndex returns DbContext class names from indexed class nodes.
func findDbContextClassesFromIndex(index *basetypes.SyntaxFacts, src []byte) map[string]bool {
	names := make(map[string]bool)
	for _, n := range index.Nodes("class_declaration") {
		if !isDbContextClass(n, src) {
			continue
		}
		if name := extractCSharpClassName(n, src); name != "" {
			names[name] = true
		}
	}
	return names
}

func findDbContextClasses(root *sitter.Node, src []byte) map[string]bool {
	names := make(map[string]bool)
	inspectCSharpNode(root, src, func(n *sitter.Node, _ []byte) {
		if n.Type() == "class_declaration" && isDbContextClass(n, src) {
			name := extractCSharpClassName(n, src)
			if name != "" {
				names[name] = true
			}
		}
	})
	return names
}

func isDbContextClass(classNode *sitter.Node, src []byte) bool {
	baseList := findBaseList(classNode)
	if baseList == nil {
		return false
	}
	for i := 0; i < int(baseList.NamedChildCount()); i++ {
		child := baseList.NamedChild(i)
		if child == nil {
			continue
		}
		name := child.Content(src)
		if name == "DbContext" || strings.HasSuffix(name, ".DbContext") {
			return true
		}
	}
	return false
}

func findBaseList(node *sitter.Node) *sitter.Node {
	baseList := node.ChildByFieldName("base_list")
	if baseList == nil {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child != nil && child.Type() == "base_list" {
				baseList = child
				break
			}
		}
	}
	return baseList
}

func (h *CSharpHandler) markDbContext(classNode *sitter.Node, className string, filePath string, result *basetypes.ExtractionResult) {
	for _, n := range result.Nodes {
		if n.Name == className && n.Kind == basetypes.KindType {
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaEFCoreDbContext] = true
			break
		}
	}
}

func (h *CSharpHandler) emitDbSetProperties(classNode *sitter.Node, src []byte, filePath string, className string, result *basetypes.ExtractionResult) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguageCSharp, result)
	var body *sitter.Node
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		c := classNode.NamedChild(i)
		if c != nil && c.Type() == "declaration_list" {
			body = c
			break
		}
	}
	if body == nil {
		return
	}

	for i := 0; i < int(body.NamedChildCount()); i++ {
		member := body.NamedChild(i)
		if member == nil {
			continue
		}
		if member.Type() != "property_declaration" {
			continue
		}
		propName := extractCSharpMethodName(member, src)
		if propName == "" {
			continue
		}
		typeNode := member.ChildByFieldName("type")
		if typeNode == nil {
			continue
		}
		typeText := typeNode.Content(src)
		if !strings.HasPrefix(typeText, "DbSet<") && !strings.Contains(typeText, "DbSet") {
			continue
		}
		entityType := extractDbSetEntityType(typeText)
		if entityType == "" {
			continue
		}

		for _, n := range result.Nodes {
			if n.Name == className && n.Kind == basetypes.KindType {
				line := int(member.StartPoint().Row) + 1
				meta := map[string]any{basetypes.MetaEntityType: entityType, basetypes.MetaDbContext: className}
				toNode := basetypes.ToNode{Name: entityType, Language: basetypes.LanguageCSharp, NodeKind: basetypes.KindType, IsResolved: false}
				edge := em.Edge(tsemitter.EdgeSpec{From: n.ID, To: toNode, Kind: basetypes.EdgeConsumes, Line: line, Vias: []string{basetypes.ViaEFCoreDbSet}, Meta: meta})
				result.AddEdge(edge)
				break
			}
		}
	}
}

func extractDbSetEntityType(typeText string) string {
	start := strings.Index(typeText, "<")
	if start < 0 {
		return ""
	}
	end := strings.LastIndex(typeText, ">")
	if end < 0 || end <= start {
		return ""
	}
	return strings.TrimSpace(typeText[start+1 : end])
}

func isEntityModel(classNode *sitter.Node, src []byte, dbContextNames map[string]bool) bool {
	if isDbContextClass(classNode, src) {
		return false
	}
	for i := 0; i < int(classNode.ChildCount()); i++ {
		c := classNode.Child(i)
		if c == nil || c.Type() != "attribute_list" {
			continue
		}
		for j := 0; j < int(c.ChildCount()); j++ {
			a := c.Child(j)
			if a == nil || a.Type() != "attribute" {
				continue
			}
			name := extractCSharpAttrName(a, src)
			if name == "Table" || name == "Key" || name == "Column" || name == "Entity" {
				return true
			}
		}
	}
	return false
}

func (h *CSharpHandler) markEntityModel(classNode *sitter.Node, className string, filePath string, result *basetypes.ExtractionResult) {
	for _, n := range result.Nodes {
		if n.Name == className && n.Kind == basetypes.KindType {
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaEFCoreEntity] = true
			break
		}
	}
}
