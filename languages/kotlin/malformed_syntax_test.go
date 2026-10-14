package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinIncompleteSyntaxDoesNotInventContracts checks partial edits remain conservative.
func TestKotlinIncompleteSyntaxDoesNotInventContracts(t *testing.T) {
	sources := []string{
		"class Box { fun update(x: Int) { this. = x } }",
		"class Box { var x: Int = 0; fun update() { this.x = } }",
		"fun apply(f: (Int) -> Int, x: Int) { f( )",
		"@RestController class Api { @GetMapping(path = ) fun list() {} }",
		"@RestController class Api { @RequestMapping(path = \"/x\", method = [RequestMethod.GET, UNKNOWN]) fun list() {} }",
		"fun choose(x: Int) = when (x) { 1 -> ; else -> }",
		"class Broken<T : > { val x: T = }",
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		for i, source := range sources {
			t.Run(mode.name+"/case"+string(rune('A'+i)), func(t *testing.T) {
				result, err := NewKotlinExtractorWithOptions(mode.opts).Extract("partial.kt", []byte(source), nil)
				if err != nil {
					t.Fatal(err)
				}
				for _, node := range result.Nodes {
					if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkSpring {
						t.Fatalf("incomplete syntax invented Spring route: %#v", node.Meta)
					}
				}
			})
		}
	}
}
