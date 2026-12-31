package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/cpp"
)

func TestExtractResolvedMethodCallEdgeForExplicitLocalType(t *testing.T) {
	src := []byte(`class User {
public:
    void ping(int times);
};

void User::ping(int times) {}

void run() {
    User user;
    user.ping(1);
}
`)

	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	funcID := findCppFuncNodeID(result, "run")
	methodID := findCppMethodNodeIDByArity(t, result, "User", "ping", -1)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcID && edge.To == methodID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			if edge.ArgCount == nil || !edge.ArgCount.Contains(1) {
				t.Fatalf("expected edge arg count 1, got %#v", edge.ArgCount)
			}
			return
		}
	}

	t.Fatal("expected resolved call edge from run to User.ping")
}

func TestExtractUnresolvedCallEdgeArgCount(t *testing.T) {
	src := []byte(`void run() {
    ping(1, 2);
}
`)

	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == findCppFuncNodeID(result, "run") && edge.To == (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "ping", Language: basetypes.LanguageCpp, IsResolved: false}.ToNodeID()) {
			if edge.ArgCount == nil || !edge.ArgCount.Contains(2) {
				t.Fatalf("expected unresolved edge arg count 2, got %#v", edge.ArgCount)
			}
			return
		}
	}

	t.Fatal("expected unresolved call edge from run to ping")
}

func TestExtractResolvedMethodCallEdgeForExplicitPointerLocalType(t *testing.T) {
	src := []byte(`class User {
public:
    void ping();
};

void User::ping() {}

void run() {
    User* ptr = new User;
    ptr->ping();
}
`)

	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	funcID := findCppFuncNodeID(result, "run")
	methodID := findCppMethodNodeIDByArity(t, result, "User", "ping", -1)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcID && edge.To == methodID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}

	t.Fatal("expected resolved call edge from run to User.ping")
}

func TestExtractResolvedMethodCallEdgeForQualifiedReceiver(t *testing.T) {
	src := []byte(`class User {
public:
    static void ping();
};

void User::ping() {}

void run() {
    User::ping();
}
`)

	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	funcID := findCppFuncNodeID(result, "run")
	methodID := findCppMethodNodeIDByArity(t, result, "User", "ping", -1)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcID && edge.To == methodID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}

	t.Fatal("expected resolved qualified call edge from run to User.ping")
}

func TestExtractResolvedMethodCallEdgeForStaticFactoryChainReceiver(t *testing.T) {
	src := []byte(`class User {
public:
    void ping();
};

class Factory {
public:
    static User Build();
};

User Factory::Build() { return User(); }
void User::ping() {}

void run() {
    Factory::Build().ping();
}
`)

	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	funcID := findCppFuncNodeID(result, "run")
	methodID := findCppMethodNodeIDByArity(t, result, "User", "ping", -1)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcID && edge.To == methodID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}

	t.Fatal("expected resolved static chained call edge from run to User.ping")
}

func TestCppCallHelpersForExplicitLocalType(t *testing.T) {
	src := []byte(`class User {
public:
    void ping() {}
};

void run() {
    User user;
    User* ptr;
    user.ping();
    ptr->ping();
}
`)
	tree, err := prequery.ParseFile(src, cpp.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	root := tree.RootNode()

	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	context := newCppDeclarationContext(root, src, result)
	walkCppFieldExpressions(root, func(node *tsitter.Node) {
		receiver := cppFieldExpressionReceiverNode(node)
		want := ""
		if receiver.Content(src) == "user" {
			want = "User"
		}
		if got := context.valueType(receiver, 0); got != want {
			t.Fatalf("receiver %s type=%q want=%q", receiver.Content(src), got, want)
		}
	})
}

func TestExtractResolvedMethodCallEdgePrefersMatchingArity(t *testing.T) {
	src := []byte(`class User {
public:
    void ping();
    void ping(int times);
};

void User::ping() {}
void User::ping(int times) {}

void run() {
    User user;
    user.ping(3);
}
`)

	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	funcID := findCppFuncNodeID(result, "run")
	methodID := findCppMethodNodeIDByArity(t, result, "User", "ping", 1)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcID && edge.To == methodID {
			if edge.Meta[basetypes.MetaReceiverType] != "User" {
				t.Fatalf("expected receiver_type User, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}

	t.Fatal("expected resolved overloaded call edge from run to User.ping(int)")
}

// TestCppSameArityOverloadsRemainUnresolved checks ambiguous local method candidates.
func TestCppSameArityOverloadsRemainUnresolved(t *testing.T) {
	const source = `class Box { public: int convert(double value); int convert(int value); };
int run(Box box, int value) { return box.convert(value); }`
	result, err := NewCppExtractor().Extract("overload.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := findCppFuncNodeID(result, "run")
	if owner == "" {
		t.Fatal("missing run function")
	}
	calls := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.From != owner || edge.Line != 2 {
			continue
		}
		calls++
		if result.EdgeTargetIdentity(edge).IsResolved {
			t.Errorf("ambiguous convert call resolved to %q", edge.To)
		}
	}
	if calls != 1 {
		t.Fatalf("convert calls=%d, want one", calls)
	}
}

func TestExtractStaticMethodIsStaticMeta(t *testing.T) {
	src := []byte(`class Foo {
public:
    static void bar() {}
    void baz() {}
};
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var barStatic, bazStatic *bool
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindMethod {
			continue
		}
		switch n.Name {
		case "bar":
			isStatic, _ := n.Meta[basetypes.MetaIsStatic].(bool)
			barStatic = &isStatic
		case "baz":
			isStatic, _ := n.Meta[basetypes.MetaIsStatic].(bool)
			bazStatic = &isStatic
		}
	}
	if barStatic == nil {
		t.Fatal("expected method node 'bar' not found")
	}
	if !*barStatic {
		t.Fatal("expected 'bar' to have is_static=true")
	}
	if bazStatic == nil {
		t.Fatal("expected method node 'baz' not found")
	}
	if *bazStatic {
		t.Fatal("expected 'baz' to have is_static=false (no meta key or false)")
	}
}

func TestExtractNewExpressionCallEdge(t *testing.T) {
	src := []byte(`class Foo {
public:
    Foo(int a, int b);
};
void run() {
    Foo* f = new Foo(1, 2);
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	funcID := findCppFuncNodeID(result, "run")
	typeID := findCppTypeNodeID(result, "Foo")
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == funcID && edge.To == typeID {
			if edge.ArgCount == nil || !edge.ArgCount.Contains(2) {
				t.Fatalf("expected new expression arg count 2, got %#v", edge.ArgCount)
			}
			if edge.Meta[basetypes.MetaReceiverType] != "Foo" {
				t.Fatalf("expected receiver_type Foo, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected call edge from run to new Foo")
}

func TestExtractNewExpressionCallEdgeWithArgCount(t *testing.T) {
	src := []byte(`class Foo {
public:
    Foo();
};
void run() {
    Foo* f = new Foo();
    Foo* g = new Foo(1, 2, 3);
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	funcID := findCppFuncNodeID(result, "run")
	typeID := findCppTypeNodeID(result, "Foo")
	var foundZeroArg, foundThreeArg bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.From != funcID {
			continue
		}
		if edge.To == typeID {
			if edge.ArgCount != nil && edge.ArgCount.Contains(0) {
				foundZeroArg = true
			}
			if edge.ArgCount != nil && edge.ArgCount.Contains(3) {
				foundThreeArg = true
			}
		}
	}
	if !foundZeroArg {
		t.Fatal("expected constructor call with 0 args")
	}
	if !foundThreeArg {
		t.Fatal("expected constructor call with 3 args")
	}
}

func findCppFuncNodeID(result *basetypes.ExtractionResult, name string) string {
	for _, n := range result.Nodes {
		if n != nil && n.Kind == basetypes.KindFunction && n.Name == name {
			return n.ID
		}
	}
	return ""
}

func findCppTypeNodeID(result *basetypes.ExtractionResult, name string) string {
	for _, n := range result.Nodes {
		if n != nil && n.Kind == basetypes.KindType && n.Name == name {
			return n.ID
		}
	}
	return ""
}

func findCppMethodNodeIDByArity(t *testing.T, result *basetypes.ExtractionResult, receiver, methodName string, arity int) string {
	t.Helper()
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindMethod || node.Name != methodName {
			continue
		}
		if node.Meta[basetypes.MetaReceiver] != receiver {
			continue
		}
		params, _ := node.Meta[basetypes.MetaParams].([]string)
		if arity < 0 || len(params) == arity {
			return node.ID
		}
	}
	t.Fatalf("expected method node %s.%s with arity %d", receiver, methodName, arity)
	return ""
}
