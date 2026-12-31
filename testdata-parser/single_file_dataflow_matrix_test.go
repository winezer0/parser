package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgevalidation"
)

// TestSingleFileEdgeSemanticMatrix validates every generated edge, not only the
// data-flow edges covered by the focused matrices below. This is intentionally
// a parser-local test: unresolved endpoints are allowed, while resolved
// endpoints must agree with the node kind encoded by ToNode.
func TestSingleFileEdgeSemanticMatrix(t *testing.T) {
	cases := []struct {
		name string
		path string
		src  string
	}{
		{name: "c", path: "sample.c", src: "typedef struct { int value; } Box;\nint source(int x) { return x; }\nvoid run(Box *box) { box->value = source(box->value); }\n"},
		{name: "cpp", path: "sample.cpp", src: "class Box { public: int value; };\nint source(int x) { return x; }\nvoid run(Box &box) { box.value = source(box.value); }\n"},
		{name: "csharp", path: "Sample.cs", src: "class Box { public int Value; }\nclass Sample { int Source(int x) { return x; } void Run(Box box) { box.Value = Source(box.Value); } }\n"},
		{name: "go", path: "sample.go", src: "package p\ntype Box struct { Value int }\nfunc source(x int) int { return x }\nfunc run(box *Box) { box.Value = source(box.Value) }\n"},
		{name: "java", path: "Sample.java", src: "class Box { int value; }\nclass Sample { int source(int x) { return x; } void run(Box box) { box.value = source(box.value); } }\n"},
		{name: "javascript", path: "sample.js", src: "class Box { constructor() { this.value = 0; } }\nfunction source(x) { return x; }\nfunction run(box) { box.value = source(box.value); }\n"},
		{name: "kotlin", path: "Sample.kt", src: "class Box(var value: Int)\nfun source(x: Int): Int = x\nfun run(box: Box) { box.value = source(box.value) }\n"},
		{name: "php", path: "sample.php", src: "<?php class Box { public $value; } function source($x) { return $x; } function run($box) { $box->value = source($box->value); }\n"},
		{name: "python", path: "sample.py", src: "class Box:\n    def __init__(self):\n        self.value = 0\ndef source(x):\n    return x\ndef run(box):\n    box.value = source(box.value)\n"},
		{name: "rust", path: "sample.rs", src: "struct Box { value: i32 }\nfn source(x: i32) -> i32 { x }\nfn run(box_: &mut Box) { box_.value = source(box_.value); }\n"},
		{name: "typescript", path: "sample.ts", src: "class Box { value = 0; }\nfunction source(x: number): number { return x; }\nfunction run(box: Box) { box.value = source(box.value); }\n"},
	}

	registry := newTestRegistry(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok {
				t.Fatalf("language not detected for %s", tc.path)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("extractor not registered for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			if result == nil || len(result.Edges) == 0 {
				t.Fatalf("expected edges for semantic matrix fixture")
			}
			assertEdgeSemanticContracts(t, result, tc.path)
		})
	}
}

// TestSingleFileArgOfMatrix checks the parser-owned part of argument flow.
// Cross-file binding is intentionally out of scope and remains resolver work.
func TestSingleFileArgOfMatrix(t *testing.T) {
	cases := []struct {
		name string
		path string
		src  string
	}{
		{name: "c", path: "sample.c", src: "void sink(int x) {}\nvoid run() { int value = 1; sink(value); }\n"},
		{name: "cpp", path: "sample.cpp", src: "void sink(int x) {}\nvoid run() { int value = 1; sink(value); }\n"},
		{name: "csharp", path: "Test.cs", src: "public class Test {\n    public int Add(int a, int b) {\n        return a + b;\n    }\n    public void Run() {\n        int result = Add(10, 20);\n    }\n}\n"},
		{name: "go", path: "sample.go", src: "package p\nfunc sink(x int) {}\nfunc run() { value := 1; sink(value) }\n"},
		{name: "java", path: "Test.java", src: "public class Test {\n    public int add(int a, int b) {\n        return a + b;\n    }\n    public void run() {\n        int result = add(10, 20);\n    }\n}\n"},
		{name: "javascript", path: "sample.js", src: "function sink(x) {}\nfunction run() { const value = 1; sink(value); }\n"},
		{name: "kotlin", path: "Sample.kt", src: "fun sink(x: Int) {}\nfun run() { val value = 1; sink(value) }\n"},
		{name: "php", path: "sample.php", src: "<?php function sink($x) {} function run() { $value = 1; sink($value); }\n"},
		{name: "python", path: "sample.py", src: "def sink(x):\n    pass\ndef run():\n    value = 1\n    sink(value)\n"},
		{name: "rust", path: "sample.rs", src: "fn sink(x: i32) {}\nfn run() { let value = 1; sink(value); }\n"},
		{name: "typescript", path: "sample.ts", src: "function sink(x: number) {}\nfunction run() { const value = 1; sink(value); }\n"},
	}

	registry := newTestRegistry(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok {
				t.Fatalf("language not detected for %s", tc.path)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("extractor not registered for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeArgOf {
					continue
				}
				found++
				if edge.Meta == nil {
					t.Fatalf("arg_of edge has no metadata: %#v", edge)
				}
				index, indexOK := edge.Meta[basetypes.MetaArgIndex].(int)
				position, positionOK := edge.Meta[basetypes.MetaArgIndex].(int)
				if !indexOK || !positionOK || index != position || position < 0 {
					t.Fatalf("arg_of edge has invalid argument position: %#v", edge.Meta)
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.NodeKind != basetypes.KindFunction && target.NodeKind != basetypes.KindMethod && target.NodeKind != basetypes.KindType && target.NodeKind != basetypes.KindParam {
					t.Fatalf("arg_of target kind = %q, edge=%#v", target.NodeKind, edge)
				}
			}
			if found == 0 {
				t.Fatalf("no arg_of edge in single-file call fixture; nodes=%d edges=%d", len(result.Nodes), len(result.Edges))
			}
		})
	}
}

func TestSingleFileReturnsToMatrix(t *testing.T) {
	cases := []struct {
		name string
		path string
		src  string
	}{
		{name: "c", path: "sample.c", src: "int source() { return 1; }\nvoid driver() { int value = source(); }\n"},
		{name: "cpp", path: "sample.cpp", src: "int source() { return 1; }\nvoid driver() { int value = source(); }\n"},
		{name: "csharp", path: "Test.cs", src: "public class Test {\n    public int Source() {\n        return 1;\n    }\n    public void Driver() {\n        int value = Source();\n    }\n}\n"},
		{name: "go", path: "sample.go", src: "package p\nfunc source() int { return 1 }\nfunc driver() { value := source() }\n"},
		{name: "java", path: "Test.java", src: "public class Test {\n    public int source() {\n        return 1;\n    }\n    public void driver() {\n        int value = source();\n    }\n}\n"},
		{name: "javascript", path: "sample.js", src: "function source() { return 1; }\nfunction driver() { const value = source(); }\n"},
		{name: "kotlin", path: "Test.kt", src: "fun source(): Int { return 1 }\nfun driver() { val value = source() }\n"},
		{name: "php", path: "sample.php", src: "<?php function source() { return 1; } function driver() { $value = source(); }\n"},
		{name: "python", path: "sample.py", src: "def source():\n    return 1\ndef driver():\n    value = source()\n"},
		{name: "rust", path: "sample.rs", src: "fn source() -> i32 { return 1; }\nfn driver() { let value = source(); }\n"},
		{name: "typescript", path: "sample.ts", src: "function source(): number { return 1; }\nfunction driver() { const value = source(); }\n"},
	}

	registry := newTestRegistry(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok {
				t.Fatalf("language not detected for %s", tc.path)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("extractor not registered for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeReturnsTo {
					continue
				}
				found++
				if err := edgevalidation.Validate(result, edge); err != nil {
					t.Fatalf("invalid returns_to edge: %v", err)
				}
			}
			if found == 0 {
				t.Fatalf("no returns_to edge in identity fixture; nodes=%d edges=%d", len(result.Nodes), len(result.Edges))
			}
		})
	}
}

// TestSingleFileAccessMatrix enforces the shared access rule: assignments emit writes,
// value reads emit reads, and both edges originate from the enclosing callable.
func TestSingleFileAccessMatrix(t *testing.T) {
	cases := []struct {
		name string
		path string
		src  string
	}{
		{name: "c", path: "sample.c", src: "typedef struct { int value; } Box;\nvoid run(Box *box, int input) { box->value = input; input = box->value; }\n"},
		{name: "cpp", path: "sample.cpp", src: "class User { public: int age; };\nvoid run() { User user; user.age = 1; int value = user.age; }\n"},
		{name: "csharp", path: "Test.cs", src: "public class User { private string name; public string GetName() { return this.name; } public void SetName(string value) { this.name = value; } }\n"},
		{name: "go", path: "sample.go", src: "package p\ntype Server struct { Port int; Addr string }\nfunc (s *Server) SetPort(p int) { s.Port = p; s.Addr += \"x\" }\nfunc (s *Server) Snapshot() int { return s.Port }\n"},
		{name: "java", path: "Test.java", src: "public class User { private String name; public String getName() { return this.name; } public void setName(String value) { this.name = value; } }\n"},
		{name: "javascript", path: "sample.js", src: "class Box { value = 0; }\nfunction run(box, input) { box.value = input; input = box.value; }\n"},
		{name: "kotlin", path: "sample.kt", src: "class Box(var value: Int)\nfun run(box: Box, input: Int) { box.value = input; val copy = box.value }\n"},
		{name: "php", path: "sample.php", src: "<?php class Box { public $value; } function run($box, $input) { $box->value = $input; $input = $box->value; }\n"},
		{name: "python", path: "sample.py", src: "class Box:\n    def __init__(self):\n        self.value = 0\n    def run(self, input):\n        self.value = input\n        input = self.value\n"},
		{name: "rust", path: "sample.rs", src: "struct Box { value: i32 }\nfn run(box_: &mut Box, input: i32) { box_.value = input; let copy = box_.value; }\n"},
		{name: "typescript", path: "sample.ts", src: "class Box { value = 0; }\nfunction run(box: Box, input: number) { box.value = input; input = box.value; }\n"},
	}

	registry := newTestRegistry(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok {
				t.Fatalf("language not detected for %s", tc.path)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("extractor not registered for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			var reads, writes int
			for _, edge := range result.Edges {
				if edge == nil || (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) {
					continue
				}
				from := basetypes.ToNodeFromID(edge.From)
				to := basetypes.ToNodeFromID(edge.To)
				if from.NodeKind != basetypes.KindFunction && from.NodeKind != basetypes.KindMethod && from.NodeKind != basetypes.KindClosure {
					t.Fatalf("access edge source kind = %q, edge=%#v", from.NodeKind, edge)
				}
				if to.NodeKind != basetypes.KindField && to.NodeKind != basetypes.KindVariable && to.NodeKind != basetypes.KindLocal && to.NodeKind != basetypes.KindParam {
					t.Fatalf("access edge target kind = %q, edge=%#v", to.NodeKind, edge)
				}
				if edge.Kind == basetypes.EdgeReads {
					reads++
				} else {
					writes++
				}
			}
			if reads == 0 || writes == 0 {
				t.Fatalf("expected both reads and writes, got reads=%d writes=%d; nodes=%d edges=%d", reads, writes, len(result.Nodes), len(result.Edges))
			}
		})
	}
}

// TestSingleFileGenericConstraintMatrix checks that language-specific constraints remain visible
// as generic parameter metadata and typed_as edges without attempting cross-file resolution.
func TestSingleFileGenericConstraintMatrix(t *testing.T) {
	cases := []struct {
		name          string
		path          string
		src           string
		minBoundCount int
	}{
		{name: "go", path: "sample.go", src: "package p\nfunc identity[T interface{ ~int | ~string }](value T) T { return value }\n", minBoundCount: 2},
		{name: "java", path: "Sample.java", src: "class Sample { <T extends Number> T identity(T value) { return value; } }\n", minBoundCount: 1},
		{name: "csharp", path: "Sample.cs", src: "class Sample { T Identity<T>(T value) where T : class { return value; } }\n", minBoundCount: 0},
		{name: "cpp", path: "sample.cpp", src: "template<typename T> requires Sortable<T> T identity(T value) { return value; }\n", minBoundCount: 1},
		{name: "rust", path: "sample.rs", src: "fn identity<T: Clone + Send>(value: T) -> T { value }\n", minBoundCount: 2},
		{name: "typescript", path: "sample.ts", src: "function identity<T extends Record<string, unknown>>(value: T): T { return value; }\n", minBoundCount: 1},
	}

	registry := newTestRegistry(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok {
				t.Fatalf("language not detected for %s", tc.path)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("extractor not registered for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			var genericID string
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindGenericParam && node.Name == "T" {
					genericID = node.ID
					break
				}
			}
			if genericID == "" {
				t.Fatalf("expected generic parameter T; nodes=%d edges=%d", len(result.Nodes), len(result.Edges))
			}
			var typedAs bool
			boundCount := 0
			for _, edge := range result.Edges {
				if edge == nil || edge.From != genericID || edge.Kind != basetypes.EdgeTypedAs {
					continue
				}
				if basetypes.ToNodeFromID(edge.To).NodeKind == basetypes.KindType {
					typedAs = true
					boundCount++
				}
			}
			if tc.minBoundCount > 0 && !typedAs {
				t.Fatalf("generic parameter T has no typed_as edge")
			}
			if tc.minBoundCount == 0 && typedAs {
				t.Fatalf("non-nominal generic constraint emitted typed_as edge")
			}
			if boundCount < tc.minBoundCount {
				t.Fatalf("generic parameter T typed_as edges = %d, want at least %d", boundCount, tc.minBoundCount)
			}
		})
	}
}

func TestSingleFileClosureMatrix(t *testing.T) {
	cases := []struct {
		name string
		path string
		src  string
	}{
		{name: "go", path: "sample.go", src: "package p\nfunc run(prefix string) func(string) string { return func(value string) string { return prefix + value } }\n"},
		{name: "javascript", path: "sample.js", src: "function run(prefix) { const fn = (value) => prefix + value; return fn; }\n"},
		{name: "kotlin", path: "sample.kt", src: "fun run(prefix: String): (String) -> String { return { value -> prefix + value } }\n"},
		{name: "php", path: "sample.php", src: "<?php function run($prefix) { $fn = function($value) use ($prefix) { return $prefix . $value; }; return $fn; }\n"},
		{name: "python", path: "sample.py", src: "def run(prefix):\n    fn = lambda value: prefix + value\n    return fn\n"},
		{name: "typescript", path: "sample.ts", src: "function run(prefix: string) { const fn = (value: string) => prefix + value; return fn; }\n"},
	}

	registry := newTestRegistry(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok {
				t.Fatalf("language not detected for %s", tc.path)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("extractor not registered for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			var closureID string
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindClosure {
					closureID = node.ID
					if node.Meta == nil || node.Meta[basetypes.MetaIsClosure] != true {
						t.Fatalf("closure lacks is_closure metadata: %#v", node)
					}
					break
				}
			}
			if closureID == "" {
				t.Fatalf("expected closure node; nodes=%d edges=%d", len(result.Nodes), len(result.Edges))
			}
			var memberOf, captures bool
			for _, edge := range result.Edges {
				if edge == nil {
					continue
				}
				if edge.From == closureID && edge.Kind == basetypes.EdgeMemberOf {
					memberOf = true
				}
				if edge.From == closureID && edge.Kind == basetypes.EdgeCaptures {
					target := basetypes.ToNodeFromID(edge.To)
					if target.NodeKind != basetypes.KindLocal && target.NodeKind != basetypes.KindVariable && target.NodeKind != basetypes.KindField && target.NodeKind != basetypes.KindParam {
						t.Fatalf("capture target kind = %q, edge=%#v", target.NodeKind, edge)
					}
					if target.Name == "prefix" {
						captures = true
					}
				}
			}
			if !memberOf {
				t.Fatal("closure missing member_of edge")
			}
			if !captures {
				t.Fatal("closure missing capture edge for prefix")
			}
		})
	}
}
