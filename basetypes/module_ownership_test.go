package basetypes

import (
	"reflect"
	"testing"
)

// TestApplyCurrentModuleOwnership verifies safe defaults and complete field preservation.
func TestApplyCurrentModuleOwnership(t *testing.T) {
	for _, tt := range []struct {
		name  string
		pc    *ParserContext
		class ModuleClass
		want  ModuleClass
	}{
		{name: "nil context"},
		{name: "nil module", pc: &ParserContext{}},
		{name: "unknown", pc: &ParserContext{Module: &ModuleContext{}}},
		{name: "local", pc: &ParserContext{Module: &ModuleContext{ModuleClass: ModuleLocalProject}}, want: ModuleLocalProject},
		{name: "workspace", pc: &ParserContext{Module: &ModuleContext{ModuleClass: ModuleWorkspace}}, want: ModuleWorkspace},
		{name: "dependency", pc: &ParserContext{Module: &ModuleContext{ModuleClass: ModuleDependency}}, want: ModuleDependency},
		{name: "explicit", pc: &ParserContext{Module: &ModuleContext{ModuleClass: ModuleLocalProject}}, class: ModuleGenerated, want: ModuleGenerated},
	} {
		t.Run(tt.name, func(t *testing.T) {
			node := &Node{Kind: KindFunction, Name: "run", FilePath: "main.go", StartLine: 3, ModuleClass: tt.class}
			want := *node
			want.ModuleClass = tt.want
			ApplyCurrentModuleOwnership(node, tt.pc)
			if !reflect.DeepEqual(*node, want) {
				t.Fatalf("node = %+v, want %+v", *node, want)
			}
			ApplyCurrentModuleOwnership(nil, tt.pc)
		})
	}
}
