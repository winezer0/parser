package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpLexicalConsumersKeepShadowedReceiversUnresolved checks declaration-space occupancy.
func TestCSharpLexicalConsumersKeepShadowedReceiversUnresolved(t *testing.T) {
	const source = `using Alias = Alpha;
class Alpha { public void Run() {} }
class Beta { public void Run() {} }
class User {
 void Before() { Alias.Run(); Beta Alias = new Beta(); Alias.Run(); }
 void Sibling() { Alpha item = new Alpha(); item.Run(); }
 void Other() { Beta item = new Beta(); item.Run(); }
 void Unknown() { mystery.Run(); }
}`
	result, err := NewCSharpExtractor().Extract("authority.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]*basetypes.Node{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Run" {
			methods[node.TypeName] = node
		}
	}
	want := map[int][]string{5: {basetypes.LexicalUninitialized, basetypes.LexicalBound}, 6: {basetypes.LexicalBound}, 7: {basetypes.LexicalBound}, 8: {basetypes.LexicalAbsent}}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaIsConstructor] == true || edge.Line < 5 || edge.Line > 8 {
			continue
		}
		index := seen[edge.Line]
		if index >= len(want[edge.Line]) || edge.Meta[basetypes.MetaLexicalState] != want[edge.Line][index] {
			t.Fatalf("line=%d lookup=%v sequence=%v", edge.Line, edge.Meta, want[edge.Line])
		}
		seen[edge.Line]++
		expected := ""
		if edge.Line == 5 && index == 1 || edge.Line == 7 {
			expected = methods["Beta"].ID
		}
		if edge.Line == 6 {
			expected = methods["Alpha"].ID
		}
		if expected != "" && edge.To != expected {
			t.Fatalf("target=%s want=%s", edge.To, expected)
		}
		if expected == "" && (basetypes.ToNodeFromID(edge.To).IsResolved || edge.Meta[basetypes.MetaReceiverType] != nil) {
			t.Fatalf("occupied unknown receiver gained definite target: %+v", edge)
		}
	}
	for line, states := range want {
		if seen[line] != len(states) {
			t.Fatalf("line=%d got=%d want=%d", line, seen[line], len(states))
		}
	}
}

// TestCSharpLexicalFlowKeepsSiblingBlocksSeparate prevents bare-name map leakage.
func TestCSharpLexicalFlowKeepsSiblingBlocksSeparate(t *testing.T) {
	const source = `class User {
 int Run(int first, int second) {
  { int item = first; Sink(item); }
  { int item = second; Sink(item); }
  return item;
 }
 void Sink(int value) {}
}`
	result, err := NewCSharpExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("blocks.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	locals := map[int]string{}
	owner := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "item" {
			locals[node.StartLine] = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "Run" {
			owner = node.ID
		}
	}
	seen := map[int]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && (edge.Line == 3 || edge.Line == 4) {
			seen[edge.Line] = edge.From
		}
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner && edge.Line == 5 {
			t.Fatalf("out-of-scope local flowed into return: %+v", edge)
		}
	}
	if locals[3] == "" || locals[4] == "" || seen[3] != locals[3] || seen[4] != locals[4] || seen[3] == seen[4] {
		t.Fatalf("sources=%v declarations=%v", seen, locals)
	}
}

// TestCSharpNestedCallableOwnershipAndCaptures checks exact same-line closure identities.
func TestCSharpNestedCallableOwnershipAndCaptures(t *testing.T) {
	const source = `class User {
 void Sink(string value) {}
 void Run(string outer) {
  System.Action first = () => Sink(outer); System.Action second = () => Sink(outer);
  void Local(string own) { Sink(own); }
  Local(outer);
 }
}`
	result, err := NewCSharpExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("captures.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closures := map[string]bool{}
	var local, outer, run string
	for _, node := range result.Nodes {
		switch {
		case node.Kind == basetypes.KindClosure:
			closures[node.ID] = true
		case node.Kind == basetypes.KindFunction && node.Name == "Local":
			local = node.ID
		case node.Kind == basetypes.KindParam && node.Name == "outer":
			outer = node.ID
		case node.Kind == basetypes.KindMethod && node.Name == "Run":
			run = node.ID
		}
	}
	captures, closureCalls := map[string]bool{}, map[string]bool{}
	localCall := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && edge.To == outer {
			captures[edge.From] = true
		}
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 4 {
			if edge.From == run {
				t.Fatal("nested call assigned to outer method")
			}
			closureCalls[edge.From] = true
		}
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && edge.To == local && edge.From == run {
			localCall = true
		}
	}
	if len(closures) != 2 || local == "" || outer == "" || !localCall {
		t.Fatalf("closures=%v local=%s outer=%s local-call=%t", closures, local, outer, localCall)
	}
	for closure := range closures {
		if !captures[closure] || !closureCalls[closure] {
			t.Fatalf("closure=%s captures=%v calls=%v", closure, captures, closureCalls)
		}
	}
}

// TestCSharpCaptureExcludesLabelsAndTypeNames prevents syntactic names becoming value reads.
func TestCSharpCaptureExcludesLabelsAndTypeNames(t *testing.T) {
	const source = `class outer {}
class User {
 void Sink(string outer) {}
 void Run(string outer) {
  System.Action action = () => { Sink(outer: "literal"); var type = typeof(outer); outer local = null; };
 }
}`
	result, err := NewCSharpExtractor().Extract("labels.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures {
			t.Fatalf("type or argument label captured an outer value: %+v", edge)
		}
	}
}

// TestCSharpAnonymousMethodsAndNestedLambdasHaveIndependentOwners checks callable syntax variants.
func TestCSharpAnonymousMethodsAndNestedLambdasHaveIndependentOwners(t *testing.T) {
	const source = `class User {
 void Sink(string value) {}
 void Run(string outer) {
  System.Action<string> action = delegate(string own) { Sink(own); Sink(outer); };
  System.Func<string, System.Action> nested = own => () => Sink(own);
 }
}`
	result, err := NewCSharpExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("anonymous.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closures, captures, owners := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closures[node.ID] = true
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures {
			captures[edge.From] = true
		}
		if edge.Kind == basetypes.EdgeCalls && (edge.Line == 4 || edge.Line == 5) {
			owners[edge.From] = true
		}
	}
	if len(closures) != 3 || len(captures) != 2 || len(owners) != 2 {
		t.Fatalf("closures=%v captures=%v call-owners=%v", closures, captures, owners)
	}
	for owner := range owners {
		if !closures[owner] {
			t.Fatalf("nested call owner is not its closure: %s", owner)
		}
	}
}

// TestCSharpUninitializedAssignmentUsesOriginalToken checks assignment targets and binding state.
func TestCSharpUninitializedAssignmentUsesOriginalToken(t *testing.T) {
	const source = `class User {
 int Run(int input) {
  int value;
  value = input;
  return value;
 }
}`
	result, err := NewCSharpExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("assignment.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	if lookup := result.LexicalIndex.Lookup("value", basetypes.LexicalPosition{Line: 5, Column: 10}); lookup.State != basetypes.LexicalBound {
		t.Fatalf("assigned local lookup=%+v", lookup)
	}
	var local, parameter, owner string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "value" {
			local = node.ID
			if node.StartLine != 3 || node.StartCol != 7 || node.Meta[basetypes.MetaLexicalDeclaration] != "3:7" {
				t.Fatalf("assignment target moved from declaration: %+v", node)
			}
		}
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			parameter = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "Run" {
			owner = node.ID
		}
	}
	assigned, returned := false, false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == parameter && edge.To == local && edge.Line == 4 {
			assigned = true
		}
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == local && edge.To == owner && edge.Line == 5 {
			returned = true
		}
	}
	if local == "" || !assigned || !returned {
		t.Fatalf("local=%s assigned=%t returned=%t", local, assigned, returned)
	}
}

// TestCSharpBareOverloadAndSelfInferenceStayUnresolved checks uncertainty without spelling fallbacks.
func TestCSharpBareOverloadAndSelfInferenceStayUnresolved(t *testing.T) {
	for _, source := range []string{
		`class User { void Execute(int value) {} void Execute(string value) {} void Run() { Execute(1); } }`,
		`class User { void Run() { var self = self; self.Execute(); } }`,
		`class Alpha { public void Execute() {} } class User { Alpha Make(int value) { return null; } Alpha Make(string value) { return null; } void Run() { var item = Make(1); item.Execute(); } }`,
	} {
		result, err := NewCSharpExtractor().Extract("ambiguous.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeCalls {
				continue
			}
			found = true
			if basetypes.ToNodeFromID(edge.To).IsResolved {
				t.Fatalf("ambiguous or recursive expression became definite: %+v", edge)
			}
		}
		if !found {
			t.Fatal("uncertain calls must remain in the graph")
		}
	}
}

// TestCSharpSameLineOverloadsKeepBothDeclarationIdentities prevents graph-node collapse.
func TestCSharpSameLineOverloadsKeepBothDeclarationIdentities(t *testing.T) {
	const source = `class User { void Execute(int value) {} void Execute(string value) {} void Run() { Execute(1); } }`
	result, err := NewCSharpExtractor().Extract("overloads.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	declarations := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Execute" {
			identity, _ := node.Meta[basetypes.MetaLexicalDeclaration].(string)
			declarations[identity] = node.StartCol
		}
	}
	if len(declarations) != 2 || declarations["1:19"] != 14 || declarations["1:46"] != 41 {
		t.Fatalf("same-line overload declarations=%v", declarations)
	}
}

// TestCSharpSameLineNestedTypesKeepDistinctIdentities prevents type and member-owner collapse.
func TestCSharpSameLineNestedTypesKeepDistinctIdentities(t *testing.T) {
	const source = `class A { class Slot {} } class B { class Slot {} }`
	result, err := NewCSharpExtractor().Extract("types.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	declarations := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Slot" {
			identity, _ := node.Meta[basetypes.MetaLexicalDeclaration].(string)
			declarations[identity] = node.StartCol
		}
	}
	if len(declarations) != 2 || declarations["1:17"] != 11 || declarations["1:43"] != 37 {
		t.Fatalf("same-line nested types=%v", declarations)
	}
}

// TestCSharpBodylessLocalFunctionRetainsUnresolvedCall avoids inventing executable owners.
func TestCSharpBodylessLocalFunctionRetainsUnresolvedCall(t *testing.T) {
	const source = `class User { void Run() { static extern void Missing(); Missing(); } }`
	result, err := NewCSharpExtractor().Extract("external.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "Missing" {
			t.Fatalf("bodyless local declaration became an executable owner: %+v", node)
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			if edge.Meta[basetypes.MetaLexicalState] != basetypes.LexicalBound {
				t.Fatalf("bodyless declaration lost name occupancy: %+v", edge)
			}
			return
		}
	}
	t.Fatal("bodyless local invocation disappeared")
}
