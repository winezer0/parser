package parserowned

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestMaterializeParserOwnedEndpointsKeepsImportedConstants preserves package identities across languages.
func TestMaterializeParserOwnedEndpointsKeepsImportedConstants(t *testing.T) {
	cases := []struct {
		name     string
		target   basetypes.ToNode
		meta     map[string]any
		evidence basetypes.ResolutionEvidence
		asSource bool
	}{
		{
			name:   "Go package alias",
			target: basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "Second", PkgName: "clock", QualName: "clock.Second", Language: basetypes.LanguageGo},
			meta:   map[string]any{basetypes.MetaImportPath: "time", basetypes.MetaImportLocalName: "clock"},
		},
		{
			name:   "Python imported value source",
			target: basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "pi", PkgName: "math", Language: basetypes.LanguagePython},
			meta:   map[string]any{basetypes.MetaImportPath: "math"}, asSource: true,
		},
		{
			name:   "Rust qualified value",
			target: basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "MAX", QualName: "std::u64::MAX", Language: basetypes.LanguageRust},
			meta:   map[string]any{basetypes.MetaImportPath: "std::u64"},
		},
		{
			name:     "Java classified import",
			target:   basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "MAX_VALUE", PkgName: "java.lang.Long", Language: basetypes.LanguageJava},
			evidence: basetypes.EvidenceExplicitImport,
		},
		{
			name:   "TypeScript qualified import alias",
			target: basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "LIMIT", QualName: "settings.LIMIT", Language: basetypes.LanguageTypeScript},
			meta:   map[string]any{basetypes.MetaImportPath: "./config", basetypes.MetaImportLocalName: "settings"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id := tc.target.ToNodeID()
			edge := &basetypes.Edge{
				From: "owner", To: id, Kind: basetypes.EdgeReferences, SourceFile: "source", Line: 2,
				Meta: tc.meta, ResolutionEvidence: tc.evidence, Origin: basetypes.OriginASTInferred,
			}
			if tc.asSource {
				edge.From, edge.To, edge.Kind = id, "owner", basetypes.EdgeValueFlow
			}
			before := *edge
			result := &basetypes.ExtractionResult{}
			result.AddEdge(edge)
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "source", Language: tc.target.Language, Result: result})

			MaterializeParserOwnedEndpoints(em)
			MaterializeParserOwnedEndpoints(em)

			if !reflect.DeepEqual(*edge, before) {
				t.Fatalf("imported constant changed: before=%#v after=%#v", before, edge)
			}
			if len(result.Nodes) != 0 || len(result.ConstValues) != 0 {
				t.Fatalf("imported constant created inline facts: nodes=%#v values=%#v", result.Nodes, result.ConstValues)
			}
		})
	}
}

// TestMaterializeParserOwnedEndpointsImportMetadataDoesNotHideLiterals scopes import facts to matching endpoints.
func TestMaterializeParserOwnedEndpointsImportMetadataDoesNotHideLiterals(t *testing.T) {
	cases := []struct {
		name     string
		literal  basetypes.ToNode
		asTarget bool
	}{
		{name: "Go argument source", literal: basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "\"payload\"", Language: basetypes.LanguageGo}},
		{name: "Python argument source", literal: basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "42", Language: basetypes.LanguagePython}},
		{name: "explicit inline identity", literal: basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "\"payload\"", PkgName: "inline", QualName: "fmt.\"payload\"", Language: basetypes.LanguageGo}},
		{name: "unrelated package source", literal: basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "42", PkgName: "other", QualName: "other.42", Language: basetypes.LanguageGo}},
		{name: "unqualified target", literal: basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "42", Language: basetypes.LanguageGo}, asTarget: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id := tc.literal.ToNodeID()
			callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "Println", PkgName: "fmt", Language: tc.literal.Language}.ToNodeID()
			edge := &basetypes.Edge{
				From: id, To: callee, Kind: basetypes.EdgeArgOf, SourceFile: "source", Line: 2,
				Meta:               map[string]any{basetypes.MetaImportPath: "fmt", basetypes.MetaImportLocalName: "fmt"},
				ResolutionEvidence: basetypes.EvidenceExplicitImport,
			}
			if tc.asTarget {
				edge.From, edge.To, edge.Kind = "owner", id, basetypes.EdgeValueFlow
			}
			result := &basetypes.ExtractionResult{}
			result.AddEdge(edge)
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "source", Language: tc.literal.Language, Result: result})

			MaterializeParserOwnedEndpoints(em)

			constantID := edge.From
			if tc.asTarget {
				constantID = edge.To
			}
			constant := findNode(result, constantID, basetypes.KindConstant)
			if constant == nil || constant.PkgName != "inline" || constant.DeclarationOrigin != basetypes.DeclarationInline || constant.Name != tc.literal.Name {
				t.Fatalf("literal was not materialized: endpoint=%s nodes=%#v", constantID, result.Nodes)
			}
			if len(result.ConstValues) != 1 || result.ConstValues[0].NodeID != constantID || result.ConstValues[0].Value != tc.literal.Name {
				t.Fatalf("literal value facts changed: %#v", result.ConstValues)
			}
		})
	}
}
