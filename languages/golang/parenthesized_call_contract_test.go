package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoParenthesizedCallsAlignWithArguments keeps call and flow targets aligned through syntax wrappers.
func TestGoParenthesizedCallsAlignWithArguments(t *testing.T) {
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions(), fullOnly} {
		src := []byte(`package demo
import pkg "example.com/pkg"
func run[A,B any](first A, second B) {}
func use(input string) {
 (run[string,string])(input,input)
 (pkg.Run[string,string])(input,input)
}
`)
		result, err := NewGoExtractorWithOptions(options).Extract("wrapped.go", src, nil)
		if err != nil {
			t.Fatal(err)
		}
		calls := map[string]int{}
		args := map[string]int{}
		for _, edge := range result.Edges {
			target := result.EdgeTargetIdentity(edge)
			if target.Name != "run" && target.Name != "Run" {
				continue
			}
			key := target.PkgName + ":" + target.Name
			if edge.Kind == basetypes.EdgeCalls {
				calls[key]++
			}
			if edge.Kind == basetypes.EdgeArgOf {
				args[key]++
			}
		}
		for _, key := range []string{"demo:run", "example.com/pkg:Run"} {
			if calls[key] != 1 || args[key] != 2 {
				t.Fatalf("target=%s calls=%v args=%v", key, calls, args)
			}
		}
	}
}
