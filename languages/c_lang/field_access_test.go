package c_lang

import (
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCFieldAccessRespectsSourcePosition checks same-line shadowing and declaration order.
func TestCFieldAccessRespectsSourcePosition(t *testing.T) {
	tests := []struct {
		name, source string
		want         []string
	}{
		{
			name:   "same_line_nested_shadow",
			source: "struct A { int x; }; struct B { int x; }; void run(struct A *p) { p->x = 1; { struct B *p; p->x = 2; } p->x = 3; }",
			want:   []string{"A", "B", "A"},
		},
		{
			name: "for_initializer_scope",
			source: `struct A { int x; }; struct B { int x; };
void run(struct A *p) {
    for (struct B *p = 0; p; ) { p->x = 1; break; }
    p->x = 2;
}`,
			want: []string{"B", "A"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, mode := range []struct {
				name    string
				options pipeline.ExtractOptions
			}{
				{name: "base", options: pipeline.DefaultExtractOptions()},
				{name: "full", options: pipeline.FullValueFlowOptions()},
			} {
				t.Run(mode.name, func(t *testing.T) {
					result, err := NewCExtractorWithOptions(mode.options).Extract("position.c", []byte(tt.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					fieldOwner := map[string]string{}
					for _, node := range result.Nodes {
						if node.Kind == basetypes.KindField && node.Name == "x" {
							fieldOwner[node.ID], _ = node.Meta[basetypes.MetaReceiver].(string)
						}
					}
					type access struct {
						line, col int
						owner     string
					}
					var accesses []access
					for _, edge := range result.Edges {
						if edge.Kind == basetypes.EdgeWrites && basetypes.ToNodeFromID(edge.From).Name == "run" {
							accesses = append(accesses, access{line: edge.Line, col: edge.SourceCol, owner: fieldOwner[edge.To]})
						}
					}
					sort.Slice(accesses, func(i, j int) bool {
						if accesses[i].line != accesses[j].line {
							return accesses[i].line < accesses[j].line
						}
						return accesses[i].col < accesses[j].col
					})
					if len(accesses) != len(tt.want) {
						t.Fatalf("writes = %#v, want owners %v", accesses, tt.want)
					}
					for i, got := range accesses {
						if got.owner != tt.want[i] || got.col == 0 {
							t.Errorf("write %d = %#v, want owner %q and source column", i, got, tt.want[i])
						}
					}
				})
			}
		})
	}
}

// TestCFieldAccessBeforeLocalDeclarationStaysUnresolved prevents a future local from claiming an earlier access.
func TestCFieldAccessBeforeLocalDeclarationStaysUnresolved(t *testing.T) {
	source := []byte(`struct A { int x; };
struct B { int x; };
struct B *p;
void run(void) {
    int early = p->x;
    struct A *p;
    int late = p->x;
}
`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCExtractorWithOptions(options).Extract("before.c", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		var aField, bField string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "A" {
				aField = node.ID
			}
			if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "B" {
				bField = node.ID
			}
		}
		seen := map[int]bool{}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeReads || basetypes.ToNodeFromID(edge.From).Name != "run" {
				continue
			}
			seen[edge.Line] = true
			if edge.Line == 5 && edge.To != bField {
				t.Errorf("early read target = %q, want outer global field %q", edge.To, bField)
			}
			if edge.Line == 7 && edge.To != aField {
				t.Errorf("late read target = %q, want %q", edge.To, aField)
			}
		}
		if !seen[5] || !seen[7] {
			t.Errorf("missing reads: %#v", seen)
		}
	}
}

// TestCFieldAccessSameLineFunctions keeps each access with its enclosing callable.
func TestCFieldAccessSameLineFunctions(t *testing.T) {
	source := []byte(`struct A { int x; }; struct B { int x; };
void first(struct A *p) { p->x = 1; } void second(struct B *p) { p->x = 2; }
`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCExtractorWithOptions(options).Extract("same_line.c", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		fieldOwner := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindField && node.Name == "x" {
				fieldOwner[node.ID], _ = node.Meta[basetypes.MetaReceiver].(string)
			}
		}
		want := map[string]string{"first": "A", "second": "B"}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeWrites {
				continue
			}
			caller := basetypes.ToNodeFromID(edge.From).Name
			owner, ok := want[caller]
			if !ok {
				continue
			}
			if got := fieldOwner[edge.To]; got != owner {
				t.Errorf("%s writes %q, want %q", caller, got, owner)
			}
			delete(want, caller)
		}
		if len(want) != 0 {
			var functions, writes []string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction {
					functions = append(functions, node.Name)
				}
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeWrites {
					writes = append(writes, basetypes.ToNodeFromID(edge.From).Name+"->"+fieldOwner[edge.To])
				}
			}
			t.Errorf("missing writes: %v, functions=%v, writes=%v", want, functions, writes)
		}
	}
}
