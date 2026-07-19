package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoMethods 验证 methods.go 的解析结果
func assertGoMethods(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证值接收器方法
	greeting := findNode(result, basetypes.KindMethod, "Greeting")
	if greeting == nil {
		t.Error("missing method: Greeting")
	} else {
		if metaStr(t, greeting, basetypes.MetaReceiver) != "User" {
			t.Errorf("Greeting receiver: want User, got %v", greeting.Meta[basetypes.MetaReceiver])
		}
		// Go 方法返回类型编码在 signature 中
		sig := metaStr(t, greeting, "signature")
		if sig != "" && !strings.Contains(sig, ") string") {
			t.Errorf("Greeting signature should contain return type string, got %q", sig)
		}
	}

	// 验证指针接收器方法
	setName := findNode(result, basetypes.KindMethod, "SetName")
	if setName == nil {
		t.Error("missing method: SetName")
	} else {
		if metaStr(t, setName, basetypes.MetaReceiver) != "User" {
			t.Errorf("SetName receiver: want User, got %v", setName.Meta[basetypes.MetaReceiver])
		}
		if setName.ArgCount == nil || *setName.ArgCount != 1 {
			t.Errorf("SetName ArgCount: want 1, got %#v", setName.ArgCount)
		}
	}

	// 验证返回 error 的方法
	validate := findNode(result, basetypes.KindMethod, "Validate")
	if validate == nil {
		t.Error("missing method: Validate")
	} else {
		if metaStr(t, validate, basetypes.MetaReceiver) != "User" {
			t.Errorf("Validate receiver: want User, got %v", validate.Meta[basetypes.MetaReceiver])
		}
	}

	// 验证带泛型接收器的方法
	getValue := findNode(result, basetypes.KindMethod, "GetValue")
	if getValue == nil {
		t.Error("missing method: GetValue")
	} else {
		recv := metaStr(t, getValue, basetypes.MetaReceiver)
		if recv != "Container[T]" && recv != "Container" {
			t.Errorf("GetValue receiver: want Container[T] or Container, got %v", recv)
		}
	}

	// 验证接口实现方法
	read := findNode(result, basetypes.KindMethod, "Read")
	if read == nil {
		t.Error("missing method: Read")
	} else {
		if metaStr(t, read, basetypes.MetaReceiver) != "User" {
			t.Errorf("Read receiver: want User, got %v", read.Meta[basetypes.MetaReceiver])
		}
	}

	// 验证提升方法
	displayRole := findNode(result, basetypes.KindMethod, "DisplayRole")
	if displayRole == nil {
		t.Error("missing method: DisplayRole")
	} else {
		if metaStr(t, displayRole, basetypes.MetaReceiver) != "AdminUser" {
			t.Errorf("DisplayRole receiver: want AdminUser, got %v", displayRole.Meta[basetypes.MetaReceiver])
		}
	}

	// 验证私有方法
	encrypt := findNode(result, basetypes.KindMethod, "encryptPassword")
	if encrypt == nil {
		t.Error("missing method: encryptPassword")
	} else {
		if encrypt.Meta[basetypes.MetaVisibility] != "private" {
			t.Errorf("encryptPassword visibility: want private, got %v", encrypt.Meta[basetypes.MetaVisibility])
		}
	}

	// 验证方法调用其他方法
	fullGreeting := findNode(result, basetypes.KindMethod, "FullGreeting")
	if fullGreeting == nil {
		t.Error("missing method: FullGreeting")
	}

	// 验证 member_of 边：方法应属于类型
	memberOf := findEdge(result, basetypes.EdgeMemberOf)
	if len(memberOf) == 0 {
		t.Error("methods.go: no member_of edges")
	}
}
