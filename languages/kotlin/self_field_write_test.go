package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinSelfFieldWritesResolveToDeclaredField checks member writes and local shadows.
func TestKotlinSelfFieldWritesResolveToDeclaredField(t *testing.T) {
	const source = `class Box {
 var x: Int = 0
 fun update(v: Int) {
  this.x = v
  x = v
 }
 fun shadow(v: Int) {
  var x: Int = 1
  x = v
 }
 fun block(v: Int) {
  if (v > 0) {
   var x: Int = v
   x = v
  }
  x = v
 }
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(mode.opts).Extract("Box.kt", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var fieldID string
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindField && node.Name == "x" {
					fieldID = node.ID
				}
			}
			if fieldID == "" {
				t.Fatal("missing field x")
			}
			writes := map[int]bool{}
			for _, edge := range result.Edges {
				if edge != nil && edge.Kind == basetypes.EdgeWrites && edge.To == fieldID {
					writes[edge.Line] = true
				}
			}
			if !writes[4] || !writes[5] || !writes[16] {
				t.Fatalf("self writes = %#v, want lines 4, 5, and 16", writes)
			}
			if writes[9] || writes[14] {
				t.Fatalf("local shadow incorrectly writes field: %#v", writes)
			}
		})
	}
}

// TestKotlinObjectSelfWrite resolves this against a singleton object's field.
func TestKotlinObjectSelfWrite(t *testing.T) {
	const source = `object Singleton {
 var x: Int = 0
 fun update() { this.x = 1 }
}`
	result, err := NewKotlinExtractor().Extract("Singleton.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldID string
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "Singleton" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("missing Singleton.x field")
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeWrites && edge.Line == 3 && edge.To == fieldID {
			return
		}
	}
	t.Fatal("this.x write did not resolve to Singleton.x")
}

// TestKotlinFieldValueFlow connects member writes and reads to their declared field.
func TestKotlinFieldValueFlow(t *testing.T) {
	const source = `class Box {
 var x: Int = 0
 fun update(v: Int) {
  this.x = v
  x = v
  val copy = x
 }
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(mode.opts).Extract("Box.kt", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var fieldID, paramID, localID string
			for _, node := range result.Nodes {
				if node == nil {
					continue
				}
				switch {
				case node.Kind == basetypes.KindField && node.Name == "x":
					fieldID = node.ID
				case node.Kind == basetypes.KindParam && node.Name == "v":
					paramID = node.ID
				case node.Kind == basetypes.KindLocal && node.Name == "copy":
					localID = node.ID
				}
			}
			if fieldID == "" || paramID == "" || localID == "" {
				t.Fatalf("missing field/param/local IDs: %q %q %q", fieldID, paramID, localID)
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				if edge.From == paramID && edge.To == fieldID && (edge.Line == 4 || edge.Line == 5) {
					seen[edge.Line] = true
				}
				if edge.From == fieldID && edge.To == localID && edge.Line == 6 {
					seen[6] = true
				}
			}
			if !seen[4] || !seen[5] || !seen[6] {
				t.Fatalf("member value flow sites = %#v, want 4, 5, 6", seen)
			}
		})
	}
}

// TestKotlinFieldReadAfterBlockShadow uses the field after an inner local expires.
func TestKotlinFieldReadAfterBlockShadow(t *testing.T) {
	const source = `class Box {
 var x: Int = 0
 fun read(v: Int) {
  if (v > 0) {
   var x: Int = v
   val inner = x
  }
  val outer = x
 }
}`
	for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewKotlinExtractorWithOptions(opts).Extract("Box.kt", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		var fieldID, localXID, innerID, outerID string
		for _, node := range result.Nodes {
			if node == nil {
				continue
			}
			switch {
			case node.Kind == basetypes.KindField && node.Name == "x":
				fieldID = node.ID
			case node.Kind == basetypes.KindLocal && node.Name == "inner":
				innerID = node.ID
			case node.Kind == basetypes.KindLocal && node.Name == "x" && node.StartLine == 5:
				localXID = node.ID
			case node.Kind == basetypes.KindLocal && node.Name == "outer":
				outerID = node.ID
			}
		}
		if fieldID == "" || localXID == "" || innerID == "" || outerID == "" {
			t.Fatalf("missing declared nodes: field=%q local=%q inner=%q outer=%q", fieldID, localXID, innerID, outerID)
		}
		var outerFromField, innerFromField, innerFromLocal bool
		for _, edge := range result.Edges {
			if edge == nil || edge.Kind != basetypes.EdgeValueFlow {
				continue
			}
			if edge.From == fieldID {
				outerFromField = outerFromField || edge.To == outerID && edge.Line == 8
				innerFromField = innerFromField || edge.To == innerID
			}
			if edge.From == localXID && edge.To == innerID && edge.Line == 6 {
				innerFromLocal = true
			}
		}
		if !outerFromField || innerFromField || !innerFromLocal {
			t.Fatalf("field flow: outer=%t innerFromField=%t innerFromLocal=%t", outerFromField, innerFromField, innerFromLocal)
		}
	}
}

// TestKotlinBareFieldReadFacts keeps structural reads on the visible field.
func TestKotlinBareFieldReadFacts(t *testing.T) {
	const source = `class Box {
 var x: Int = 0
 fun read(v: Int) {
  if (v > 0) {
   var x: Int = v
   val inner = x
  }
  val outer = x
 }
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, opts := range []pipeline.ExtractOptions{
		{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true, pipeline.StageFullValueFlow: true}},
		pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions(), fullOnly,
	} {
		result, err := NewKotlinExtractorWithOptions(opts).Extract("Box.kt", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		var fieldID, methodID string
		for _, node := range result.Nodes {
			if node != nil && node.Kind == basetypes.KindField && node.Name == "x" {
				fieldID = node.ID
			}
			if node != nil && node.Kind == basetypes.KindMethod && node.Name == "read" {
				methodID = node.ID
			}
		}
		if fieldID == "" || methodID == "" {
			t.Fatalf("missing field or method: %q %q", fieldID, methodID)
		}
		var outerReads, innerReads int
		for _, edge := range result.Edges {
			if edge == nil || edge.Kind != basetypes.EdgeReads || edge.To != fieldID {
				continue
			}
			if edge.Line == 8 && edge.SourceCol == 15 && edge.From == methodID {
				outerReads++
			}
			if edge.Line == 6 {
				innerReads++
			}
		}
		if outerReads != 1 || innerReads != 0 {
			t.Fatalf("field reads outer=%d inner=%d", outerReads, innerReads)
		}
	}
}

// TestKotlinBareFieldReadsInExpressions keeps direct field reads in calls, assignments and returns.
func TestKotlinBareFieldReadsInExpressions(t *testing.T) {
	const source = `class Box {
 var x: Int = 0
 fun use(v: Int): Int {
  sink(x)
  var copy = v
  copy = x
  return x
 }
 fun sink(value: Int) {}
}`
	for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewKotlinExtractorWithOptions(opts).Extract("Box.kt", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		var fieldID, ownerID string
		for _, node := range result.Nodes {
			if node == nil {
				continue
			}
			if node.Kind == basetypes.KindField && node.Name == "x" {
				fieldID = node.ID
			}
			if node.Kind == basetypes.KindMethod && node.Name == "use" {
				ownerID = node.ID
			}
		}
		if fieldID == "" || ownerID == "" {
			t.Fatalf("missing field or owner: %q %q", fieldID, ownerID)
		}
		got := map[int]int{}
		for _, edge := range result.Edges {
			if edge != nil && edge.Kind == basetypes.EdgeReads && edge.From == ownerID && edge.To == fieldID {
				got[edge.Line]++
			}
		}
		if got[4] != 1 || got[6] != 1 || got[7] != 1 || len(got) != 3 {
			t.Fatalf("bare field read sites = %#v", got)
		}
	}
}
