package golang

import (
	"reflect"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// TestGoGenericInterfaceBoundPreservesConstraint verifies interface constraints retain their source evidence.
func TestGoGenericInterfaceBoundPreservesConstraint(t *testing.T) {
	const source = `package sample
func choose[T interface{ ~int | ~string }](value T) T { return value }`
	result, err := NewGoExtractor().Extract("generic.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindGenericParam || node.Name != "T" {
			continue
		}
		bound, _ := node.Meta[basetypes.MetaBound].(string)
		if !strings.Contains(bound, "interface{") || !strings.Contains(bound, "~int") || !strings.Contains(bound, "~string") {
			t.Fatalf("generic bound = %q", bound)
		}
		return
	}
	t.Fatal("missing generic parameter T")
}

// TestGoGenericConstraintDoesNotReferenceItsOwnParameter verifies self references are not constraint type targets.
func TestGoGenericConstraintDoesNotReferenceItsOwnParameter(t *testing.T) {
	const source = `package sample
type Comparable[T any] interface{}
func choose[T Comparable[T]](value T) T { return value }`
	result, err := NewGoExtractor().Extract("generic-self.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	paramID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindGenericParam && node.Name == "T" && node.StartLine == 3 {
			paramID = node.ID
			break
		}
	}
	if paramID == "" {
		t.Fatal("missing choose generic parameter T")
	}
	targets := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeTypedAs && edge.From == paramID {
			targets[basetypes.ToNodeFromID(edge.To).Name] = true
		}
	}
	if !targets["Comparable"] || targets["T"] {
		t.Fatalf("generic constraint targets = %v, want Comparable without T", targets)
	}
}

// TestGoGenericQualifiedBoundPreservesConstraint verifies qualified constraints retain their complete bound text.
func TestGoGenericQualifiedBoundPreservesConstraint(t *testing.T) {
	const source = `package sample
import "io"
func read[T io.Reader](value T) {}`
	result, err := NewGoExtractor().Extract("generic-qualified.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindGenericParam || node.Name != "T" {
			continue
		}
		if bound, ok := node.Meta[basetypes.MetaBound].(string); !ok || bound != "io.Reader" {
			t.Fatalf("generic bound = %v, want io.Reader", node.Meta[basetypes.MetaBound])
		}
		return
	}
	t.Fatal("missing generic parameter T")
}

// TestGoGroupedGenericParametersPreserveEveryName verifies grouped generic declarations keep all parameters.
func TestGoGroupedGenericParametersPreserveEveryName(t *testing.T) {
	const source = `package sample
func pair[T, U any](left T, right U) {}`
	result, err := NewGoExtractor().Extract("generic_grouped.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindGenericParam {
			seen[node.Name] = true
		}
	}
	if !seen["T"] || !seen["U"] {
		t.Fatalf("generic parameters = %v, want T and U", seen)
	}
}

// TestGoGenericConstraintHelpers cover direct constraint and declaration extraction paths.
func TestGoGenericConstraintHelpers(t *testing.T) {
	const source = `package sample
import "io"
func choose[T io.Reader | ~int, U any](value T, other U) {}`
	bytes := []byte(source)
	root := parseGo(t, source)
	var declaration, parameter *sitter.Node
	walkAST(root, func(node *sitter.Node) bool {
		if node == nil {
			return true
		}
		if node.Type() == "function_declaration" {
			declaration = node
		}
		if node.Type() == "type_parameter_declaration" && parameter == nil {
			parameter = node
		}
		return true
	})
	if declaration == nil || parameter == nil {
		t.Fatal("missing generic declaration nodes")
	}
	if names := goTypeParamNames(declaration, bytes); !reflect.DeepEqual(names, []string{"T", "U"}) {
		t.Fatalf("type parameter names = %v", names)
	}
	if constraints := collectGoTypeConstraints(parameter, bytes); !reflect.DeepEqual(constraints, []string{"Reader", "int"}) {
		t.Fatalf("constraints = %v", constraints)
	}
	if bound := extractGoTypeParamBound(parameter, bytes); bound != "io.Reader | ~int" {
		t.Fatalf("bound = %q", bound)
	}
	if collectGoTypeConstraints(nil, bytes) != nil || goTypeParamNames(nil, bytes) != nil || extractGoTypeParamBound(nil, bytes) != "" {
		t.Fatal("nil generic helpers must remain empty")
	}
}

// TestExtractGoTypeParamBoundPreservesSimpleAndCompositeConstraints verifies bound metadata is lossless.
func TestExtractGoTypeParamBoundPreservesSimpleAndCompositeConstraints(t *testing.T) {
	tests := []struct {
		name, source, want string
	}{
		{name: "simple", source: "package sample\nfunc f[T any](value T) {}", want: "any"},
		{name: "qualified", source: "package sample\nimport \"io\"\nfunc f[T io.Reader](value T) {}", want: "io.Reader"},
		{name: "union", source: "package sample\nfunc f[T ~int | ~string](value T) {}", want: "~int | ~string"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := parseGo(t, test.source)
			var parameter *sitter.Node
			walkAST(root, func(node *sitter.Node) bool {
				if node != nil && node.Type() == "type_parameter_declaration" {
					parameter = node
					return false
				}
				return true
			})
			if parameter == nil {
				t.Fatal("missing type parameter")
			}
			if got := extractGoTypeParamBound(parameter, []byte(test.source)); got != test.want {
				t.Fatalf("bound = %q, want %q", got, test.want)
			}
		})
	}
}
