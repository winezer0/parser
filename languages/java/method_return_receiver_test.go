package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaMethodReturnChainedReceiver checks a call result used as a field receiver.
func TestJavaMethodReturnChainedReceiver(t *testing.T) {
	source := []byte(`class Box { int x; void send() {} }
class Holder { Box box; }
class Use {
  Holder makeHolder() { return new Holder(); }
  void sink(int value) {}
  void run() { sink(makeHolder().box.x); makeHolder().box.send(); }
}`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("method_chain.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldID, ownerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "Box" {
			fieldID = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "run" {
			ownerID = node.ID
		}
	}
	if fieldID == "" || ownerID == "" {
		t.Fatalf("missing nodes: field=%q owner=%q", fieldID, ownerID)
	}
	reads, args, calls := 0, 0, 0
	for _, edge := range result.Edges {
		if edge.Line != 6 {
			continue
		}
		if edge.Kind == basetypes.EdgeReads && edge.From == ownerID && edge.To == fieldID {
			reads++
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == fieldID {
			args++
		}
		if edge.Kind == basetypes.EdgeCalls && edge.From == ownerID && basetypes.ToNodeFromID(edge.To).Name == "send" && edge.Meta[basetypes.MetaReceiverType] == "Box" {
			calls++
		}
	}
	if reads != 1 || args != 1 || calls != 1 {
		t.Errorf("method return chain reads=%d args=%d calls=%d", reads, args, calls)
	}
}

// TestJavaParameterShadowsFieldReceiver keeps a same-name parameter's type.
func TestJavaParameterShadowsFieldReceiver(t *testing.T) {
	source := []byte(`class Box { int x; void send() {} }
class Other { int x; void send() {} }
class Use {
  Box worker;
  void sink(int value) {}
  void run(Other worker) { sink(worker.x); worker.send(); }
}`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("shadow.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var otherField, boxField, ownerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" {
			if node.TypeName == "Other" {
				otherField = node.ID
			}
			if node.TypeName == "Box" {
				boxField = node.ID
			}
		}
		if node.Kind == basetypes.KindMethod && node.Name == "run" {
			ownerID = node.ID
		}
	}
	if otherField == "" || boxField == "" || ownerID == "" {
		t.Fatalf("missing nodes: Other.x=%q Box.x=%q run=%q", otherField, boxField, ownerID)
	}
	reads, args, calls := 0, 0, 0
	for _, edge := range result.Edges {
		if edge.Line != 6 {
			continue
		}
		if (edge.Kind == basetypes.EdgeReads && edge.To == boxField) || (edge.Kind == basetypes.EdgeArgOf && edge.From == boxField) {
			t.Errorf("parameter borrowed Box.x: %#v", edge)
		}
		if edge.Kind == basetypes.EdgeReads && edge.From == ownerID && edge.To == otherField {
			reads++
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == javaAccessReadID(t, result, 6, "x") {
			args++
		}
		if edge.Kind == basetypes.EdgeCalls && edge.From == ownerID && basetypes.ToNodeFromID(edge.To).Name == "send" && edge.Meta[basetypes.MetaReceiverType] == "Other" {
			calls++
		}
	}
	if reads != 1 || args != 1 || calls != 1 {
		t.Errorf("shadowed receiver reads=%d args=%d calls=%d", reads, args, calls)
	}
}

// TestJavaMethodReturnReceiverUsesArity selects the matching overload only.
func TestJavaMethodReturnReceiverUsesArity(t *testing.T) {
	source := []byte(`class Box { int x; }
class OtherBox { int x; }
class Holder { Box box; }
class OtherHolder { OtherBox box; }
class Use {
  Holder makeHolder() { return new Holder(); }
  OtherHolder makeHolder(int value) { return new OtherHolder(); }
  void sink(int value) {}
  void run() {
    sink(makeHolder().box.x);
    sink(makeHolder(1).box.x);
  }
}`)
	result, err := NewJavaExtractor().Extract("overload_chain.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" {
			fields[node.TypeName] = node.ID
		}
	}
	if fields["Box"] == "" || fields["OtherBox"] == "" {
		t.Fatalf("missing fields: %#v", fields)
	}
	want := map[int]string{10: fields["Box"], 11: fields["OtherBox"]}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || (edge.Line != 10 && edge.Line != 11) || basetypes.ToNodeFromID(edge.To).Name != "x" {
			continue
		}
		seen[edge.Line]++
		if edge.To != want[edge.Line] {
			t.Errorf("line %d field=%q, want %q", edge.Line, edge.To, want[edge.Line])
		}
	}
	if seen[10] != 1 || seen[11] != 1 {
		t.Errorf("field reads=%#v, want one per call", seen)
	}
}

// TestJavaTypedCrossClassMethodReturn keeps the call's declared receiver class.
func TestJavaTypedCrossClassMethodReturn(t *testing.T) {
	source := []byte(`class Box { int x; void send() {} }
class OtherBox { int x; }
class Holder { Box box; }
class OtherHolder { OtherBox box; }
class Supplier { Holder makeHolder() { return new Holder(); } }
class Use {
  OtherHolder makeHolder() { return new OtherHolder(); }
  void sink(int value) {}
  void run(Supplier supplier) { sink(supplier.makeHolder().box.x); supplier.makeHolder().box.send(); }
}`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("cross_class_chain.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var boxField, otherField, ownerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" {
			if node.TypeName == "Box" {
				boxField = node.ID
			}
			if node.TypeName == "OtherBox" {
				otherField = node.ID
			}
		}
		if node.Kind == basetypes.KindMethod && node.Name == "run" {
			ownerID = node.ID
		}
	}
	if boxField == "" || otherField == "" || ownerID == "" {
		t.Fatalf("missing nodes: Box.x=%q OtherBox.x=%q run=%q", boxField, otherField, ownerID)
	}
	reads, args, calls := 0, 0, 0
	for _, edge := range result.Edges {
		if edge.Line != 9 {
			continue
		}
		if (edge.Kind == basetypes.EdgeReads && edge.To == otherField) || (edge.Kind == basetypes.EdgeArgOf && edge.From == otherField) {
			t.Errorf("borrowed Use.makeHolder return: %#v", edge)
		}
		if edge.Kind == basetypes.EdgeReads && edge.From == ownerID && edge.To == boxField {
			reads++
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == boxField {
			args++
		}
		if edge.Kind == basetypes.EdgeCalls && edge.From == ownerID && basetypes.ToNodeFromID(edge.To).Name == "send" && edge.Meta[basetypes.MetaReceiverType] == "Box" {
			calls++
		}
	}
	if reads != 1 || args != 1 || calls != 1 {
		t.Errorf("cross-class chain reads=%d args=%d calls=%d", reads, args, calls)
	}
}

// TestJavaSameArityReturnOverloads follows only an exact argument type match.
func TestJavaSameArityReturnOverloads(t *testing.T) {
	source := []byte(`class Box { int x; }
class OtherBox { int x; }
class Holder { Box box; }
class OtherHolder { OtherBox box; }
class Use {
  Holder makeHolder(String value) { return new Holder(); }
  OtherHolder makeHolder(int value) { return new OtherHolder(); }
  void sink(int value) {}
  void run() {
    sink(makeHolder("text").box.x);
    sink(makeHolder(1).box.x);
  }
}`)
	result, err := NewJavaExtractor().Extract("same_arity.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" {
			fields[node.TypeName] = node.ID
		}
	}
	if fields["Box"] == "" || fields["OtherBox"] == "" {
		t.Fatalf("missing fields: %#v", fields)
	}
	want := map[int]string{10: fields["Box"], 11: fields["OtherBox"]}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || (edge.Line != 10 && edge.Line != 11) || basetypes.ToNodeFromID(edge.To).Name != "x" {
			continue
		}
		seen[edge.Line]++
		if edge.To != want[edge.Line] {
			t.Errorf("line %d field=%q, want %q", edge.Line, edge.To, want[edge.Line])
		}
	}
	if seen[10] != 1 || seen[11] != 1 {
		t.Errorf("same-arity field reads=%#v", seen)
	}
}

// TestJavaExternalReturnChainKeepsUnresolvedFacts preserves call-linked evidence.
func TestJavaExternalReturnChainKeepsUnresolvedFacts(t *testing.T) {
	source := []byte(`class ExternalUse {
  void sink(int value) {}
  void run(ExternalSupplier supplier) { sink(supplier.makeHolder().box.x); supplier.makeHolder().box.send(); }
}`)
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(opts).Extract("ExternalUse.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	reads, args, calls := 0, 0, 0
	for _, edge := range result.Edges {
		if edge.Line != 3 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if edge.Kind == basetypes.EdgeReads && target.Name == "x" {
			reads++
			if target.IsResolved || edge.Meta[basetypes.MetaReceiverCallSite] == "" || edge.Meta[basetypes.MetaReceiverFieldPath] != "box" {
				t.Errorf("field evidence: %#v", edge)
			}
		}
		if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.From).Name == "x" {
			args++
			if edge.Meta[basetypes.MetaReceiverCallSite] == "" || edge.Meta[basetypes.MetaReceiverFieldPath] != "box" {
				t.Errorf("argument evidence: %#v", edge)
			}
		}
		if edge.Kind == basetypes.EdgeCalls && target.Name == "send" {
			calls++
			if edge.Meta[basetypes.MetaReceiverCallSite] == "" || edge.Meta[basetypes.MetaReceiverFieldPath] != "box" {
				t.Errorf("call evidence: %#v", edge)
			}
		}
	}
	if reads != 1 || args != 1 || calls != 1 {
		t.Fatalf("unresolved chain facts reads=%d args=%d calls=%d", reads, args, calls)
	}
}

// TestJavaExternalMultihopReturnKeepsFieldPath preserves ordered receiver evidence.
func TestJavaExternalMultihopReturnKeepsFieldPath(t *testing.T) {
	const source = `class Use {
 void sink(int value) {}
 void run(Supplier supplier) { sink(supplier.make().mid.node.x); }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("multihop-use.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	reads, args := 0, 0
	for _, edge := range result.Edges {
		if edge.Line != 3 || basetypes.ToNodeFromID(edge.To).Name != "x" {
			continue
		}
		if edge.Kind == basetypes.EdgeReads {
			reads++
		}
		if edge.Kind == basetypes.EdgeArgOf {
			args++
		}
		if edge.Meta[basetypes.MetaReceiverFieldPath] != "mid.node" || edge.Meta[basetypes.MetaReceiverCallSite] == "" {
			t.Errorf("multihop receiver evidence=%#v", edge.Meta)
		}
	}
	if reads != 1 || args != 0 {
		t.Errorf("multihop reads=%d argument edges to field target=%d", reads, args)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 3 && edge.Meta[basetypes.MetaReceiverFieldPath] == "mid.node" {
			args++
		}
	}
	if args != 1 {
		t.Errorf("multihop argument evidence count=%d", args)
	}
}
