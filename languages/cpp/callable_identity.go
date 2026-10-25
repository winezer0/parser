package cpp

import (
	"encoding/json"
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// stampCppCallableIdentity records a conservative redeclaration shape without erasing type qualifiers.
func stampCppCallableIdentity(node *sitter.Node, src []byte, meta map[string]any) {
	meta[basetypes.MetaCPPDefinition] = node.ChildByFieldName("body") != nil
	if node.HasError() {
		return
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "template_declaration", "function_definition", "lambda_expression", "preproc_if":
			return
		case "preproc_ifdef":
			if !cppIdentityIncludeGuard(parent, src) {
				return
			}
		case "namespace_definition":
			if parent.ChildByFieldName("name") == nil {
				return
			}
		}
	}
	function, ret := cppIdentityReturn(node, src)
	if function == nil {
		return
	}
	params := function.ChildByFieldName("parameters")
	if params == nil || strings.Contains(params.Content(src), "...") {
		return
	}
	shape := []string{}
	nominal := &cppNominalIdentity{namespace: cppNamespaceAt(node, src), names: map[string]string{}}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if strings.ContainsAny(param.Content(src), "([]<") {
			return
		}
		if !cppIsValueParameter(param) || strings.TrimSpace(param.Content(src)) == "void" {
			continue
		}
		text := cppParameterTypeText(param, src)
		text, ok := nominal.typeIdentity(text)
		if !ok {
			return
		}
		shape = append(shape, cppIdentityTokens(text))
	}
	decl := params.Parent()
	if decl == nil {
		return
	}
	suffix := string(src[params.EndByte():decl.EndByte()])
	suffix = strings.ReplaceAll(strings.ReplaceAll(suffix, "override", ""), "final", "")
	for _, word := range strings.FieldsFunc(suffix, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if word != "const" && word != "volatile" {
			return
		}
	}
	ret, ok := nominal.typeIdentity(ret)
	if !ok || !nominal.validate(node, src, meta) {
		return
	}
	shape = append(shape, cppIdentityTokens(suffix), cppIdentityTokens(ret))
	encoded, err := json.Marshal(shape)
	if err == nil {
		meta[basetypes.MetaCPPCallableIdentity] = string(encoded)
	}
}

// cppIdentityIncludeGuard permits only a file-level ifndef immediately defining its own empty guard.
func cppIdentityIncludeGuard(node *sitter.Node, src []byte) bool {
	if node.Parent() == nil || node.Parent().Type() != "translation_unit" || node.ChildByFieldName("alternative") != nil {
		return false
	}
	name := node.ChildByFieldName("name")
	if name == nil || !strings.HasPrefix(strings.TrimSpace(node.Content(src)), "#ifndef") {
		return false
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.StartByte() <= name.StartByte() || child.Type() == "comment" {
			continue
		}
		if child.Type() != "preproc_def" {
			return false
		}
		guard := child.ChildByFieldName("name")
		return guard != nil && guard.Content(src) == name.Content(src) && child.ChildByFieldName("value") == nil
	}
	return false
}

// cppBuiltinIdentityType limits equivalence to builtin types whose spelling has no alias lookup ambiguity.
func cppBuiltinIdentityType(text string) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	for _, r := range text {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsSpace(r) && r != '_' && r != '*' && r != '&' {
			return false
		}
	}
	for _, word := range strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || r == '*' || r == '&' }) {
		switch word {
		case "void", "bool", "char", "wchar_t", "char8_t", "char16_t", "char32_t", "short", "int", "long", "signed", "unsigned", "float", "double", "const", "volatile":
		default:
			return false
		}
	}
	return true
}

// cppIdentityTokens ignores whitespace only and preserves token boundaries and indirection.
func cppIdentityTokens(text string) string {
	text = strings.ReplaceAll(text, "*", " * ")
	text = strings.ReplaceAll(text, "&", " & ")
	return strings.Join(strings.Fields(text), " ")
}
