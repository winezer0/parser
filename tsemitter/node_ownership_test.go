package tsemitter

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestNodeOwnership verifies explicit production ownership without changing referenced resources.
func TestNodeOwnership(t *testing.T) {
	tests := []struct {
		name     string
		context  *basetypes.ParserContext
		explicit basetypes.ModuleClass
		want     basetypes.ModuleClass
	}{
		{name: "no context"},
		{name: "no module", context: &basetypes.ParserContext{}},
		{name: "unknown module", context: &basetypes.ParserContext{Module: &basetypes.ModuleContext{}}},
		{name: "local", context: &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleClass: basetypes.ModuleLocalProject}}, want: basetypes.ModuleLocalProject},
		{name: "workspace", context: &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleClass: basetypes.ModuleWorkspace}}, want: basetypes.ModuleWorkspace},
		{name: "dependency source", context: &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleClass: basetypes.ModuleDependency}}, want: basetypes.ModuleDependency},
		{name: "explicit", context: &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleClass: basetypes.ModuleLocalProject}}, explicit: basetypes.ModuleGenerated, want: basetypes.ModuleGenerated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			em := NewNodeEmitter(NodeEmitterConfig{FilePath: "main.go", Language: basetypes.LanguageGo, Context: tt.context})
			spec := NodeSpec{Kind: basetypes.KindEvent, Name: "route", StartLine: 3, ModuleClass: tt.explicit}
			ordinary := em.Node(spec)
			spec.OwnedByCurrentModule = true
			source := em.Node(spec)
			if source.ModuleClass != tt.want {
				t.Fatalf("module class = %v, want %v", source.ModuleClass, tt.want)
			}
			source.ModuleClass = ordinary.ModuleClass
			if !reflect.DeepEqual(source, ordinary) {
				t.Fatalf("source construction changed other node fields: %+v != %+v", source, ordinary)
			}
			if ordinary.ModuleClass != tt.explicit {
				t.Fatalf("resource inherited source ownership: %+v", ordinary)
			}
		})
	}
}

// TestNodeResourceOwnership keeps source provenance separate from resource ownership.
func TestNodeResourceOwnership(t *testing.T) {
	pc := &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleClass: basetypes.ModuleLocalProject}}
	em := NewNodeEmitter(NodeEmitterConfig{FilePath: "main.go", Language: basetypes.LanguageGo, Context: pc})
	for _, kind := range []basetypes.NodeKind{basetypes.KindEvent, basetypes.KindContract, basetypes.KindTable} {
		t.Run(string(kind), func(t *testing.T) {
			node := em.Node(NodeSpec{Kind: kind, Name: "external-resource", StartLine: 3, DeclarationOrigin: basetypes.DeclarationSource})
			if node.ModuleClass != basetypes.ModuleUnknown {
				t.Fatalf("source reference inherited caller ownership: %+v", node)
			}
		})
	}
}
