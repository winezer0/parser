package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinFieldReceiverLexicalOrder checks sibling, block, and declaration-order evidence.
func TestKotlinFieldReceiverLexicalOrder(t *testing.T) {
	const source = "class A(var x: Int)\nclass B(var x: Int)\nfun first() {\n val p: A = A(0)\n p.x += 1\n {\n  val p: B = B(0)\n  p.x += 1\n }\n p.x += 1\n}\nfun second() {\n p.x += 1\n val p: B = B(0)\n p.x += 1\n}\n"
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(mode.options).Extract("lexical.kt", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			type expectation struct {
				owner, receiver, name string
				col                   int
			}
			want := map[int]expectation{
				5: {"first", "A", "x", 2}, 8: {"closure@6", "B", "x", 3},
				10: {"first", "A", "x", 2}, 13: {"second", "", "p.x", 2}, 15: {"second", "B", "x", 2},
			}
			owners := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction {
					owners[node.Name] = node.ID
				}
				if node.Kind == basetypes.KindClosure && node.StartLine == 6 {
					owners["closure@6"] = node.ID
				}
			}
			seen := map[int]map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				expected, ok := want[edge.Line]
				if !ok || edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
					continue
				}
				if seen[edge.Line] == nil {
					seen[edge.Line] = map[basetypes.EdgeKind]int{}
				}
				seen[edge.Line][edge.Kind]++
				target := basetypes.ToNodeFromID(edge.To)
				if edge.From != owners[expected.owner] || edge.SourceFile != "lexical.kt" || edge.SourceCol != expected.col || target.NodeKind != basetypes.KindField || target.TypeName != expected.receiver || target.Name != expected.name {
					t.Errorf("line %d fact = %#v, target = %#v, want %#v", edge.Line, edge, target, expected)
				}
				if expected.receiver == "" && edge.Meta[basetypes.MetaReceiverType] != nil || expected.receiver != "" && edge.Meta[basetypes.MetaReceiverType] != expected.receiver {
					t.Errorf("line %d receiver evidence: %#v", edge.Line, edge.Meta)
				}
			}
			for line := range want {
				if seen[line][basetypes.EdgeReads] != 1 || seen[line][basetypes.EdgeWrites] != 1 {
					t.Errorf("line %d facts = %#v", line, seen[line])
				}
			}
		})
	}
}

// TestKotlinFieldReceiverControlScopes keeps branch, loop, catch, and lambda bindings local.
func TestKotlinFieldReceiverControlScopes(t *testing.T) {
	const source = `class A(var x: Int)
class B(var x: Int)
class E(var x: Int): Exception()
fun run(p: A) {
 p.x += 1
 if (true) {
  val p: B = B(0)
  p.x += 1
 }
 p.x += 1
 when (1) {
  1 -> {
   val p: B = B(0)
   p.x += 1
  }
 }
 p.x += 1
 for (i in 0..1) {
  val p: B = B(0)
  p.x += 1
 }
 p.x += 1
 try {
  val p: B = B(0)
  p.x += 1
 } catch (e: E) {
  e.x += 1
 }
 p.x += 1
 val fn = { p: B -> p.x += 1 }
 p.x += 1
}
`
	type expectation struct {
		receiver string
		col      int
		closure  bool
	}
	want := map[int]expectation{
		5: {"A", 2, false}, 8: {"B", 3, false}, 10: {"A", 2, false},
		14: {"B", 4, false}, 17: {"A", 2, false}, 20: {"B", 3, false},
		22: {"A", 2, false}, 25: {"B", 3, false}, 27: {"E", 3, false},
		29: {"A", 2, false}, 30: {"B", 21, true}, 31: {"A", 2, false},
	}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(mode.options).Extract("control.kt", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			ownerID, closureID := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					ownerID = node.ID
				}
				if node.Kind == basetypes.KindClosure && node.StartLine == 30 {
					closureID = node.ID
				}
			}
			if ownerID == "" || closureID == "" {
				t.Fatalf("missing callable owner: run=%q closure=%q", ownerID, closureID)
			}
			seen := map[int]map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
					continue
				}
				expected, ok := want[edge.Line]
				if !ok {
					continue
				}
				if seen[edge.Line] == nil {
					seen[edge.Line] = map[basetypes.EdgeKind]int{}
				}
				seen[edge.Line][edge.Kind]++
				wantOwner := ownerID
				if expected.closure {
					wantOwner = closureID
				}
				target := basetypes.ToNodeFromID(edge.To)
				if edge.From != wantOwner || edge.SourceFile != "control.kt" || edge.SourceCol != expected.col || target.NodeKind != basetypes.KindField || target.Name != "x" || target.TypeName != expected.receiver || edge.Meta[basetypes.MetaReceiverType] != expected.receiver {
					t.Errorf("line %d fact = %#v, target = %#v, want %#v", edge.Line, edge, target, expected)
				}
			}
			for line := range want {
				if seen[line][basetypes.EdgeReads] != 1 || seen[line][basetypes.EdgeWrites] != 1 {
					t.Errorf("line %d facts = %#v, want one read and write", line, seen[line])
				}
			}
		})
	}
}

// TestKotlinSameLineCallDoesNotSuppressPropertyRead keeps call and property sites distinct.
func TestKotlinSameLineCallDoesNotSuppressPropertyRead(t *testing.T) {
	src := []byte(`class Box(var value: Int)
class Service { fun value(): Int = 1; }
fun run(box: Box, svc: Service) {
    svc.value(); val copy = box.value
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(mode.options).Extract("same_line.kt", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			assertCompleteKotlinLexicalFacts(t, result)
			reads := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads || edge.Line != 4 {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Name == "value" && target.TypeName == "Box" {
					reads++
					if basetypes.ToNodeFromID(edge.From).Name != "run" {
						t.Errorf("property read owner = %q, want run", edge.From)
					}
				}
			}
			if reads != 1 {
				t.Errorf("Box.value reads = %d, want 1", reads)
			}
		})
	}
}

// TestKotlinCompoundAndUpdateFieldAccesses require read and write at each site.
func TestKotlinCompoundAndUpdateFieldAccesses(t *testing.T) {
	src := []byte(`class Box(var x: Int)
fun run(p: Box) {
    p.x += 1
    p.x++
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(mode.options).Extract("compound.kt", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if (edge.Line != 3 && edge.Line != 4) || basetypes.ToNodeFromID(edge.To).Name != "x" {
					continue
				}
				if seen[edge.Line] == nil {
					seen[edge.Line] = map[basetypes.EdgeKind]int{}
				}
				seen[edge.Line][edge.Kind]++
			}
			for _, line := range []int{3, 4} {
				if seen[line][basetypes.EdgeReads] != 1 || seen[line][basetypes.EdgeWrites] != 1 {
					t.Errorf("line %d field facts = %#v, want one read and one write", line, seen[line])
				}
			}
		})
	}
}

// TestKotlinBranchReceiverJoin requires identical types on every reachable path.
func TestKotlinBranchReceiverJoin(t *testing.T) {
	cases := []struct {
		name, branch, want string
	}{
		{"if_same", "if (flag) { p = B() } else { p = B() }", "B"},
		{"if_conflict", "if (flag) { p = A() } else { p = B() }", ""},
		{"if_no_else", "if (flag) { p = B() }", ""},
		{"when_same", "when (n) { 1 -> { p = B() }; else -> { p = B() } }", "B"},
		{"when_conflict", "when (n) { 1 -> { p = A() }; else -> { p = B() } }", ""},
		{"when_no_else", "when (n) { 1 -> { p = B() } }", ""},
		{"when_else_prefix_name", "when (n) { 1 -> { p = B() }; elsewhere -> { p = B() } }", ""},
		{"if_return", "if (flag) { return } else { p = B() }", "B"},
		{"if_throw", "if (flag) { throw IllegalStateException() } else { p = B() }", "B"},
		{"if_return_no_else", "if (flag) { return }", "Any"},
		{"nested_same", "if (flag) { if (n > 0) { p = B() } else { p = B() } } else { p = B() }", "B"},
		{"nested_conflict", "if (flag) { if (n > 0) { p = A() } else { p = B() } } else { p = B() }", ""},
		{"reassign_after_join", "if (flag) { p = A() } else { p = B() }; p = B()", "B"},
		{"unknown_assignment", "if (flag) { p = other() } else { p = B() }", ""},
		{"branch_local_shadow", "if (flag) { val p = B(0) } else { val p = B(0) }", "Any"},
		{"branch_shadow_after_write", "if (flag) { p = B(); val p = A(0) } else { p = B() }", "B"},
		{"branch_shadow_before_write", "if (flag) { var p = A(0); p = B() } else { p = B() }", ""},
		{"both_branch_local_writes", "if (flag) { var p = A(0); p = B() } else { var p = A(0); p = B() }", "Any"},
		{"loop_may_skip", "if (flag) { for (i in 0..n) { p = B() } } else { p = B() }", ""},
	}
	for _, tc := range cases {
		for _, mode := range []struct {
			name    string
			options pipeline.ExtractOptions
		}{
			{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
			{"base", pipeline.DefaultExtractOptions()},
			{"full", pipeline.FullValueFlowOptions()},
		} {
			t.Run(tc.name+"/"+mode.name, func(t *testing.T) {
				src := []byte("class A(var x: Int) { fun touch() {}; }\nclass B(var x: Int) { fun touch() {}; }\nfun run(flag: Boolean, n: Int) {\n var p: Any = A(0)\n " + tc.branch + "\n p.x += 1\n p.touch()\n}\n")
				result, err := NewKotlinExtractorWithOptions(mode.options).Extract("join.kt", src, nil)
				if err != nil {
					t.Fatal(err)
				}
				assertCompleteKotlinLexicalFacts(t, result)
				facts := map[basetypes.EdgeKind]int{}
				calls := 0
				for _, edge := range result.Edges {
					if edge.Line == 6 && (edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites) {
						facts[edge.Kind]++
						target := basetypes.ToNodeFromID(edge.To)
						if tc.want == "" {
							if target.NodeKind != basetypes.KindField || target.Name != "p.x" || edge.Meta[basetypes.MetaReceiverType] != nil {
								t.Errorf("unknown branch field: target=%#v meta=%#v", target, edge.Meta)
							}
						} else if target.NodeKind != basetypes.KindField || target.TypeName != tc.want || edge.Meta[basetypes.MetaReceiverType] != tc.want {
							t.Errorf("joined branch field: target=%#v meta=%#v, want %q", target, edge.Meta, tc.want)
						}
					}
					if edge.Line == 7 && edge.Kind == basetypes.EdgeCalls {
						calls++
						if tc.want == "" && edge.Meta[basetypes.MetaReceiverType] != nil || tc.want != "" && edge.Meta[basetypes.MetaReceiverType] != tc.want {
							t.Errorf("joined branch call meta=%#v, want %q", edge.Meta, tc.want)
						}
					}
				}
				if facts[basetypes.EdgeReads] != 1 || facts[basetypes.EdgeWrites] != 1 || calls != 1 {
					t.Errorf("facts=%v calls=%d, want one read, write, and call", facts, calls)
				}
			})
		}
	}
}
