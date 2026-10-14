package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func goStructFieldList(structNode *sitter.Node) *sitter.Node {
	for i := 0; i < int(structNode.ChildCount()); i++ {
		c := structNode.Child(i)
		if c != nil && c.Type() == "field_declaration_list" {
			return c
		}
	}
	return nil
}

func structFieldHasGormTag(decl *sitter.Node, src []byte) bool {
	if decl == nil {
		return false
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		c := decl.NamedChild(i)
		if c != nil && c.Type() == "field_declaration" {
			return structFieldHasGormTag(c, src)
		}
		if c != nil && (c.Type() == "raw_string_literal" || c.Type() == "interpreted_string_literal") {
			tag := c.Content(src)
			if strings.Contains(tag, "gorm:") {
				return true
			}
		}
	}
	return false
}

func structFieldEmbedsGormModel(decl *sitter.Node, src []byte) bool {
	if decl == nil {
		return false
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		c := decl.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() == "field_declaration" {
			if structFieldEmbedsGormModel(c, src) {
				return true
			}
		}
		if c.Type() == "qualified_type" || c.Type() == "type_identifier" {
			text := c.Content(src)
			if text == "gorm.Model" || text == "Model" {
				return true
			}
		}
	}
	return false
}

func defaultGormTableName(structName string) string {
	s := camelToSnake(structName)
	return pluralize(s)
}

func camelToSnake(s string) string {
	if len(s) == 0 {
		return s
	}
	var result []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isUpper(rune(c)) {
			if i > 0 {
				prevIsUpper := isUpper(rune(s[i-1]))
				nextIsLower := i+1 < len(s) && !isUpper(rune(s[i+1]))
				if !prevIsUpper || nextIsLower {
					result = append(result, '_')
				}
			}
			result = append(result, byte(ormToLower(rune(c))))
		} else {
			result = append(result, c)
		}
	}
	return string(result)
}

func pluralize(word string) string {
	if len(word) == 0 {
		return word
	}
	last := word[len(word)-1]
	prev := byte(0)
	if len(word) >= 2 {
		prev = word[len(word)-2]
	}
	switch {
	case last == 's' || last == 'x' || last == 'z' || (last == 'h' && (prev == 'c' || prev == 's')):
		return word + "es"
	case last == 'y' && !isVowelByte(prev):
		return word[:len(word)-1] + "ies"
	case last == 'f':
		return word[:len(word)-1] + "ves"
	case last == 'e' && prev == 'f':
		return word[:len(word)-2] + "ves"
	default:
		return word + "s"
	}
}

func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }

func ormToLower(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + 32
	}
	return r
}

func isVowelByte(b byte) bool {
	switch b {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return true
	}
	return false
}

func ormTableNodeID(tableName string, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(
		basetypes.ToNode{NodeKind: basetypes.KindTable, Name: tableName, PkgName: "orm", IsResolved: true},
	)
}

func ormTableNodeAlreadyEmitted(result *basetypes.ExtractionResult, id string) bool {
	for _, n := range result.Nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}

func (h *GoHandler) rewireORMTableNameOverrides(root *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	result := em.Result
	overrides := collectGoTableNameOverrides(root, src)
	if len(overrides) == 0 {
		return
	}
	modelNamesByTableID := goORMModelNamesByTableID(result)
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindTable {
			continue
		}
		if override, ok := overrides[modelNamesByTableID[n.ID]]; ok {
			oldID := n.ID
			newID := ormTableNodeID(override, em)
			n.ID = newID
			n.Name = override
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaTableName] = override
			n.Meta[basetypes.MetaDerivation] = "override"
			for _, e := range result.Edges {
				if e.To == oldID {
					e.To = newID
					if e.Kind == basetypes.EdgeModelsTable {
						if e.Meta == nil {
							e.Meta = map[string]any{}
						}
						e.Meta[basetypes.MetaTableName] = override
						e.Meta[basetypes.MetaDerivation] = "override"
					}
				}
			}
		}
	}
}

// goORMModelNamesByTableID maps emitted ORM table IDs to their model type names.
func goORMModelNamesByTableID(result *basetypes.ExtractionResult) map[string]string {
	if result == nil {
		return nil
	}
	namesByNodeID := make(map[string]string, len(result.Nodes))
	for _, node := range result.Nodes {
		if node != nil {
			namesByNodeID[node.ID] = node.Name
		}
	}
	modelNamesByTableID := make(map[string]string)
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeModelsTable {
			continue
		}
		if modelName := namesByNodeID[edge.From]; modelName != "" {
			modelNamesByTableID[edge.To] = modelName
		}
	}
	return modelNamesByTableID
}

func collectGoTableNameOverrides(root *sitter.Node, src []byte) map[string]string {
	overrides := make(map[string]string)
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "method_declaration" {
			if nameNode := n.ChildByFieldName("name"); nameNode != nil {
				if nameNode.Content(src) != "TableName" {
					return
				}
				receiverType := receiverTypeFromMethodNode(n, src)
				if receiverType == "" {
					return
				}
				body := n.ChildByFieldName("body")
				if body == nil {
					return
				}
				tableName := firstStringReturnLiteral(body, src)
				if tableName != "" {
					overrides[receiverType] = tableName
				}
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(root)
	return overrides
}

func receiverTypeFromMethodNode(n *sitter.Node, src []byte) string {
	recv := n.ChildByFieldName(basetypes.MetaReceiver) // TODO: This is a tree-sitter fixed field name; do not replace it
	if recv == nil {
		return ""
	}
	var findType func(*sitter.Node) string
	findType = func(node *sitter.Node) string {
		if node == nil {
			return ""
		}
		t := node.Type()
		if t == "type_identifier" || t == "qualified_type" {
			return node.Content(src)
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if r := findType(node.NamedChild(i)); r != "" {
				return r
			}
		}
		return ""
	}
	if receiverType := findType(recv); receiverType != "" {
		return receiverType
	}
	for i := 0; i < int(recv.NamedChildCount()); i++ {
		child := recv.NamedChild(i)
		if child != nil && child.Type() == "identifier" {
			return child.Content(src)
		}
	}
	return ""
}

func firstStringReturnLiteral(body *sitter.Node, src []byte) string {
	value := ""
	returns := 0
	valid := true
	walkAST(body, func(n *sitter.Node) bool {
		if n != body && n.Type() == "func_literal" {
			return false
		}
		if !valid {
			return false
		}
		if n.Type() != "return_statement" {
			return true
		}
		returns++
		var literal string
		for i := 0; i < int(n.NamedChildCount()); i++ {
			child := n.NamedChild(i)
			if child == nil {
				continue
			}
			if child.Type() == "expression_list" {
				if child.NamedChildCount() != 1 {
					valid = false
					return false
				}
				child = child.NamedChild(0)
			}
			if child != nil && (child.Type() == "interpreted_string_literal" || child.Type() == "raw_string_literal") {
				literal = stripGoStringQuotes(child.Content(src))
			}
			break
		}
		if literal == "" || (value != "" && value != literal) {
			valid = false
			return false
		}
		value = literal
		return true
	})
	if !valid || returns == 0 {
		return ""
	}
	return value
}

func stripGoStringQuotes(s string) string {
	if len(s) >= 2 {
		if s[0] == '"' && s[len(s)-1] == '"' {
			return s[1 : len(s)-1]
		}
		if s[0] == '`' && s[len(s)-1] == '`' {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func firstFilePath(result *basetypes.ExtractionResult) string {
	for _, n := range result.Nodes {
		if n.FilePath != "" {
			return n.FilePath
		}
	}
	return ""
}

func walkAST(n *sitter.Node, visit func(*sitter.Node) bool) {
	if n == nil {
		return
	}
	if !visit(n) {
		return
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		walkAST(n.NamedChild(i), visit)
	}
}
