package declarations

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/java"
)

// declarationContext retains the production AST for a direct emission test.
func declarationContext(t *testing.T, source string) *Context {
	t.Helper()
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(java.GetLanguage()))
	src := []byte(source)
	tree, err := parser.ParseCtx(t.Context(), nil, src)
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	require.False(t, tree.RootNode().HasError())
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "Declaration.java", Language: basetypes.LanguageJava, Result: &basetypes.ExtractionResult{}})
	file := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFile, Name: "Declaration.java", OwnedByCurrentModule: true})
	em.FileID = em.Result.AddNode(file)
	return &Context{Source: src, Emitter: em, AnnotationSeen: map[string]bool{}, InterfaceMethods: map[string][]string{}, ImportsByName: map[string]string{}}
}

// TestDefinitionCallbackAndDeduplication preserves the class/framework handoff order.
func TestDefinitionCallbackAndDeduplication(t *testing.T) {
	ctx := declarationContext(t, "class Declaration {}")
	query := prequery.MustPreparedQuery(`(class_declaration name: (identifier) @class.name) @class.def`, java.GetLanguage())
	t.Cleanup(query.Close)
	var callbackIDs []string
	ctx.OnClass = func(node *tsitter.Node, id, name string) {
		require.Equal(t, "Declaration", name)
		require.Equal(t, "class_declaration", node.Type())
		require.Equal(t, id, ctx.Emitter.Result.Nodes[1].ID)
		callbackIDs = append(callbackIDs, id)
	}
	prequery.EachMatch(query, ctx.Emitter.Root, ctx.Source, func(match prequery.QueryResult) {
		require.True(t, ctx.EmitDefinition(match))
		require.True(t, ctx.EmitDefinition(match))
	})
	require.Equal(t, []string{ctx.Emitter.Result.Nodes[1].ID}, callbackIDs)
	require.False(t, ctx.EmitDefinition(prequery.QueryResult{}))
}

// TestVariableEmission exercises the public field/local boundary and field identity.
func TestVariableEmission(t *testing.T) {
	ctx := declarationContext(t, `class Declaration { String field; void use() { String local = ""; } }`)
	query := prequery.MustPreparedQuery(`
(field_declaration declarator: (variable_declarator name: (identifier) @fvar.name)) @fvar.def
(local_variable_declaration type: (_) @lvar.type declarator: (variable_declarator name: (identifier) @lvar.name)) @lvar.def`, java.GetLanguage())
	t.Cleanup(query.Close)
	prequery.EachMatch(query, ctx.Emitter.Root, ctx.Source, func(match prequery.QueryResult) {
		if match.Captures["fvar.def"] != nil {
			ctx.EmitField(match)
			ctx.EmitField(match)
			return
		}
		ctx.EmitLocalVariable(match)
	})
	var names []string
	for _, node := range ctx.Emitter.Result.Nodes[1:] {
		names = append(names, string(node.Kind)+":"+node.Name)
	}
	require.Equal(t, []string{string(basetypes.KindField) + ":field", string(basetypes.KindVariable) + ":local"}, names)
	ctx.EmitLocalVariable(prequery.QueryResult{Captures: map[string]*prequery.CapturedNode{"lvar.name": {Text: ""}}})
}
