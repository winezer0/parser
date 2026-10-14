package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

// TestJavaReflectionKeysRejectNonliteralEvidence checks conservative dynamic keys.
func TestJavaReflectionKeysRejectNonliteralEvidence(t *testing.T) {
	for _, tc := range []struct {
		expression, name string
		kind             basetypes.DynamicKeyKind
		valid            bool
	}{
		{"Class.forName(Worker)", "Worker", basetypes.DynamicKeyConstant, true},
		{"Class.forName(\"app.Worker\")", "app.Worker", basetypes.DynamicKeyLiteral, true},
		{"Class.forName('Worker')", "", basetypes.DynamicKeyUnknown, false},
		{"Class.forName(123)", "", basetypes.DynamicKeyUnknown, false},
		{"factory.load(Worker)", "", basetypes.DynamicKeyUnknown, false},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			name, kind, valid := javaReflectionLookupKey(tc.expression)
			if name != tc.name || kind != tc.kind || valid != tc.valid {
				t.Errorf("lookup key=%q kind=%q valid=%v", name, kind, valid)
			}
		})
	}
	for _, tc := range []struct {
		expression, name string
		kind             basetypes.DynamicKeyKind
		valid            bool
	}{
		{"type.getDeclaredMethod(\"run\").invoke(target)", "run", basetypes.DynamicKeyLiteral, true},
		{"type.getMethod(methodName).invoke(target)", "methodName", basetypes.DynamicKeyConstant, true},
		{"type.getMethod(123).invoke(target)", "", basetypes.DynamicKeyUnknown, false},
		{"type.invoke(target)", "", basetypes.DynamicKeyUnknown, false},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			name, kind, valid := javaReflectionKey(tc.expression)
			if name != tc.name || kind != tc.kind || valid != tc.valid {
				t.Errorf("method key=%q kind=%q valid=%v", name, kind, valid)
			}
		})
	}
}

func TestJavaReflectionCallEmitsDynamicFact(t *testing.T) {
	src := []byte(`class Demo {
  void invoke(Class<?> type, Object value) {
    type.getMethod("run").invoke(value);
  }
}`)
	result, err := NewJavaExtractor().Extract("Demo.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismReflection) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Key != "run" || !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("dynamic fact = %+v, edge = %+v", fact, edge)
		}
		return
	}
	t.Fatalf("dynamic reflection edge not found")
}

func TestJavaReflectionCallWithVariableArgumentsEmitsNestedFacts(t *testing.T) {
	src := []byte(`class Demo {
  void invoke(Class<?> type, String className, String methodName, Object value) {
    Class<?> target = Class.forName(className);
    target.getMethod(methodName, String.class).invoke(target.getMethod(methodName).invoke(null), value);
  }
}`)
	result, err := NewJavaExtractor().Extract("Demo.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismReflection) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Key != "methodName" || fact.KeyKind != basetypes.DynamicKeyConstant || !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("dynamic fact = %+v, edge = %+v", fact, edge)
		}
		count++
	}
	if count != 2 {
		t.Fatalf("dynamic reflection edge count = %d, want 2", count)
	}
}

func TestJavaReflectionTypeLookupEmitsDynamicTypeBoundary(t *testing.T) {
	src := []byte(`class Demo {
  void load(String className) {
    Class<?> target = Class.forName(className);
  }
}`)
	result, err := NewJavaExtractor().Extract("Demo.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismTypeLookup) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		toNode := basetypes.ToNodeFromID(edge.To)
		if fact.Key != "className" || fact.KeyKind != basetypes.DynamicKeyConstant || toNode.NodeKind != basetypes.KindType || !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("dynamic type lookup = %+v, edge = %+v", fact, edge)
		}
		return
	}
	t.Fatal("dynamic type lookup edge not found")
}

// TestJavaOrdinaryForNameIsNotReflection checks receiver identity for same-name methods.
func TestJavaOrdinaryForNameIsNotReflection(t *testing.T) {
	src := []byte(`class Registry { String forName(String key) { return key; } }
class Use {
 Registry registry;
 void run() {
  registry.forName("Worker");
  Class.forName("Worker");
 }
}`)
	result, err := NewJavaExtractor().Extract("Use.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	ordinary, reflection := false, false
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		if edge.Line == 5 && edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismTypeLookup) {
			t.Fatalf("ordinary registry call stamped as reflection: %+v", edge)
		}
		if edge.Line == 6 && edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismTypeLookup) {
			reflection = true
		} else if edge.Line == 5 && basetypes.ToNodeFromID(edge.To).Name == "forName" {
			ordinary = true
		}
	}
	if !ordinary || !reflection {
		t.Fatalf("ordinary=%v reflection=%v", ordinary, reflection)
	}
}

// TestJavaShadowedClassReceiverIsNotReflection checks a value named Class.
func TestJavaShadowedClassReceiverIsNotReflection(t *testing.T) {
	src := []byte(`class Registry { String forName(String key) { return key; } }
class Use {
 void run(Registry Class) { Class.forName("Worker"); }
}`)
	result, err := NewJavaExtractor().Extract("Use.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Line != 3 {
			continue
		}
		if edge.Meta[basetypes.MetaDynamicMechanism] != nil {
			t.Fatalf("value named Class stamped as reflection: %+v", edge)
		}
		if basetypes.ToNodeFromID(edge.To).Name == "forName" {
			return
		}
	}
	t.Fatal("missing Class.forName value call")
}

// TestJavaImportedClassReceiverIsNotReflection checks a custom Class import.
func TestJavaImportedClassReceiverIsNotReflection(t *testing.T) {
	src := []byte(`import custom.Class;
class Use { void run() { Class.forName("Worker"); java.lang.Class.forName("Worker"); } }`)
	result, err := NewJavaExtractor().Extract("Use.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	ordinary, qualified := false, false
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		if edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismTypeLookup) {
			qualified = true
			continue
		}
		if edge.Meta[basetypes.MetaDynamicMechanism] != nil {
			t.Fatalf("custom Class import stamped as reflection: %+v", edge)
		}
		if basetypes.ToNodeFromID(edge.To).Name == "forName" {
			ordinary = true
		}
	}
	if !ordinary || !qualified {
		t.Fatalf("ordinary=%v qualified reflection=%v", ordinary, qualified)
	}
}

// TestJavaLocalClassReceiverIsNotReflection checks a same-file Class declaration.
func TestJavaLocalClassReceiverIsNotReflection(t *testing.T) {
	src := []byte(`class Class { static void forName(String key) {} }
class Use { void run() { Class.forName("Worker"); } }`)
	result, err := NewJavaExtractor().Extract("Use.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		if edge.Meta[basetypes.MetaDynamicMechanism] != nil {
			t.Fatalf("local Class stamped as reflection: %+v", edge)
		}
		if basetypes.ToNodeFromID(edge.To).Name == "forName" {
			return
		}
	}
	t.Fatal("missing local Class.forName call")
}
