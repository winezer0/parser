package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestSameLineCallsKeepDistinctSourceColumns(t *testing.T) {
	result, err := NewGoExtractor().Extract("main.go", []byte("package main\nfunc main() { run(); run() }\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	columns := make(map[int]struct{})
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "run" {
			continue
		}
		columns[edge.SourceCol] = struct{}{}
	}
	if len(columns) != 2 {
		t.Fatalf("same-line call columns = %#v, want two distinct occurrences", columns)
	}
}

// TestExtractCallEdges test call edge extraction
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

// TestGoTypeConversionIsNotCall verifies that built-in type conversions do not create call edges.
func TestGoTypeConversionIsNotCall(t *testing.T) {
	result, err := NewGoExtractor().Extract("test.go", []byte(`package main

func convert(value []byte) string { return string(value) }
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "string" {
			t.Fatalf("type conversion emitted a call edge: %s", edge.To)
		}
	}
}

// TestGoImportedSelectorCallIsFunction verifies package-qualified functions are not emitted as methods.
func TestGoImportedSelectorCallIsFunction(t *testing.T) {
	result, err := NewGoExtractor().Extract("test.go", []byte(`package main

import "fmt"

func main() { fmt.Println("hello") }
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "Println" || target.PkgName != "fmt" {
			continue
		}
		if target.NodeKind != basetypes.KindFunction {
			t.Fatalf("fmt.Println target kind = %q, want function", target.NodeKind)
		}
		if target.Method != "" {
			t.Fatalf("fmt.Println target method = %q, want empty", target.Method)
		}
		if target.IsResolved {
			t.Fatalf("fmt.Println import candidate must remain unresolved until resolver confirmation: target=%#v edge=%#v", target, edge)
		}
		if target.FilePath != "test.go" || target.StartLine != 5 {
			t.Fatalf("fmt.Println target location = %#v, want call-site location", target)
		}
		if target.Name != "Println" || edge.Meta[basetypes.MetaImportPath] != "fmt" || edge.Meta[basetypes.MetaImportLocalName] != "fmt" {
			t.Fatalf("fmt.Println import metadata = %#v", edge.Meta)
		}
		if _, exists := edge.Meta[basetypes.MetaImportedName]; exists {
			t.Fatalf("ordinary call must not carry imported_name: %#v", edge.Meta)
		}
		return
	}
	t.Fatal("expected fmt.Println call edge")
}

// TestExtractField test field extraction
func TestGoImportSource(t *testing.T) {
	tests := []struct {
		name       string
		importPath string
		want       basetypes.ModuleClass
	}{
		{name: "stdlib", importPath: "fmt", want: basetypes.ModuleStandardLibrary},
		{name: "stdlib subpackage", importPath: "net/http", want: basetypes.ModuleStandardLibrary},
		{name: "third party", importPath: "github.com/acme/sdk", want: basetypes.ModuleDependency},
		{name: "workspace internal", importPath: "myapp/internal/user", want: basetypes.ModuleUnknown},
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
	result, err := extractor.Run("test.go", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ModuleClass != basetypes.ModuleLocalProject {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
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

// TestExtractFunctionParams test function parameter node generation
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

// TestExtractReturnType test return value edge generation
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

// TestExtractThrowsEdge test throws edge generation (error returned)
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

// TestExtractTypeAlias ​​test type alias extraction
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

// TestExtractEmbeddedInterface tests the embedded interface edge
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
			if e.Meta[basetypes.MetaCompositionKind] != basetypes.CompositionKindEmbedded {
				t.Errorf("expected embedded composition metadata, got %v", e.Meta)
			}
			if e.Meta[basetypes.MetaPromotesMethods] != true {
				t.Errorf("expected method-promotion metadata, got %v", e.Meta)
			}
			if e.Meta[basetypes.MetaEmbeddedPointer] != false {
				t.Errorf("interface embedding must not be pointer-based, got %v", e.Meta)
			}
		}
	}
	if composeCount < 2 {
		t.Errorf("expected at least 2 compose edges, got %d", composeCount)
	}
}

// TestExtractGoroutineSpawnDisambiguate tests the method with the same name and will not bind it incorrectly (BUG-004)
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

// TestExtractGoroutineSpawnComprehensive table-driven test goroutine spawn disambiguation (BUG-004)
func TestExtractGoroutineSpawnComprehensive(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		wantType string // Expected bound receiver type (empty means it should remain unresolved)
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
			name: "generic_composite_receiver",
			src: `package main
type Box[T any] struct{}
func (b Box[T]) Run() {}
func main() { go Box[string]{}.Run() }
`,
			wantType: "Box[T]",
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

// TestExtractNewtype tests newtype inheritance edge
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

// TestExtractCompositeParamKeepsDeclaredType verifies the lightweight fallback for unnamed types.
func TestExtractCompositeParamKeepsDeclaredType(t *testing.T) {
	src := []byte(`package main

func Process(data []byte) error { return nil }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var param *basetypes.Node
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindParam && node.Name == "data" {
			param = node
			break
		}
	}
	if param == nil || param.Meta[basetypes.MetaDeclaredType] != "[]byte" {
		t.Fatalf("parameter declared type not preserved: %#v", param)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs && e.From == param.ID {
			t.Fatalf("unnamed composite type emitted typed_as edge: %#v", e)
		}
		if e.Kind == basetypes.EdgeComposes {
			t.Fatalf("parameter type emitted composes edge: %#v", e)
		}
	}
}

// TestCompositeParamTypes verifies lightweight parameter type bindings.
func TestCompositeParamTypes(t *testing.T) {
	tests := []struct {
		name             string
		src              string
		paramName        string
		wantTyped        string
		wantPkg          string
		wantDeclaredType string
		wantModifier     string
		wantPointerDepth int
	}{
		{
			name: "slice_of_byte", src: "package main\nfunc F(p []byte) {}", paramName: "p",
			wantDeclaredType: "[]byte",
		},
		{
			name: "pointer_to_user", src: "package main\nfunc F(p *User) {}", paramName: "p",
			wantTyped: "User", wantDeclaredType: "*User", wantModifier: "pointer", wantPointerDepth: 1,
		},
		{
			name: "qualified_pointer", src: "package main\nimport \"net/http\"\nfunc F(r *http.Request) {}", paramName: "r",
			wantTyped: "net/http.Request", wantPkg: "net/http", wantDeclaredType: "*http.Request", wantModifier: "pointer", wantPointerDepth: 1,
		},
		{
			name: "map_string_int", src: "package main\nfunc F(m map[string]int) {}", paramName: "m",
			wantDeclaredType: "map[string]int",
		},
		{
			name: "pointer_to_slice_byte", src: "package main\nfunc F(p *[]byte) {}", paramName: "p",
			wantDeclaredType: "*[]byte",
		},
		{
			name: "simple_type", src: "package main\nfunc F(s string) {}", paramName: "s",
			wantTyped: "string", wantDeclaredType: "string",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewGoExtractor()
			result, err := extractor.Extract("test.go", []byte(tt.src), nil)
			if err != nil {
				t.Fatal(err)
			}

			var param *basetypes.Node
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindParam && node.Name == tt.paramName {
					param = node
					break
				}
			}
			if param == nil {
				t.Fatalf("parameter %q not found", tt.paramName)
			}
			if got := param.Meta[basetypes.MetaDeclaredType]; got != tt.wantDeclaredType {
				t.Fatalf("declared type = %#v, want %q", got, tt.wantDeclaredType)
			}

			var typedAs *basetypes.Edge
			for _, e := range result.Edges {
				if e.Kind == basetypes.EdgeComposes {
					t.Fatalf("parameter type emitted unexpected composes edge: %s -> %s", e.From, e.To)
				}
				if e.Kind == basetypes.EdgeTypedAs && e.From == param.ID {
					typedAs = e
				}
			}
			if tt.wantTyped == "" {
				if typedAs != nil {
					t.Fatalf("unexpected typed_as edge: %#v", typedAs)
				}
				return
			}
			if typedAs == nil {
				t.Fatalf("typed_as edge to %q not found", tt.wantTyped)
			}
			target := basetypes.ToNodeFromID(typedAs.To)
			if target.Name != tt.wantTyped || target.PkgName != tt.wantPkg {
				t.Fatalf("typed_as target = name %q pkg %q, want name %q pkg %q", target.Name, target.PkgName, tt.wantTyped, tt.wantPkg)
			}
			if got := typedAs.Meta[basetypes.MetaDeclaredType]; got != tt.wantDeclaredType {
				t.Errorf("edge declared type = %#v, want %q", got, tt.wantDeclaredType)
			}
			if got := typedAs.Meta[basetypes.MetaTypeModifier]; got != nil && got != tt.wantModifier {
				t.Errorf("type modifier = %#v, want %q", got, tt.wantModifier)
			}
			if tt.wantModifier != "" && typedAs.Meta[basetypes.MetaTypeModifier] != tt.wantModifier {
				t.Errorf("type modifier = %#v, want %q", typedAs.Meta[basetypes.MetaTypeModifier], tt.wantModifier)
			}
			if tt.wantPointerDepth > 0 && typedAs.Meta[basetypes.MetaPointerDepth] != tt.wantPointerDepth {
				t.Errorf("pointer depth = %#v, want %d", typedAs.Meta[basetypes.MetaPointerDepth], tt.wantPointerDepth)
			}
		})
	}
}
