package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpNullableReceiverKeepsDeclaredFieldTarget checks nullable references.
func TestCSharpNullableReceiverKeepsDeclaredFieldTarget(t *testing.T) {
	const source = `public class Profile { public string Name { get; set; } }
public class Reader {
    public string Read(Profile? profile) { return profile.Name; }
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCSharpExtractorWithOptions(mode.options).Extract("nullable.cs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, field := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "Read" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "Name" && node.Meta[basetypes.MetaReceiver] == "Profile" {
					field = node.ID
				}
			}
			if owner == "" || field == "" {
				t.Fatalf("owner=%q field=%q", owner, field)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.To == field {
					return
				}
			}
			t.Fatal("nullable receiver did not resolve Profile.Name")
		})
	}
}

// TestCSharpNestedFieldReadUsesFieldType checks the owner of a chained field read.
func TestCSharpNestedFieldReadUsesFieldType(t *testing.T) {
	const source = `public class Child { public int Value; }
public class Parent { public Child Next; }
public class Reader { public int Read(Parent parent) { return parent.Next.Value; } }`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCSharpExtractorWithOptions(mode.opts).Extract("nested.cs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, next, value := "", "", ""
			fieldTypes := map[string]any{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "Read" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "Next" && node.TypeName == "Parent" {
					next = node.ID
					fieldTypes["Next"] = node.Meta[basetypes.MetaFieldType]
				}
				if node.Kind == basetypes.KindField && node.Name == "Value" && node.TypeName == "Child" {
					value = node.ID
					fieldTypes["Value"] = node.Meta[basetypes.MetaFieldType]
				}
			}
			if owner == "" || next == "" || value == "" {
				t.Fatalf("owner=%q next=%q value=%q", owner, next, value)
			}
			seen := map[string]bool{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.Line == 3 {
					seen[edge.To] = true
				}
			}
			if !seen[next] || !seen[value] || len(seen) != 2 {
				t.Fatalf("field reads=%v types=%v, want Parent.Next and Child.Value", seen, fieldTypes)
			}
		})
	}
}

// TestCSharpNestedFieldWriteUsesFieldType checks a chained assignment target.
func TestCSharpNestedFieldWriteUsesFieldType(t *testing.T) {
	const source = `public class Child { public int Value; }
public class Parent { public Child Next; }
public class Writer { public void Write(Parent parent, int value) { parent.Next.Value = value; } }`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCSharpExtractorWithOptions(mode.opts).Extract("nested_write.cs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, next, value := "", "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "Write" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "Next" && node.TypeName == "Parent" {
					next = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "Value" && node.TypeName == "Child" {
					value = node.ID
				}
			}
			if owner == "" || next == "" || value == "" {
				t.Fatalf("owner=%q next=%q value=%q", owner, next, value)
			}
			reads, writes := map[string]bool{}, map[string]bool{}
			for _, edge := range result.Edges {
				if edge.From != owner || edge.Line != 3 {
					continue
				}
				if edge.Kind == basetypes.EdgeReads {
					reads[edge.To] = true
				}
				if edge.Kind == basetypes.EdgeWrites {
					writes[edge.To] = true
				}
			}
			if !reads[next] || len(reads) != 1 || !writes[value] || len(writes) != 1 {
				t.Fatalf("reads=%v writes=%v, want Next read and Value write", reads, writes)
			}
		})
	}
}
