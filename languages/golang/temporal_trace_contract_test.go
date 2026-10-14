package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	tsitter "github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/golang"
)

// TestGoTemporalEnvDefaultCallRetainsNameEvidence checks persisted dispatch metadata.
func TestGoTemporalEnvDefaultCallRetainsNameEvidence(t *testing.T) {
	const source = `package sample
import ("cmp"; "os"; "go.temporal.io/sdk/workflow")
func run(ctx any) {
    name := cmp.Or(os.Getenv("ACTIVITY"), "Fallback")
    workflow.ExecuteActivity(ctx, name)
}`
	result, err := NewGoExtractor().Extract("temporal-name.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaTemporalKind] == "activity" {
			if edge.Meta[basetypes.MetaTemporalName] != "Fallback" || edge.Meta[basetypes.MetaTemporalNameOrigin] != "env_default" {
				t.Fatalf("Temporal name evidence=%v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing Temporal activity call")
}

// TestGoTemporalUnknownNameDoesNotBecomeConfirmed checks the unresolved contrast.
func TestGoTemporalUnknownNameDoesNotBecomeConfirmed(t *testing.T) {
	const source = `package sample
import "go.temporal.io/sdk/workflow"
func run(ctx any, name string) { workflow.ExecuteActivity(ctx, name) }`
	result, err := NewGoExtractor().Extract("temporal-unknown.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaTemporalKind] == "activity" {
			found = true
			if origin := edge.Meta[basetypes.MetaTemporalNameOrigin]; origin != nil {
				t.Fatalf("unknown activity name confirmed: %v", edge.Meta)
			}
		}
	}
	if !found {
		t.Fatal("missing Temporal activity call")
	}
}

// TestGoTemporalSameFileConstantHelperName checks a literal helper return.
func TestGoTemporalSameFileConstantHelperName(t *testing.T) {
	const source = `package sample
import "go.temporal.io/sdk/workflow"
func activityName() string { return "Daily" }
func run(ctx any) { name := activityName(); workflow.ExecuteActivity(ctx, name) }`
	result, err := NewGoExtractor().Extract("temporal-helper.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaTemporalKind] != "activity" {
			continue
		}
		if edge.Meta[basetypes.MetaTemporalName] != "Daily" || edge.Meta[basetypes.MetaTemporalNameOrigin] != "var_trace" {
			t.Fatalf("helper name evidence=%v", edge.Meta)
		}
		return
	}
	t.Fatal("missing Temporal activity dispatch")
}

// TestGoTemporalAmbiguousHelperNameStaysUnknown checks divergent helper returns.
func TestGoTemporalAmbiguousHelperNameStaysUnknown(t *testing.T) {
	const source = `package sample
import "go.temporal.io/sdk/workflow"
var flag bool
func activityName() string { if flag { return "Morning" }; return "Evening" }
func run(ctx any) { name := activityName(); workflow.ExecuteActivity(ctx, name) }`
	result, err := NewGoExtractor().Extract("temporal-ambiguous.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaTemporalKind] != "activity" {
			continue
		}
		if edge.Meta[basetypes.MetaTemporalNameOrigin] != nil {
			t.Fatalf("ambiguous helper confirmed name: %v", edge.Meta)
		}
		return
	}
	t.Fatal("missing Temporal activity dispatch")
}

// TestGoTemporalIdentifierNameTrace checks a dispatch name's preceding assignment evidence.
func TestGoTemporalIdentifierNameTrace(t *testing.T) {
	for _, tt := range []struct{ name, assignment, want, source string }{
		{"cmp_default", `name := cmp.Or(os.Getenv("ACTIVITY"), "Fallback")`, "Fallback", "os_getenv"},
		{"if_empty", `name := os.Getenv("ACTIVITY"); if name == "" { name = "Fallback" }`, "Fallback", "os_getenv"},
		{"allowlisted_helper", `name := GetEnvOrDefault("ACTIVITY", "Fallback")`, "Fallback", "allowlist"},
		{"heuristic_helper", `name := myEnvLookup("ACTIVITY", "Fallback")`, "Fallback", "heuristic"},
		{"direct_literal", `name := "MyActivity"`, "MyActivity", "var_trace"},
		{"overwritten", `name := "Old"; name = dynamic()`, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := "package sample\nimport (\"go.temporal.io/sdk/workflow\"; \"os\"; \"cmp\")\nfunc run(ctx any) { " + tt.assignment + "; workflow.ExecuteActivity(ctx, name) }"
			parser := tsitter.NewParser()
			defer parser.Close()
			parser.SetLanguage(grammar.GetLanguage())
			tree, err := parser.ParseCtx(t.Context(), nil, []byte(source))
			if err != nil {
				t.Fatal(err)
			}
			defer tree.Close()
			root := tree.RootNode()
			bytes := []byte(source)
			var call *tsitter.Node
			walkAST(root, func(node *tsitter.Node) bool {
				if node != nil && node.Type() == "call_expression" && strings.Contains(node.Content(bytes), "workflow.ExecuteActivity") {
					call = node
					return false
				}
				return true
			})
			if call == nil {
				t.Fatal("missing dispatch call")
			}
			literal, _, origin, ok := goTemporalEnvDefaultName(call, "name", bytes, nil)
			if !ok {
				literal, _, ok = goTemporalVarTrace(call, "name", bytes)
				if ok {
					origin = "var_trace"
				}
			}
			if ok != (tt.want != "") || literal != tt.want || origin != tt.source {
				t.Fatalf("trace=(%q,%q,%v), want (%q,%q)", literal, origin, ok, tt.want, tt.source)
			}
		})
	}
}

// TestGoTemporalConstReferenceTrace retains explicit package constant evidence.
func TestGoTemporalConstReferenceTrace(t *testing.T) {
	const source = `package sample
import ("cmp"; "os"; "go.temporal.io/sdk/workflow")
const DefaultName = "Fallback"
func run(ctx any) { name := cmp.Or(os.Getenv("ACTIVITY"), DefaultName); workflow.ExecuteActivity(ctx, name) }`
	parser := tsitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(grammar.GetLanguage())
	tree, err := parser.ParseCtx(t.Context(), nil, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	bytes := []byte(source)
	var call *tsitter.Node
	walkAST(tree.RootNode(), func(node *tsitter.Node) bool {
		if node != nil && node.Type() == "call_expression" && strings.Contains(node.Content(bytes), "workflow.ExecuteActivity") {
			call = node
			return false
		}
		return true
	})
	if call == nil {
		t.Fatal("missing dispatch call")
	}
	literal, constant, origin, ok := goTemporalEnvDefaultName(call, "name", bytes, nil)
	if !ok || literal != "" || constant != "DefaultName" || origin != "const_ref" {
		t.Fatalf("constant trace=(%q,%q,%q,%v)", literal, constant, origin, ok)
	}
}

// TestGoTemporalLocalConstNameStaysUnknown prevents function-local constants from becoming file-level name evidence.
func TestGoTemporalLocalConstNameStaysUnknown(t *testing.T) {
	const source = `package sample
import "go.temporal.io/sdk/workflow"
func run(ctx any) {
	const LocalActivity = "local-activity"
	name := LocalActivity
	workflow.ExecuteActivity(ctx, name)
}`
	result, err := NewGoExtractor().Extract("temporal-local-const.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaTemporalKind] != "activity" {
			continue
		}
		if edge.Meta[basetypes.MetaTemporalNameOrigin] != nil {
			t.Fatalf("local constant became confirmed Temporal evidence: %v", edge.Meta)
		}
		return
	}
	t.Fatal("missing Temporal activity dispatch")
}

// TestGoIdentIsFileConstDistinguishesPackageAndLocalBindings preserves Temporal constant evidence.
func TestGoIdentIsFileConstDistinguishesPackageAndLocalBindings(t *testing.T) {
	const source = `package sample

const ActivityName = "daily"
var VariableName = "other"

func run() {
	const LocalName = "local"
	_ = LocalName
}
`
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(grammar.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(t.Context(), nil, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	root := tree.RootNode()
	if !goIdentIsFileConst(root, "ActivityName", []byte(source)) {
		t.Fatal("package constant was not recognized")
	}
	for _, name := range []string{"VariableName", "LocalName", "Missing"} {
		if goIdentIsFileConst(root, name, []byte(source)) {
			t.Fatalf("unexpected file constant evidence for %s", name)
		}
	}
}
