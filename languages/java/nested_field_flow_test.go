package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaNestedSameNameFieldFlowKeepsExactOwners checks field updates and argument sources.
func TestJavaNestedSameNameFieldFlowKeepsExactOwners(t *testing.T) {
	source := []byte(`class OuterA {
 class Inner {
  int x;
  void sink(int v) {}
  void run() { this.x++; sink(this.x); }
 }
}

class OuterB {
 class Inner {
  int x;
  void sink(int v) {}
  void run() { this.x++; sink(this.x); }
 }
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
		{name: "full_only", opts: func() pipeline.ExtractOptions {
			opts := pipeline.FullValueFlowOptions()
			opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return opts
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.opts).Extract("Nested.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[int]string{}
			owners := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					fields[node.StartLine] = node.ID
				}
				if node.Kind == basetypes.KindMethod && node.Name == "run" {
					owners[node.StartLine] = node.ID
				}
			}
			for _, site := range []struct{ line, fieldLine int }{{5, 3}, {13, 11}} {
				field, owner := fields[site.fieldLine], owners[site.line]
				if field == "" || owner == "" {
					t.Fatalf("missing nodes at line %d: fields=%v owners=%v", site.line, fields, owners)
				}
				for _, access := range []struct {
					kind basetypes.EdgeKind
					col  int
				}{{basetypes.EdgeReads, 16}, {basetypes.EdgeWrites, 16}, {basetypes.EdgeReads, 31}} {
					count := 0
					for _, edge := range result.Edges {
						if edge.Kind == access.kind && edge.Line == site.line && edge.SourceCol == access.col {
							count++
							if edge.From != owner || edge.To != field {
								t.Errorf("%s at %d:%d = %s -> %s, want %s -> %s", access.kind, site.line, access.col, edge.From, edge.To, owner, field)
							}
						}
					}
					if count != 1 {
						t.Errorf("%s at %d:%d count=%d, want 1", access.kind, site.line, access.col, count)
					}
				}
				if mode.name != "default" {
					seen := false
					for _, edge := range result.Edges {
						if edge.Kind == basetypes.EdgeArgOf && edge.From == field && edge.Line == site.line {
							seen = true
						}
					}
					if !seen {
						t.Errorf("line %d missing field argument source %s", site.line, field)
					}
				}
			}
		})
	}
}

// TestJavaInheritedFieldFlowResolvesBaseField checks direct inherited member access.
func TestJavaInheritedFieldFlowResolvesBaseField(t *testing.T) {
	source := []byte(`class Base { int x; }
class Sub extends Base {
 void sink(int v) {}
 void run() { this.x++; sink(this.x); }
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
		{name: "full_only", opts: func() pipeline.ExtractOptions {
			opts := pipeline.FullValueFlowOptions()
			opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return opts
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.opts).Extract("Sub.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			field, owner := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "Base" {
					field = node.ID
				}
				if node.Kind == basetypes.KindMethod && node.Name == "run" {
					owner = node.ID
				}
			}
			if field == "" || owner == "" {
				t.Fatalf("missing Base.x or Sub.run: field=%s owner=%s", field, owner)
			}
			for _, access := range []struct {
				kind basetypes.EdgeKind
				col  int
			}{{basetypes.EdgeReads, 15}, {basetypes.EdgeWrites, 15}, {basetypes.EdgeReads, 30}} {
				count := 0
				for _, edge := range result.Edges {
					if edge.Kind == access.kind && edge.Line == 4 && edge.SourceCol == access.col {
						count++
						if edge.From != owner || edge.To != field {
							t.Errorf("%s at 4:%d = %s -> %s, want %s -> %s", access.kind, access.col, edge.From, edge.To, owner, field)
						}
					}
				}
				if count != 1 {
					t.Errorf("%s at 4:%d count=%d, want 1", access.kind, access.col, count)
				}
			}
			if mode.name != "default" {
				found := false
				for _, edge := range result.Edges {
					if edge.Kind == basetypes.EdgeArgOf && edge.From == field && edge.Line == 4 {
						found = true
					}
				}
				if !found {
					t.Error("missing inherited field argument source")
				}
			}
		})
	}
}

// TestJavaDeclaredFieldShadowsInheritedField keeps the nearest declaration.
func TestJavaDeclaredFieldShadowsInheritedField(t *testing.T) {
	source := []byte(`class Base { int x; }
class Sub extends Base {
 int x;
 void run() { this.x++; }
}`)
	for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaExtractorWithOptions(opts).Extract("Sub.java", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		fields := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindField && node.Name == "x" {
				fields[node.TypeName] = node.ID
			}
		}
		if fields["Base"] == "" || fields["Sub"] == "" {
			t.Fatalf("missing fields: %#v", fields)
		}
		seen := map[basetypes.EdgeKind]bool{}
		for _, edge := range result.Edges {
			if edge.Line == 4 && (edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites) {
				if seen[edge.Kind] || edge.To != fields["Sub"] {
					t.Errorf("declared field lost precedence: %#v", edge)
				}
				seen[edge.Kind] = true
			}
		}
		if !seen[basetypes.EdgeReads] || !seen[basetypes.EdgeWrites] {
			t.Errorf("missing declared field facts: %#v", seen)
		}
	}
}

// TestJavaPrivateParentFieldStaysUnresolved excludes an inaccessible inherited member.
// TestJavaMultilevelFieldFlowUsesNearestDeclaration checks Full-only argument sources.
func TestJavaMultilevelFieldFlowUsesNearestDeclaration(t *testing.T) {
	source := []byte(`class GrandBase { int x; }
class Middle extends GrandBase { }
class Leaf extends Middle {
 void sink(int value) {}
 void run() { this.x++; sink(this.x); }
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
		{name: "full_only", opts: func() pipeline.ExtractOptions {
			opts := pipeline.FullValueFlowOptions()
			opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return opts
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.opts).Extract("Leaf.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			field := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "GrandBase" {
					field = node.ID
				}
			}
			if field == "" {
				t.Fatal("missing GrandBase.x")
			}
			seen := map[basetypes.EdgeKind]bool{}
			for _, edge := range result.Edges {
				if edge.Line != 5 {
					continue
				}
				if edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites {
					if edge.To != field {
						t.Fatalf("wrong inherited field target: %#v", edge)
					}
					seen[edge.Kind] = true
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.From == field {
					seen[edge.Kind] = true
				}
			}
			if !seen[basetypes.EdgeReads] || !seen[basetypes.EdgeWrites] || mode.name != "default" && !seen[basetypes.EdgeArgOf] {
				t.Fatalf("missing inherited field facts: %#v", seen)
			}
		})
	}
}

// TestJavaPrivateParentFieldStaysUnresolved excludes an inaccessible inherited member.
func TestJavaPrivateParentFieldStaysUnresolved(t *testing.T) {
	source := []byte(`class Base { private int secret; }
class Sub extends Base { void run() { this.secret++; } }`)
	for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaExtractorWithOptions(opts).Extract("Sub.java", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, edge := range result.Edges {
			if edge.Line != 2 || (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) {
				continue
			}
			if basetypes.ToNodeFromID(edge.To).Name == "secret" && basetypes.ToNodeFromID(edge.To).IsResolved {
				t.Fatalf("private parent field was inherited: %#v", edge)
			}
		}
	}
}

// TestJavaQualifiedExternalParentDoesNotBorrowLocalField rejects a same-name local class.
func TestJavaQualifiedExternalParentDoesNotBorrowLocalField(t *testing.T) {
	source := []byte(`class Base { int x; }
class Sub extends external.Base { void run() { this.x++; } }`)
	for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaExtractorWithOptions(opts).Extract("Sub.java", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, edge := range result.Edges {
			if edge.Line == 2 && (edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites) && basetypes.ToNodeFromID(edge.To).Name == "x" {
				if basetypes.ToNodeFromID(edge.To).IsResolved || edge.Meta[basetypes.MetaScopeParent] != "external.Base" {
					t.Fatalf("qualified external parent borrowed local Base.x: %#v", edge)
				}
			}
		}
	}
}
