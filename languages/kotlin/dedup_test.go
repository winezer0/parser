package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinMethodNotDuplicatedAsFunction verifies that methods inside the class will not be repeatedly emitted as function nodes
func TestKotlinMethodNotDuplicatedAsFunction(t *testing.T) {
	src := []byte(`class UserService {
    fun getUser(id: Int): String {
        return "user"
    }

    fun save(user: String) {}
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	methodCount := map[string]int{}
	funcCount := map[string]int{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod {
			methodCount[n.Name]++
		}
		if n.Kind == basetypes.KindFunction {
			funcCount[n.Name]++
		}
	}

	// Validation methods are only emitted as KindMethod and are not repeated as KindFunction
	for _, name := range []string{"getUser", "save"} {
		if methodCount[name] != 1 {
			t.Errorf("expected 1 method node %q, got %d", name, methodCount[name])
		}
		if funcCount[name] != 0 {
			t.Errorf("expected 0 function nodes for method %q, got %d (dedup failed)", name, funcCount[name])
		}
	}

	// Verification method node ID resolvable
	for _, n := range result.Nodes {
		if n.Name == "getUser" && n.Kind == basetypes.KindMethod {
			parsed := basetypes.ParseUnifiedNodeID(n.ID)
			if parsed.NodeKind != basetypes.KindMethod {
				t.Errorf("expected KindMethod, got %s", parsed.NodeKind)
			}
			if parsed.Name != "getUser" {
				t.Errorf("expected Name=getUser, got %s", parsed.Name)
			}
			break
		}
	}
}

// TestKotlinTopLevelFunctionStillEmitted verifies that the top-level function is not affected by deduplication
func TestKotlinTopLevelFunctionStillEmitted(t *testing.T) {
	src := []byte(`fun topLevel(arg: String): Boolean {
    return true
}

class Container {
    fun inner() {}
}

fun another(arg: Int) {}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	foundTop1, foundTop2, foundMethod := false, false, false
	for _, n := range result.Nodes {
		if n.Name == "topLevel" && n.Kind == basetypes.KindFunction {
			foundTop1 = true
		}
		if n.Name == "another" && n.Kind == basetypes.KindFunction {
			foundTop2 = true
		}
		if n.Name == "inner" && n.Kind == basetypes.KindMethod {
			foundMethod = true
		}
	}

	if !foundTop1 {
		t.Error("expected top-level function 'topLevel'")
	}
	if !foundTop2 {
		t.Error("expected top-level function 'another'")
	}
	if !foundMethod {
		t.Error("expected class method 'inner'")
	}
}

// TestKotlinObjectMethodNotDuplicated verifies that the internal methods of object are not duplicated
func TestKotlinObjectMethodNotDuplicated(t *testing.T) {
	src := []byte(`object Singleton {
    fun instance(): Singleton {
        return this
    }
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	funcCount := 0
	for _, n := range result.Nodes {
		if n.Name == "instance" {
			if n.Kind == basetypes.KindMethod {
				methodNode = n
			}
			if n.Kind == basetypes.KindFunction {
				funcCount++
			}
		}
	}

	if methodNode == nil {
		t.Fatal("expected method 'instance' in object")
	}
	if funcCount != 0 {
		t.Errorf("expected 0 function nodes for object method, got %d", funcCount)
	}

	// Verify receiver metadata is correct
	if methodNode.Meta[basetypes.MetaReceiver] != "Singleton" {
		t.Errorf("expected receiver Singleton, got %#v", methodNode.Meta[basetypes.MetaReceiver])
	}
}

// TestKotlinNestedFunctionInsideMethod verifies that the local function nested inside the method is emitted normally
func TestKotlinNestedFunctionInsideMethod(t *testing.T) {
	src := []byte(`class Outer {
    fun process(): Int {
        fun local(x: Int) = x * 2
        return local(5)
    }
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundMethod, foundLocalFunc bool
	for _, n := range result.Nodes {
		if n.Name == "process" && n.Kind == basetypes.KindMethod {
			foundMethod = true
		}
		if n.Name == "local" && n.Kind == basetypes.KindFunction {
			foundLocalFunc = true
		}
	}

	if !foundMethod {
		t.Error("expected method 'process'")
	}
	if !foundLocalFunc {
		t.Error("expected nested local function 'local' to be emitted")
	}
}
