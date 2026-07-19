package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoBasicTypes 验证 basic_types.go 的解析结果
func assertGoBasicTypes(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证包级变量
	if n := findNode(result, basetypes.KindVariable, "GlobalVersion"); n == nil {
		t.Error("missing variable: GlobalVersion")
	} else if n.Meta[basetypes.MetaVisibility] != "public" {
		t.Errorf("GlobalVersion visibility: want public, got %v", n.Meta[basetypes.MetaVisibility])
	}

	if n := findNode(result, basetypes.KindVariable, "MaxItems"); n == nil {
		t.Error("missing variable: MaxItems")
	}

	// 验证常量
	if n := findNode(result, basetypes.KindConstant, "AppName"); n == nil {
		t.Error("missing constant: AppName")
	}

	// 验证枚举类型
	typeNode := findNode(result, basetypes.KindType, "Level")
	if typeNode == nil {
		t.Error("missing type: Level")
	} else if typeNode.Meta != nil && typeNode.Meta[basetypes.MetaVisibility] != "public" {
		t.Errorf("Level visibility: want public, got %v", typeNode.Meta[basetypes.MetaVisibility])
	}

	// 验证枚举成员
	for _, name := range []string{"Debug", "Info", "Warn", "Error"} {
		if n := findNode(result, basetypes.KindEnumMember, name); n == nil {
			t.Errorf("missing enum_member: %s", name)
		}
	}

	// 验证结构体类型及其字段
	typeAssert := func(typeName string, fields []string) {
		tn := findNode(result, basetypes.KindType, typeName)
		if tn == nil {
			t.Errorf("missing type: %s", typeName)
			return
		}
		for _, f := range fields {
			fieldName := typeName + "." + f
			if fn := findNode(result, basetypes.KindField, fieldName); fn == nil {
				// 也尝试直接按字段名匹配
				if fn2 := findNode(result, basetypes.KindField, f); fn2 == nil {
					t.Errorf("missing field %s in type %s", f, typeName)
				}
			}
		}
	}
	typeAssert("User", []string{"ID", "Name", "email", "CreatedAt"})
	typeAssert("AdminUser", []string{"User", "Role"})
	typeAssert("SuperAdmin", []string{"User", "Permissions"})

	// 验证接口
	for _, name := range []string{"Reader", "ReadWriter", "Comparer"} {
		if n := findNode(result, basetypes.KindInterface, name); n == nil {
			t.Errorf("missing interface: %s", name)
		}
	}

	// 验证泛型类型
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
		// 验证泛型参数节点
		if gp := findNode(result, basetypes.KindGenericParam, "T"); gp == nil {
			t.Error("missing generic_param: T for Container")
		}
	}

	// 验证类型别名
	myInt := findNode(result, basetypes.KindType, "MyInt")
	if myInt != nil && myInt.Meta != nil {
		if alias, ok := myInt.Meta[basetypes.MetaAlias].(bool); !ok || !alias {
			t.Errorf("MyInt should have alias=true meta")
		}
	}

	// 验证私有类型
	internalConfig := findNode(result, basetypes.KindType, "internalConfig")
	if internalConfig == nil {
		t.Error("missing type: internalConfig")
	} else if internalConfig.Meta[basetypes.MetaVisibility] != "private" {
		t.Errorf("internalConfig visibility: want private, got %v", internalConfig.Meta[basetypes.MetaVisibility])
	}

	// 验证边：至少有一个 defines 边
	defines := findEdge(result, basetypes.EdgeDefines)
	if len(defines) == 0 {
		t.Error("basic_types.go: no defines edges")
	}
}
