package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractCallEdges 测试调用边提取
func TestExtractCallEdges(t *testing.T) {
	src := []byte(`package main

import "fmt"

func main() { fmt.Println("hello") }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasCallEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			hasCallEdge = true
			break
		}
	}
	if !hasCallEdge {
		t.Error("expected call edge not found")
	}
}

// TestExtractField 测试字段提取
func TestGoImportSource(t *testing.T) {
	tests := []struct {
		name       string
		importPath string
		want       string
	}{
		{name: "stdlib", importPath: "fmt", want: basetypes.SourceStd},
		{name: "stdlib subpackage", importPath: "net/http", want: basetypes.SourceStd},
		{name: "third party", importPath: "github.com/acme/sdk", want: basetypes.SourceDep},
		{name: "workspace internal", importPath: "myapp/internal/user", want: basetypes.SourceImport},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := goImportSource(tt.importPath); got != tt.want {
				t.Fatalf("goImportSource(%q) = %q, want %q", tt.importPath, got, tt.want)
			}
		})
	}
}

func TestGoImportSourceFromParserContext(t *testing.T) {
	src := []byte(`package main

import "myapp/internal/user"
`)
	extractor := NewGoExtractor()
	pc := &basetypes.ParserContext{
		Module: &basetypes.ModuleContext{
			WorkspacePkgs: map[string]bool{"myapp/internal/user": true},
		},
	}
	result, err := extractor.RunWithContext("test.go", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeImports {
			if edge.Source != basetypes.SourceLocal {
				t.Fatalf("import edge Source = %q, want %q", edge.Source, basetypes.SourceLocal)
			}
			return
		}
	}
	t.Fatal("expected import edge not found")
}

func TestExtractField(t *testing.T) {
	src := []byte(`package main

type User struct {
	Name string
	Age  int
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldCount := 0
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			fieldCount++
		}
	}
	if fieldCount < 2 {
		t.Errorf("expected at least 2 field nodes, got %d", fieldCount)
	}
}

// TestExtractFunctionParams 测试函数参数节点生成
func TestExtractFunctionParams(t *testing.T) {
	src := []byte(`package main

func Add(a, b int) int { return a + b }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	paramCount := 0
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam {
			paramCount++
		}
	}
	if paramCount < 2 {
		t.Errorf("expected at least 2 param nodes, got %d", paramCount)
	}
}

// TestExtractReturnType 测试返回值边生成
func TestExtractReturnType(t *testing.T) {
	src := []byte(`package main

func GetName() string { return "name" }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasReturnEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReturns {
			hasReturnEdge = true
			break
		}
	}
	if !hasReturnEdge {
		t.Error("expected return type edge not found")
	}
}

// TestExtractThrowsEdge 测试 throws 边生成（error 返回）
func TestExtractThrowsEdge(t *testing.T) {
	src := []byte(`package main

func DoWork() error { return nil }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasThrowsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeThrows {
			hasThrowsEdge = true
			break
		}
	}
	if !hasThrowsEdge {
		t.Error("expected throws edge not found")
	}
}

// TestExtractTypeAlias 测试类型别名提取
func TestExtractTypeAlias(t *testing.T) {
	src := []byte(`package main

type MyInt = int
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var aliasNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "MyInt" {
			aliasNode = n
			break
		}
	}
	if aliasNode == nil {
		t.Fatal("expected alias node 'MyInt' not found")
	}

	hasAliasEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeAliases {
			hasAliasEdge = true
			break
		}
	}
	if !hasAliasEdge {
		t.Error("expected alias edge not found")
	}
}

// TestExtractEmbeddedInterface 测试嵌入接口边
func TestExtractEmbeddedInterface(t *testing.T) {
	src := []byte(`package main

type Reader interface { Read() }
type Writer interface { Write() }
type ReadWriter interface {
	Reader
	Writer
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	composeCount := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeComposes {
			composeCount++
		}
	}
	if composeCount < 2 {
		t.Errorf("expected at least 2 compose edges, got %d", composeCount)
	}
}

// TestExtractGoroutineSpawnDisambiguate 测试同名方法不会错误绑定（BUG-004）
func TestExtractGoroutineSpawnDisambiguate(t *testing.T) {
	src := []byte(`package main

type A struct{}
type B struct{}

func (a A) Run() {}
func (b B) Run() {}

func main() {
	b := B{}
	go b.Run()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find B.Run() method node
	var bRunNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "Run" && n.TypeName == "B" {
			bRunNode = n
			break
		}
	}
	if bRunNode == nil {
		t.Fatal("expected B.Run() method node not found")
	}

	// Verify spawn edge points to B.Run() not A.Run()
	var spawnEdge *basetypes.Edge
	for i := range result.Edges {
		e := result.Edges[i]
		if e.Kind == basetypes.EdgeSpawns {
			spawnEdge = e
			break
		}
	}
	if spawnEdge == nil {
		t.Fatal("expected spawn edge not found")
	}
	if spawnEdge.To != bRunNode.ID {
		t.Errorf("spawn edge should point to B.Run(), got %q (want %q)", spawnEdge.To, bRunNode.ID)
	}
}

// TestExtractGoroutineSpawnComprehensive 表驱动测试 goroutine spawn 消歧（BUG-004）
func TestExtractGoroutineSpawnComprehensive(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		wantType string // 期望绑定的 receiver type（空表示应 unresolved）
	}{
		{
			name: "same_method_name_different_types",
			src: `package main
type A struct{}
type B struct{}
func (a A) Run() {}
func (b B) Run() {}
func main() { b := B{}; go b.Run() }
`,
			wantType: "B",
		},
		{
			name: "pointer_receiver",
			src: `package main
type A struct{}
type B struct{}
func (a *A) Run() {}
func (b *B) Run() {}
func main() { b := &B{}; go b.Run() }
`,
			wantType: "B",
		},
		{
			name: "cross_pkg_collision",
			src: `package main
import "pkg"
type Local struct{}
func (l Local) Invoke() {}
func main() { l := Local{}; go l.Invoke() }
`,
			wantType: "Local",
		},
		{
			name: "unknown_receiver_unresolved",
			src: `package main
func main() {
	var x interface{}
	go x.Method()
}
`,
			wantType: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			extractor := NewGoExtractor()
			result, err := extractor.Extract("test.go", []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			var spawnEdge *basetypes.Edge
			for i := range result.Edges {
				e := result.Edges[i]
				if e.Kind == basetypes.EdgeSpawns {
					spawnEdge = e
					break
				}
			}
			if tc.wantType == "" {
				// Expect unresolved (UNRS:: prefix or non-canonical)
				if spawnEdge != nil && strings.HasPrefix(spawnEdge.To, "NODE::") {
					t.Errorf("expected unresolved spawn, got resolved: %s", spawnEdge.To)
				}
				return
			}
			if spawnEdge == nil {
				t.Fatal("expected spawn edge not found")
			}
			// Verify the spawn edge points to a method with the expected receiver type
			var targetNode *basetypes.Node
			for i := range result.Nodes {
				n := result.Nodes[i]
				if n.ID == spawnEdge.To {
					targetNode = n
					break
				}
			}
			if targetNode == nil {
				t.Fatalf("spawn target node not found for ID %q", spawnEdge.To)
			}
			if targetNode.TypeName != tc.wantType {
				t.Errorf("spawn should bind to %s.%s, got %s", tc.wantType, targetNode.Name, targetNode.TypeName)
			}
		})
	}
}

// TestExtractNewtype 测试 newtype 继承边
func TestExtractNewtype(t *testing.T) {
	src := []byte(`package main

type MyString string
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasExtendsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeExtends {
			hasExtendsEdge = true
			break
		}
	}
	if !hasExtendsEdge {
		t.Error("expected extends edge for newtype not found")
	}
}

// TestExtractParamTypeEdge 测试参数类型边（使用 ToNode）
func TestExtractParamTypeEdge(t *testing.T) {
	src := []byte(`package main

func Process(data []byte) error { return nil }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasTypedAsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs {
			hasTypedAsEdge = true
			break
		}
	}
	if !hasTypedAsEdge {
		t.Error("expected typed_as edge not found")
	}
}

// TestCompositeParamTypes 测试复合参数类型的 typed_as + composes 边
func TestCompositeParamTypes(t *testing.T) {
	tests := []struct {
		name         string
		src          string
		wantTyped    string   // 期望 typed_as 的目标类型名
		wantComposes []string // 期望 composes 边的目标类型名（无序）
	}{
		{
			name:         "slice_of_byte",
			src:          `package main\nfunc F(p []byte) {}`,
			wantTyped:    "slice",
			wantComposes: []string{"byte"},
		},
		{
			name:         "pointer_to_user",
			src:          "package main\nfunc F(p *User) {}",
			wantTyped:    "pointer",
			wantComposes: []string{"User"},
		},
		{
			name:         "map_string_int",
			src:          "package main\nfunc F(m map[string]int) {}",
			wantTyped:    "map",
			wantComposes: []string{"string", "int"},
		},
		{
			name:         "pointer_to_slice_byte",
			src:          "package main\nfunc F(p *[]byte) {}",
			wantTyped:    "pointer",
			wantComposes: []string{"slice", "byte"},
		},
		{
			name:         "simple_type_still_works",
			src:          "package main\nfunc F(s string) {}",
			wantTyped:    "string",
			wantComposes: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewGoExtractor()
			result, err := extractor.Extract("test.go", []byte(tt.src), nil)
			if err != nil {
				t.Fatal(err)
			}

			// 收集 typed_as 和 composes 边
			var typedAsTargets []string
			var composesTargets []string
			for _, e := range result.Edges {
				if e.Kind == basetypes.EdgeTypedAs {
					toNode := basetypes.ParseToNode(e.To)
					typedAsTargets = append(typedAsTargets, toNode.Name)
				}
				if e.Kind == basetypes.EdgeComposes {
					toNode := basetypes.ParseToNode(e.To)
					composesTargets = append(composesTargets, toNode.Name)
				}
			}

			// 验证 typed_as
			found := false
			for _, target := range typedAsTargets {
				if target == tt.wantTyped {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("typed_as to %q not found, got %v", tt.wantTyped, typedAsTargets)
			}

			// 验证 composes
			if tt.wantComposes != nil {
				for _, want := range tt.wantComposes {
					found = false
					for _, got := range composesTargets {
						if got == want {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("composes to %q not found, got %v", want, composesTargets)
					}
				}
				// 验证 composes 数量一致
				if len(composesTargets) != len(tt.wantComposes) {
					t.Errorf("expected %d composes edges, got %d: %v", len(tt.wantComposes), len(composesTargets), composesTargets)
				}
			} else {
				// 简单类型不应有 composes 边
				for _, e := range result.Edges {
					if e.Kind == basetypes.EdgeComposes {
						t.Errorf("unexpected composes edge for simple type: %v -> %v", e.From, e.To)
					}
				}
			}
		})
	}
}
