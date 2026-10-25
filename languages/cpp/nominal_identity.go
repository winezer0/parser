package cpp

import (
	"sort"
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppNominalIdentity limits named signature types to unambiguous namespace class spellings.
type cppNominalIdentity struct {
	namespace string
	names     map[string]string
	classes   map[string]*sitter.Node
}

// cppIdentityReturn preserves return qualifiers and simple pointer/reference declarators.
func cppIdentityReturn(node *sitter.Node, src []byte) (*sitter.Node, string) {
	outer := node.ChildByFieldName("declarator")
	function := outer
	for function != nil && (function.Type() == "pointer_declarator" || function.Type() == "reference_declarator") {
		next := function.ChildByFieldName("declarator")
		if next == nil && function.NamedChildCount() > 0 {
			next = function.NamedChild(int(function.NamedChildCount()) - 1)
		}
		function = next
	}
	if function == nil || function.Type() != "function_declarator" {
		return nil, ""
	}
	name := function.ChildByFieldName("declarator")
	if name == nil || (name.Type() != "identifier" && name.Type() != "field_identifier" && name.Type() != "qualified_identifier") {
		return nil, ""
	}
	var qualifiers []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if child := node.NamedChild(i); child.Type() == "type_qualifier" {
			qualifiers = append(qualifiers, child.Content(src))
		}
	}
	ret := strings.Join(append(qualifiers, cppReturnType(node, src)), " ")
	if outer != function {
		ret += " " + string(src[outer.StartByte():function.StartByte()])
	}
	return function, strings.TrimSpace(ret)
}

// typeIdentity preserves builtin tokens or qualifies a single simple nominal type.
func (n *cppNominalIdentity) typeIdentity(text string) (string, bool) {
	if cppBuiltinIdentityType(text) {
		return text, true
	}
	tokens := strings.Fields(cppIdentityTokens(text))
	name := ""
	for _, token := range tokens {
		if token == "const" || token == "volatile" || token == "*" || token == "&" {
			continue
		}
		if name != "" || !cppNominalIdentifier(token) {
			return "", false
		}
		name = token
	}
	if name == "" {
		return "", false
	}
	qualified := name
	if n.namespace != "" {
		qualified = n.namespace + "::" + name
	}
	n.names[name] = qualified
	for i, token := range tokens {
		if token == name {
			tokens[i] = qualified
		}
	}
	return strings.Join(tokens, " "), true
}

// cppNominalIdentifier rejects qualified, dependent, composite and expression spellings.
func cppNominalIdentifier(text string) bool {
	for i, r := range text {
		if r != '_' && !unicode.IsLetter(r) && (i == 0 || !unicode.IsDigit(r)) {
			return false
		}
	}
	return text != "" && !cppBuiltinIdentityType(text)
}

// validate rejects aliases and shadows, recording local nominal declaration evidence separately.
func (n *cppNominalIdentity) validate(node *sitter.Node, src []byte, meta map[string]any) bool {
	if len(n.names) == 0 {
		return true
	}
	root := node
	for root.Parent() != nil {
		root = root.Parent()
	}
	proven := map[string]bool{}
	n.classes = map[string]*sitter.Node{}
	if !n.inspect(root, src, proven) {
		return false
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "class_specifier" || parent.Type() == "struct_specifier" {
			if !n.basesKnown(parent, src, map[string]bool{}) {
				return false
			}
		}
	}
	names := make([]string, 0, len(n.names))
	for _, qualified := range n.names {
		names = append(names, qualified)
	}
	sort.Strings(names)
	meta[basetypes.MetaCPPNominalTypes] = names
	meta[basetypes.MetaCPPNominalTypesProven] = len(proven) == len(n.names)
	return true
}

// inspect conservatively refuses file-local aliases, using directives and conflicting type declarations.
func (n *cppNominalIdentity) inspect(node *sitter.Node, src []byte, proven map[string]bool) bool {
	if (node.Type() == "class_specifier" || node.Type() == "struct_specifier") && node.ChildByFieldName("body") != nil && cppNamespaceClass(node, src) {
		n.classes[cppSourcePath(node, src)] = node
	}
	switch node.Type() {
	case "alias_declaration", "type_definition", "using_declaration", "namespace_alias_definition":
		return false
	case "class_specifier", "struct_specifier", "union_specifier", "enum_specifier", "preproc_def", "preproc_function_def", "type_parameter_declaration":
		if name := node.ChildByFieldName("name"); name != nil && n.names[name.Content(src)] != "" {
			if !n.nominalDeclaration(node, src) {
				return false
			}
			proven[name.Content(src)] = true
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if !n.inspect(node.NamedChild(i), src, proven) {
			return false
		}
	}
	return true
}

// nominalDeclaration accepts only unconditional namespace classes, excluding nested and template names.
func (n *cppNominalIdentity) nominalDeclaration(node *sitter.Node, src []byte) bool {
	if node.Type() != "class_specifier" && node.Type() != "struct_specifier" {
		return false
	}
	name := node.ChildByFieldName("name").Content(src)
	if cppSourcePath(node, src) != n.names[name] {
		return false
	}
	return cppNamespaceClass(node, src)
}

// cppNamespaceClass excludes dependent, nested, anonymous and conditional class identities.
func cppNamespaceClass(node *sitter.Node, src []byte) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "class_specifier", "struct_specifier", "union_specifier", "template_declaration", "function_definition", "preproc_if", "preproc_else", "preproc_elif":
			return false
		case "preproc_ifdef":
			if !cppIdentityIncludeGuard(parent, src) {
				return false
			}
		case "namespace_definition":
			if parent.ChildByFieldName("name") == nil {
				return false
			}
		}
	}
	return true
}

// basesKnown refuses inherited aliases from bases whose complete syntax is unavailable locally.
func (n *cppNominalIdentity) basesKnown(node *sitter.Node, src []byte, seen map[string]bool) bool {
	path := cppSourcePath(node, src)
	if seen[path] {
		return false
	}
	seen[path] = true
	defer delete(seen, path)
	for i := 0; i < int(node.NamedChildCount()); i++ {
		clause := node.NamedChild(i)
		if clause.Type() != "base_class_clause" {
			continue
		}
		if strings.ContainsAny(clause.Content(src), "<>") || strings.Contains(clause.Content(src), "::") {
			return false
		}
		for _, name := range cppBaseTypeNames(clause, src) {
			qualified := name
			if n.namespace != "" {
				qualified = n.namespace + "::" + name
			}
			base := n.classes[qualified]
			if base == nil || !n.basesKnown(base, src, seen) {
				return false
			}
		}
	}
	return true
}
