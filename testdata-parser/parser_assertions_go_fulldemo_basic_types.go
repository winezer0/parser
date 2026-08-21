package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoBasicTypes verifies the parse result of basic_types.go.
func assertGoBasicTypes(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify package-level variables.
	if n := findNode(result, basetypes.KindVariable, "GlobalVersion"); n == nil {
		t.Error("missing variable: GlobalVersion")
	} else if n.Meta[basetypes.MetaVisibility] != "public" {
		t.Errorf("GlobalVersion visibility: want public, got %v", n.Meta[basetypes.MetaVisibility])
	}

	if n := findNode(result, basetypes.KindVariable, "MaxItems"); n == nil {
		t.Error("missing variable: MaxItems")
	}

	// Verify constants.
	if n := findNode(result, basetypes.KindConstant, "AppName"); n == nil {
		t.Error("missing constant: AppName")
	}

	// Verify enum types.
	typeNode := findNode(result, basetypes.KindType, "Level")
	if typeNode == nil {
		t.Error("missing type: Level")
	} else if typeNode.Meta != nil && typeNode.Meta[basetypes.MetaVisibility] != "public" {
		t.Errorf("Level visibility: want public, got %v", typeNode.Meta[basetypes.MetaVisibility])
	}

	// Verify enum members.
	for _, name := range []string{"Debug", "Info", "Warn", "Error"} {
		if n := findNode(result, basetypes.KindEnumMember, name); n == nil {
			t.Errorf("missing enum_member: %s", name)
		}
	}

	// Verify struct types and their fields.
	typeAssert := func(typeName string, fields []string) {
		tn := findNode(result, basetypes.KindType, typeName)
		if tn == nil {
			t.Errorf("missing type: %s", typeName)
			return
		}
		for _, f := range fields {
			fieldName := typeName + "." + f
			if fn := findNode(result, basetypes.KindField, fieldName); fn == nil {
				// Also try matching by bare field name.
				if fn2 := findNode(result, basetypes.KindField, f); fn2 == nil {
					t.Errorf("missing field %s in type %s", f, typeName)
				}
			}
		}
	}
	typeAssert("User", []string{"ID", "Name", "email", "CreatedAt"})
	typeAssert("AdminUser", []string{"User", "Role"})
	typeAssert("SuperAdmin", []string{"User", "Permissions"})

	// Verify interfaces.
	for _, name := range []string{"Reader", "ReadWriter", "Comparer"} {
		if n := findNode(result, basetypes.KindInterface, name); n == nil {
			t.Errorf("missing interface: %s", name)
		}
	}

	// Verify generic types.
	container := findNode(result, basetypes.KindType, "Container")
	if container == nil {
		t.Error("missing type: Container")
	} else {
		if container.Meta != nil {
			tparams, _ := container.Meta[basetypes.MetaTypeParams].([]any)
			if len(tparams) > 0 && tparams[0] != "T" {
				t.Errorf("Container type_params[0]: want T, got %v", tparams[0])
			}
		}
		// Verify generic parameter nodes.
		if gp := findNode(result, basetypes.KindGenericParam, "T"); gp == nil {
			t.Error("missing generic_param: T for Container")
		}
	}

	// Verify type aliases.
	myInt := findNode(result, basetypes.KindType, "MyInt")
	if myInt != nil && myInt.Meta != nil {
		if alias, ok := myInt.Meta[basetypes.MetaTypeAlias].(bool); !ok || !alias {
			t.Errorf("MyInt should have alias=true meta")
		}
	}

	// Verify private types.
	internalConfig := findNode(result, basetypes.KindType, "internalConfig")
	if internalConfig == nil {
		t.Error("missing type: internalConfig")
	} else if internalConfig.Meta[basetypes.MetaVisibility] != "private" {
		t.Errorf("internalConfig visibility: want private, got %v", internalConfig.Meta[basetypes.MetaVisibility])
	}

	// Verify edges: at least one defines edge.
	defines := findEdge(result, basetypes.EdgeDefines)
	if len(defines) == 0 {
		t.Error("basic_types.go: no defines edges")
	}
}
