package forest

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/winezer0/parser/basetypes"
)

// TestParseNodeName tests the parseNodeName helper function.
func TestParseNodeName(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want string
	}{
		{"NODE:: format", basetypes.ToNode{
			FilePath:   "foo.rs",
			Name:       "add",
			NodeKind:   basetypes.KindFunction,
			StartLine:  10,
			StartCol:   0,
			PkgName:    "",
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}.ToNodeID(), "add"},
		{"empty string", "", ""},
		{"non-NODE format", "justaname", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseNodeName(tt.id)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestClassifyKind tests the classifyKind three-layer mapping logic: language-specific → suffix matching → wildcard keywords.
func TestClassifyKind(t *testing.T) {
	tests := []struct {
		name, language, typeName string
		want                     basetypes.NodeKind
	}{
		{"erlang fun_decl", "erlang", "fun_decl", basetypes.KindFunction},
		{"haskell function", "haskell", "function", basetypes.KindFunction},
		{"haskell data_type", "haskell", "data_type", basetypes.KindType},
		{"haskell class", "haskell", "class", basetypes.KindInterface},
		{"crystal class_def", "crystal", "class_def", basetypes.KindType},
		{"crystal method_def", "crystal", "method_def", basetypes.KindMethod},
		{"crystal type_declaration suppressed", "crystal", "type_declaration", ""},
		{"solidity contract_declaration", "solidity", "contract_declaration", basetypes.KindType},
		{"fortran function", "fortran", "function", basetypes.KindFunction},
		{"objc class_interface", "objc", "class_interface", basetypes.KindType},
		{"method_definition suffix", "", "method_definition", basetypes.KindMethod},
		{"function_definition suffix", "", "function_definition", basetypes.KindFunction},
		{"class_definition suffix", "", "class_definition", basetypes.KindType},
		{"interface_declaration suffix", "", "interface_declaration", basetypes.KindInterface},
		{"trait_definition suffix", "", "trait_definition", basetypes.KindInterface},
		{"struct_definition suffix", "", "struct_definition", basetypes.KindType},
		{"module_definition suffix", "", "module_definition", basetypes.KindPackage},
		{"variable_declaration suffix", "", "variable_declaration", basetypes.KindVariable},
		{"field_declaration suffix", "", "field_declaration", basetypes.KindField},
		{"fn_item wildcard", "", "fn_item", basetypes.KindFunction},
		{"contract wildcard", "", "contract", basetypes.KindType},
		{"import_statement wildcard", "", "import_statement", basetypes.KindImport},
		{"const_item wildcard", "", "const_item", basetypes.KindConstant},
		{"empty typeName", "", "", ""},
		{"unknown type", "", "some_unknown_node_type", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyKind(tt.language, tt.typeName)
			assert.Equal(t, tt.want, got, "classifyKind(%q, %q)", tt.language, tt.typeName)
		})
	}
}

func TestContainsAnyWord(t *testing.T) {
	assert.True(t, containsAnyWord("function_definition", "function"))
	assert.True(t, containsAnyWord("import_statement", "import", "include", "use_"))
	assert.False(t, containsAnyWord("struct_declaration", "function"))
	assert.False(t, containsAnyWord("", "anything"))
}

func TestContainerKindHelpers(t *testing.T) {
	assert.True(t, isContainerKindWalker(basetypes.KindType))
	assert.True(t, isContainerKindWalker(basetypes.KindInterface))
	assert.True(t, isContainerKindWalker(basetypes.KindPackage))
	assert.False(t, isContainerKindWalker(basetypes.KindFunction))
	assert.False(t, isContainerKindWalker(basetypes.KindMethod))

	assert.True(t, isMemberKindWalker(basetypes.KindMethod))
	assert.True(t, isMemberKindWalker(basetypes.KindField))
	assert.False(t, isMemberKindWalker(basetypes.KindFunction))
	assert.False(t, isMemberKindWalker(basetypes.KindVariable))
}

func TestIsCallLikeNode(t *testing.T) {
	assert.True(t, isCallLikeNode("call_expression"))
	assert.True(t, isCallLikeNode("method_invocation"))
	assert.True(t, isCallLikeNode("function_call"))
	assert.True(t, isCallLikeNode("emit_statement"))
	assert.True(t, isCallLikeNode("apply"))
	assert.True(t, isCallLikeNode("application"))
	assert.False(t, isCallLikeNode("function_definition"))
	assert.False(t, isCallLikeNode("class_declaration"))
	assert.False(t, isCallLikeNode(""))
}

func TestIsFuncKindWalker(t *testing.T) {
	assert.True(t, isFuncKindWalker(basetypes.KindFunction))
	assert.True(t, isFuncKindWalker(basetypes.KindMethod))
	assert.False(t, isFuncKindWalker(basetypes.KindType))
	assert.False(t, isFuncKindWalker(basetypes.KindFile))
	assert.False(t, isFuncKindWalker(basetypes.KindVariable))
	assert.False(t, isFuncKindWalker(basetypes.KindField))
}
