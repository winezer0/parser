package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoMethods verifies the parse result of methods.go.
func assertGoMethods(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify value-receiver methods.
	greeting := findNode(result, basetypes.KindMethod, "Greeting")
	if greeting == nil {
		t.Error("missing method: Greeting")
	} else {
		if metaStr(t, greeting, basetypes.MetaReceiver) != "User" {
			t.Errorf("Greeting receiver: want User, got %v", greeting.Meta[basetypes.MetaReceiver])
		}
		// Go method return types are encoded in the signature.
		sig := metaStr(t, greeting, "signature")
		if sig != "" && !strings.Contains(sig, ") string") {
			t.Errorf("Greeting signature should contain return type string, got %q", sig)
		}
	}

	// Verify pointer-receiver methods.
	setName := findNode(result, basetypes.KindMethod, "SetName")
	if setName == nil {
		t.Error("missing method: SetName")
	} else {
		if metaStr(t, setName, basetypes.MetaReceiver) != "User" {
			t.Errorf("SetName receiver: want User, got %v", setName.Meta[basetypes.MetaReceiver])
		}
		if setName.ArgCount == nil || !setName.ArgCount.Contains(1) {
			t.Errorf("SetName ArgCount: want 1, got %#v", setName.ArgCount)
		}
	}

	// Verify methods returning error.
	validate := findNode(result, basetypes.KindMethod, "Validate")
	if validate == nil {
		t.Error("missing method: Validate")
	} else {
		if metaStr(t, validate, basetypes.MetaReceiver) != "User" {
			t.Errorf("Validate receiver: want User, got %v", validate.Meta[basetypes.MetaReceiver])
		}
	}

	// Verify methods with generic receivers.
	getValue := findNode(result, basetypes.KindMethod, "GetValue")
	if getValue == nil {
		t.Error("missing method: GetValue")
	} else {
		recv := metaStr(t, getValue, basetypes.MetaReceiver)
		if recv != "Container[T]" && recv != "Container" {
			t.Errorf("GetValue receiver: want Container[T] or Container, got %v", recv)
		}
	}

	// Verify interface-implementing methods.
	read := findNode(result, basetypes.KindMethod, "Read")
	if read == nil {
		t.Error("missing method: Read")
	} else {
		if metaStr(t, read, basetypes.MetaReceiver) != "User" {
			t.Errorf("Read receiver: want User, got %v", read.Meta[basetypes.MetaReceiver])
		}
	}

	// Verify promoted methods.
	displayRole := findNode(result, basetypes.KindMethod, "DisplayRole")
	if displayRole == nil {
		t.Error("missing method: DisplayRole")
	} else {
		if metaStr(t, displayRole, basetypes.MetaReceiver) != "AdminUser" {
			t.Errorf("DisplayRole receiver: want AdminUser, got %v", displayRole.Meta[basetypes.MetaReceiver])
		}
	}

	// Verify private methods.
	encrypt := findNode(result, basetypes.KindMethod, "encryptPassword")
	if encrypt == nil {
		t.Error("missing method: encryptPassword")
	} else {
		if encrypt.Meta[basetypes.MetaVisibility] != "private" {
			t.Errorf("encryptPassword visibility: want private, got %v", encrypt.Meta[basetypes.MetaVisibility])
		}
	}

	// Verify methods calling other methods.
	fullGreeting := findNode(result, basetypes.KindMethod, "FullGreeting")
	if fullGreeting == nil {
		t.Error("missing method: FullGreeting")
	}

	// Verify member_of edges: methods should belong to a type.
	memberOf := findEdge(result, basetypes.EdgeMemberOf)
	if len(memberOf) == 0 {
		t.Error("methods.go: no member_of edges")
	}
}
