package cpp

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppOperatorOverload 测试运算符重载函数节点
func TestCppOperatorOverload(t *testing.T) {
	src := []byte(`struct S {
  S operator+(const S& other);
};

S S::operator+(const S& other) {
  S result;
  return result;
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "operator+" {
			found = true
			if n.Meta == nil || n.Meta["is_operator"] != true {
				t.Fatalf("expected is_operator meta on operator+ node")
			}
			break
		}
	}
	if !found {
		t.Fatal("expected KindFunction node for operator+")
	}
}

// TestCppOperatorCallOperator 测试 operator() 调用
func TestCppOperatorCallOperator(t *testing.T) {
	src := []byte(`struct F {
  int operator()(int x) { return x * 2; }
};

int main() {
  F f;
  int r = f(42);
  return r;
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	var foundOp bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "operator()" {
			foundOp = true
			break
		}
	}
	if !foundOp {
		t.Fatal("expected KindFunction node for operator()")
	}
}

// TestCppOperatorStream 测试 operator<< 流运算符
func TestCppOperatorStream(t *testing.T) {
	src := []byte(`struct S {
  int value;
};

void operator<<(ostream& os, const S& s) {
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && strings.Contains(n.Name, "operator<<") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected KindFunction node for operator<<")
	}
}

// TestCppQtObject 测试 Qt Q_OBJECT 类标记
func TestCppQtObject(t *testing.T) {
	src := []byte(`class MyWidget {
  Q_OBJECT
public:
  void doSomething();
};
`)
	result, err := NewCppExtractor().Extract("test.h", src)
	if err != nil {
		t.Fatal(err)
	}
	var hasQt bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "MyWidget" {
			if n.Meta != nil {
				v, _ := n.Meta[basetypes.MetaQtObject].(bool)
				hasQt = v
			}
			break
		}
	}
	if !hasQt {
		t.Fatal("expected MyWidget to have qt_object=true meta")
	}
}

// TestCppQtSignal 测试 Qt emit 信号调用检测
func TestCppQtSignal(t *testing.T) {
	src := []byte(`class Emitter : public QObject {
  Q_OBJECT
signals:
  void valueChanged(int v);
public:
  void setValue(int v) {
    emit valueChanged(v);
  }
};
`)
	result, err := NewCppExtractor().Extract("test.h", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits {
			if e.Meta != nil && e.Meta[basetypes.MetaVia] == basetypes.ViaQtSignal {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeEmits for Qt signal emission")
	}
}

func TestCppQtNoSignal(t *testing.T) {
	src := []byte(`void handler() {
  process(42);
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits && e.Meta != nil && e.Meta[basetypes.MetaVia] == basetypes.ViaQtSignal {
			t.Fatalf("unexpected Qt signal edge for non-emit call: %s", e.To)
		}
	}
}

func TestCppFunctionShapeParams(t *testing.T) {
	src := []byte(`int add(int a, int b) { return a + b; }
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "add" {
			if n.Meta == nil {
				t.Fatal("expected Meta on add function")
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok {
				t.Fatal("expected MetaParams on add function")
			}
			if len(params) != 2 || params[0] != "a" || params[1] != "b" {
				t.Fatalf("expected params [a b], got %v", params)
			}
			ret, ok := n.Meta[basetypes.MetaReturnType].(string)
			if !ok || !strings.Contains(ret, "int") {
				t.Fatalf("expected return_type containing 'int', got %v", ret)
			}
			return
		}
	}
	t.Fatal("expected function node 'add'")
}

// TestCppFunctionShapeComplexParams 测试复杂参数类型签名
func TestCppFunctionShapeComplexParams(t *testing.T) {
	src := []byte(`void process(const std::string& name, int* count) {
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && strings.Contains(n.Name, "process") {
			if n.Meta == nil {
				t.Fatal("expected Meta on process function")
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) < 2 {
				t.Fatalf("expected at least 2 params, got %v", params)
			}
			if params[0] != "name" || params[len(params)-1] != "count" {
				t.Fatalf("expected params [name count], got %v", params)
			}
			return
		}
	}
	t.Fatal("expected function node for process")
}

// TestCppFunctionShapeReturnType 测试返回类型提取
func TestCppFunctionShapeReturnType(t *testing.T) {
	src := []byte(`int getName(int id) {
  return id;
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && strings.Contains(n.Name, "getName") {
			if n.Meta == nil {
				t.Fatal("expected Meta on getName function")
			}
			ret, ok := n.Meta[basetypes.MetaReturnType].(string)
			if !ok {
				t.Fatal("expected MetaReturnType on getName function")
			}
			if !strings.Contains(ret, "int") {
				t.Fatalf("expected return_type containing 'int', got %v", ret)
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) < 1 || params[0] != "id" {
				t.Fatalf("expected param 'id', got %v", params)
			}
			return
		}
	}
	t.Fatal("expected function node for getName")
}
