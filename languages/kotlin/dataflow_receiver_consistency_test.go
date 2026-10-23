package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinCallFlowReceiverJoin keeps argument targets aligned with structural calls.
func TestKotlinCallFlowReceiverJoin(t *testing.T) {
	fullWithoutBase := pipeline.FullValueFlowOptions()
	fullWithoutBase.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	cases := []struct {
		name, branch, want string
	}{
		{"conflict", "if (flag) { p = A() } else { p = B() }", "*"},
		{"same", "if (flag) { p = B() } else { p = B() }", "B"},
		{"unknown", "if (flag) { p = B() } else { p = other() }", "*"},
		{"for_may_skip", "for (i in 0..2) { p = B() }", "Any"},
		{"while_may_skip", "while (flag) { p = B() }", "Any"},
		{"try_may_throw", "try { p = B() } catch (e: Exception) {}", "Any"},
	}
	for _, tc := range cases {
		for _, mode := range []struct {
			name    string
			options pipeline.ExtractOptions
		}{
			{"base", pipeline.DefaultExtractOptions()},
			{"full", pipeline.FullValueFlowOptions()},
			{"full_without_base", fullWithoutBase},
		} {
			t.Run(tc.name+"/"+mode.name, func(t *testing.T) {
				src := []byte("class A { fun sink(x: Int) {}; }\nclass B { fun sink(x: Int) {}; }\nfun run(flag: Boolean) {\n var p: Any = A()\n " + tc.branch + "\n p.sink(1)\n}\n")
				result, err := NewKotlinExtractorWithOptions(mode.options).Extract("flow_join.kt", src, nil)
				if err != nil {
					t.Fatal(err)
				}
				assertCompleteKotlinLexicalFacts(t, result)
				var call, arg *basetypes.Edge
				for _, edge := range result.Edges {
					if edge == nil || edge.Line != 6 {
						continue
					}
					if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Method == "sink" {
						call = edge
					}
					if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.To).Name == "sink" {
						arg = edge
					}
				}
				if call == nil || arg == nil {
					t.Fatalf("missing call/arg_of: call=%#v arg=%#v", call, arg)
				}
				if target := basetypes.ToNodeFromID(arg.To); target.TypeName != tc.want {
					t.Errorf("arg_of target=%#v, want receiver %q", target, tc.want)
				}
				if tc.want == "*" && call.Meta[basetypes.MetaReceiverType] != nil || tc.want != "*" && call.Meta[basetypes.MetaReceiverType] != tc.want {
					t.Errorf("call receiver=%#v, want %q", call.Meta, tc.want)
				}
			})
		}
	}
}

// TestKotlinParenthesizedReceiverTarget checks evidence behind a wrapped receiver.
func TestKotlinParenthesizedReceiverTarget(t *testing.T) {
	src := []byte("class A { fun sink(x: Int) {}; }\nfun run() {\n val p = A()\n val y = (p).sink(1)\n}\n")
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(mode.options).Extract("wrapped.kt", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			assertCompleteKotlinLexicalFacts(t, result)
			calls, args := 0, 0
			for _, edge := range result.Edges {
				if edge == nil || edge.Line != 4 {
					continue
				}
				switch edge.Kind {
				case basetypes.EdgeCalls:
					target := basetypes.ToNodeFromID(edge.To)
					if target.Method != "sink" && target.Name != "sink" {
						continue
					}
					calls++
					if edge.Meta[basetypes.MetaReceiverType] != "A" {
						t.Errorf("wrapped call receiver=%#v, want A", edge.Meta)
					}
				case basetypes.EdgeArgOf:
					if basetypes.ToNodeFromID(edge.To).Name != "sink" {
						continue
					}
					args++
					if basetypes.ToNodeFromID(edge.To).TypeName != "A" {
						t.Errorf("wrapped arg target=%#v, want A", edge.To)
					}
				}
			}
			if calls != 1 || args != 1 {
				t.Errorf("calls/args=%d/%d, want 1/1", calls, args)
			}
		})
	}
}
