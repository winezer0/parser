package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestPHPQualifiedFunctionLookupIntent preserves syntax qualification independently of resolved endpoints.
func TestPHPQualifiedFunctionLookupIntent(t *testing.T) {
	for _, tc := range []struct{ name, source, namespace, qualified string }{
		{"global", `namespace Demo; function run(){ \strlen('x'); }`, "demo", "strlen"},
		{"relative", `namespace Demo; function run(){ namespace\strlen('x'); }`, "demo", `demo\strlen`},
		{"qualified", `namespace Demo; function run(){ Other\strlen('x'); }`, "demo", `demo\other\strlen`},
		{"namespace alias", `namespace Demo; use Vendor\Tools as Lib; function run(){ Lib\compute('x'); }`, "demo", `vendor\tools\compute`},
		{"global namespace", `namespace { function run(){ \strlen('x'); } }`, "", "strlen"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewPHPExtractor().Extract("qualified.php", []byte("<?php "+tc.source), nil)
			require.NoError(t, err)
			var metadata map[string]any
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls {
					metadata = edge.Meta
				}
			}
			require.NotNil(t, metadata)
			require.Equal(t, tc.namespace, metadata[basetypes.MetaNamespace])
			require.Equal(t, tc.qualified, metadata[basetypes.MetaLookupQualifiedName])
		})
	}
}

// TestPHPExactSameLinePropertyOwner prevents adjacent containers from sharing property evidence.
func TestPHPExactSameLinePropertyOwner(t *testing.T) {
	const source = `<?php class A{function hit(){}} class B{function hit(){}} class Left{private A $p;function run(){$this->p->hit();}} class Right{private B $p;function run(){$this->p->hit();}}`
	result, err := NewPHPExtractor().Extract("same.php", []byte(source), nil)
	require.NoError(t, err)
	var receivers []string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			receivers = append(receivers, edge.Meta[basetypes.MetaReceiverType].(string))
		}
	}
	require.Equal(t, []string{"a", "b"}, receivers)
}

// TestPHPConstructorParameterReassignmentUsesSelectedVersion rejects stale parameter annotations.
func TestPHPConstructorParameterReassignmentUsesSelectedVersion(t *testing.T) {
	const source = `<?php class A{function hit(){}} class B{function hit(){}} class Holder{private $p;function __construct(A $input){$input=new B();$this->p=$input;}function run(){$this->p->hit();}}`
	result, err := NewPHPExtractor().Extract("reassigned.php", []byte(source), nil)
	require.NoError(t, err)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "hit" {
			require.Equal(t, "b", edge.Meta[basetypes.MetaReceiverType])
			return
		}
	}
	t.Fatal("missing property call")
}

// TestPHPImplicitThisTypeIsNotRelativized keeps the canonical namespace on
// lexical receiver facts instead of qualifying it as a source-relative type.
func TestPHPImplicitThisTypeIsNotRelativized(t *testing.T) {
	const source = `<?php namespace Psr\Log; trait LoggerTrait { abstract public function log($value); public function alert($value) { $this->log($value); } }`
	result, err := NewPHPExtractor().Extract("logger_trait.php", []byte(source), nil)
	require.NoError(t, err)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || (basetypes.ToNodeFromID(edge.To).Method != "log" && basetypes.ToNodeFromID(edge.To).Name != "log") {
			continue
		}
		require.Equal(t, `psr\log\loggertrait`, edge.Meta[basetypes.MetaReceiverType])
		require.Equal(t, `psr\log\loggertrait`, basetypes.ToNodeFromID(edge.To).TypeName)
		return
	}
	t.Fatal("missing LoggerTrait::alert call to log")
}

// TestPHPAdapterMissingAuthorityAndAmbiguousProjection never fabricates a declaration.
func TestPHPAdapterMissingAuthorityAndAmbiguousProjection(t *testing.T) {
	var missing *phpExpressionContext
	require.Equal(t, basetypes.LexicalUnknown, missing.lookup("$x", "", nil).State)
	context := &phpExpressionContext{result: &basetypes.ExtractionResult{}}
	require.Equal(t, basetypes.LexicalUnknown, context.lookup("$x", "", nil).State)
	require.Empty(t, context.valueType(nil))
	require.Empty(t, context.typeReference("A|B", nil))
	require.Empty(t, context.typeReference("", nil))
	_, meta := context.callTarget(phpDeferredCall{})
	require.Equal(t, basetypes.LexicalUnknown, meta[basetypes.MetaLexicalState])
	context.result.Nodes = []*basetypes.Node{{ID: "left", Meta: map[string]any{basetypes.MetaLexicalDeclaration: "1:3"}}, {ID: "right", Meta: map[string]any{basetypes.MetaLexicalDeclaration: "1:3"}}}
	require.Empty(t, context.graphDeclaration(basetypes.LexicalBindingFact{Declaration: basetypes.LexicalPosition{Line: 1, Column: 3}}))
	require.Empty(t, context.callableTarget(basetypes.LexicalLookup{State: basetypes.LexicalBound}))
	require.Empty(t, phpExactFunctionBodies(nil, nil).Order)
	require.Empty(t, context.valueType(nil))
	require.Empty(t, context.callableTarget(basetypes.LexicalLookup{State: basetypes.LexicalUnknown}))
	require.Empty(t, (&phpFlowWalker{}).selectedSources(nil))
}

// TestPHPUnknownConstructorInputAndStaticThisRemainUnresolved prevents annotation reuse after an unknown write.
func TestPHPUnknownConstructorInputAndStaticThisRemainUnresolved(t *testing.T) {
	for _, source := range []string{
		`<?php class A{function hit(){}} class Holder{private $p;function __construct(A $input){$input=unknown();$this->p=$input;}function run(){$this->p->hit();}}`,
		`<?php class A{function hit(){}} class Holder{private A $p;static function run(){$this->p->hit();}}`,
		`<?php function run(){ $action=fn()=>1;$action=unknown();$action(); }`,
	} {
		result, err := NewPHPExtractor().Extract("unknown.php", []byte(source), nil)
		require.NoError(t, err)
		var unknown bool
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaLexicalState] == basetypes.LexicalUnknown {
				require.True(t, basetypes.IsUnresolvedTarget(edge.To))
				unknown = true
			}
		}
		require.True(t, unknown)
	}
}
