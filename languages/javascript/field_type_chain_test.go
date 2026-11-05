package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSConstructorFieldTypeResolvesChainedAccess checks explicit field initializer evidence.
func TestJSConstructorFieldTypeResolvesChainedAccess(t *testing.T) {
	source := []byte("class Child { x = 0; }\nclass Parent { child = new Child(); }\n" +
		"function run() { const p = new Parent(); p.child.x = 1; }\n")
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("field_chain.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		var childField, xField string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindField && node.Name == "child" && node.Meta[basetypes.MetaReceiver] == "Parent" {
				childField = node.ID
				if node.Meta[basetypes.MetaFieldType] != "Child" {
					t.Errorf("Parent.child type = %#v", node.Meta[basetypes.MetaFieldType])
				}
			}
			if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "Child" {
				xField = node.ID
			}
		}
		if childField == "" || xField == "" {
			t.Fatalf("missing Parent.child or Child.x: %q %q", childField, xField)
		}
		writes := 0
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeWrites && edge.Line == 3 && basetypes.ToNodeFromID(edge.From).Name == "run" {
				writes++
				if edge.To != xField {
					t.Errorf("chained write = %#v, want Child.x", edge)
				}
			}
		}
		if writes != 1 {
			t.Errorf("chained writes = %d, want 1", writes)
		}
	}
}

// TestJSStaticConstructorFieldRetainsType checks static field metadata and chaining.
func TestJSStaticConstructorFieldRetainsType(t *testing.T) {
	source := []byte("class Child { x = 0; }\nclass Parent { static child = new Child(); }\n" +
		"function run() { Parent.child.x = 1; }\n")
	result, err := NewJavaScriptExtractor().Extract("static_chain.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var xField string
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField {
			continue
		}
		if node.Name == "child" && node.Meta[basetypes.MetaReceiver] == "Parent" {
			if node.Meta[basetypes.MetaIsStatic] != true || node.Meta[basetypes.MetaFieldType] != "Child" {
				t.Errorf("static Parent.child metadata = %#v", node.Meta)
			}
		}
		if node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "Child" {
			xField = node.ID
		}
	}
	if xField == "" {
		t.Fatal("missing Child.x")
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.Line == 3 && basetypes.ToNodeFromID(edge.From).Name == "run" {
			seen++
			if edge.To != xField {
				t.Errorf("static chained write = %#v, want Child.x", edge)
			}
		}
	}
	if seen != 1 {
		t.Errorf("static chained writes = %d, want 1", seen)
	}
}

// TestJSFullOnlyChainedFieldArgumentUsesDeclaredField follows two field levels.
func TestJSFullOnlyChainedFieldArgumentUsesDeclaredField(t *testing.T) {
	source := []byte("class Child { x = 0; }\n" +
		"class Parent { child = new Child(); run() { sink(this.child.x); sink((new Child()).x); } }\n")
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaScriptExtractorWithOptions(options).Extract("field_flow.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var xField string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "Child" {
			xField = node.ID
		}
	}
	if xField == "" {
		t.Fatal("missing Child.x")
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			seen++
			if edge.From != xField {
				t.Errorf("chained field source = %#v, want Child.x", edge)
			}
		}
	}
	if seen != 2 {
		t.Errorf("chained argument facts = %d, want 2", seen)
	}
}

// TestJSFullOnlyStaticFieldArgumentUsesClassEvidence checks a class receiver.
func TestJSFullOnlyStaticFieldArgumentUsesClassEvidence(t *testing.T) {
	source := []byte("class Box { static token = 1; }\nfunction run() { sink(Box.token); sink(Box['token']); }\n")
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaScriptExtractorWithOptions(options).Extract("static_source.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "token" && node.Meta[basetypes.MetaReceiver] == "Box" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("missing Box.token")
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 && basetypes.ToNodeFromID(edge.To).Name == "sink" && edge.From == fieldID {
			seen++
		}
	}
	if seen != 2 {
		t.Errorf("static field argument facts = %d, want 2", seen)
	}
}

// TestJSVarBindingCarriesConstructorType checks function-scoped var evidence.
func TestJSVarBindingCarriesConstructorType(t *testing.T) {
	source := []byte("class Box { token = 1; }\nfunction run() { var item = new Box(); sink(item.token); }\n")
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("var_field.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		var fieldID string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindField && node.Name == "token" && node.Meta[basetypes.MetaReceiver] == "Box" {
				fieldID = node.ID
			}
		}
		if fieldID == "" {
			t.Fatal("missing Box.token")
		}
		seen := 0
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 && basetypes.ToNodeFromID(edge.From).Name == "$access_value" && basetypes.ToNodeFromID(edge.To).Name == "sink" {
				seen++
			}
		}
		if seen != 1 {
			t.Errorf("var field argument facts = %d", seen)
		}
	}
}

// TestJSNumericAndUnknownReceiversDoNotClaimDeclaredField checks uncertain access.
func TestJSNumericAndUnknownReceiversDoNotClaimDeclaredField(t *testing.T) {
	source := []byte("class Box { x = 1; }\nfunction run(obj) { const p = new Box(); sink(p[1], obj.x); }\n")
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaScriptExtractorWithOptions(options).Extract("uncertain_fields.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "Box" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("missing Box.x")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 && edge.From == fieldID && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			t.Errorf("uncertain receiver claimed Box.x: %#v", edge)
		}
	}
}
