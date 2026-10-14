package csharp

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestCSharpLiteralFlowEvidence distinguishes direct base sources from complex full sources.
func TestCSharpLiteralFlowEvidence(t *testing.T) {
	for _, tc := range []struct {
		expr   string
		names  []string
		simple bool
	}{
		{"42", []string{"42"}, true}, {"1.5", []string{"1.5"}, true}, {`"text"`, []string{`"text"`}, true},
		{"'x'", []string{"'x'"}, true}, {"true", []string{"true"}, true}, {"null", []string{"null"}, true},
		{"(input)", []string{"input"}, true}, {"-input", []string{"input"}, false},
		{"input + input", []string{"input"}, false}, {"[ ..input ]", []string{"input"}, false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			ret, src := csharpContractSyntax(t, "class Test { object Run(){return "+tc.expr+";} }", "return_statement")
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "literal.cs", Language: basetypes.LanguageCSharp, Result: &basetypes.ExtractionResult{}})
			w := csFlowWalker{src: src, em: em, scope: newCSFlowScope()}
			w.scope.bindings["input"] = []string{em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: "input", Language: basetypes.LanguageCSharp})}
			value := ret.NamedChild(0)
			var names []string
			for _, id := range w.exprSources(value) {
				names = append(names, basetypes.ToNodeFromID(id).Name)
			}
			if !reflect.DeepEqual(names, tc.names) {
				t.Errorf("sources=%v want=%v", names, tc.names)
			}
			if (len(w.simpleExprSources(value)) > 0) != tc.simple {
				t.Errorf("simple classification=%v", w.simpleExprSources(value))
			}
		})
	}
}
