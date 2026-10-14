package csharp

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpWhereBounds checks external constraints and distinct same-line owners.
func TestCSharpWhereBounds(t *testing.T) {
	const source = `interface IBase {} interface IList<T> {}
class Box<T> where T : IBase, new() { public R Map<R>(R value) where R : class, IList<T>, new() { return value; } }
class Other<T> where T : struct {} class Last<T> where T : unmanaged {}
interface IItem<T> where T : notnull {} struct Item<T> where T : IBase {} record Record<T> where T : IBase;
class Plain<T> {}
class Pair<T, U>
 where T : IBase
 where U : IList<T> {}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{
		"structure": {DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}},
		"default":   pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full_only": fullOnly,
	} {
		t.Run(mode, func(t *testing.T) { assertCSharpWhereBounds(t, source, options) })
	}
}

// assertCSharpWhereBounds checks exact ownership, raw constraints and projected targets.
func assertCSharpWhereBounds(t *testing.T, source string, options pipeline.ExtractOptions) {
	t.Helper()
	result, err := pipeline.ApplyExtractOptions(NewCSharpExtractor(), options).Extract("bounds.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		owners[node.ID] = node.Name
	}
	var got []string
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindGenericParam {
			continue
		}
		owner := ""
		var targets []string
		for _, edge := range result.Edges {
			if edge.From != node.ID {
				continue
			}
			if edge.Kind == basetypes.EdgeMemberOf {
				owner = owners[edge.To]
			}
			if edge.Kind == basetypes.EdgeTypedAs {
				targets = append(targets, basetypes.ToNodeFromID(edge.To).Name)
			}
		}
		lines := strings.Split(source, "\n")
		if node.StartCol <= 0 || lines[node.StartLine-1][node.StartCol-1:node.EndCol-1] != node.Name {
			t.Errorf("parameter %s has invalid source range", node.ID)
		}
		sort.Strings(targets)
		bound, _ := node.Meta[basetypes.MetaBound].(string)
		got = append(got, owner+":"+node.Name+":"+bound+":"+strings.Join(targets, ","))
	}
	sort.Strings(got)
	want := []string{"Box:T:IBase, new():IBase", "IItem:T:notnull:", "IList:T::", "Item:T:IBase:IBase", "Last:T:unmanaged:", "Map:R:class, IList<T>, new():IList", "Other:T:struct:", "Plain:T::", "Record:T:IBase:IBase", "Pair:T:IBase:IBase", "Pair:U:IList<T>:IList"}
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("bounds = %q, want %q", got, want)
	}
}
