package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCDeclaredFieldsAndReceiverAccess checks type shape and canonical field targets in both flow modes.
func TestCDeclaredFieldsAndReceiverAccess(t *testing.T) {
	source := []byte(`struct Point {
    const int *next;
    int values[4];
    int (*callback)(int);
    int *left, right;
    int x;
};
void run(struct Point *ptr) {
    struct Point *local = ptr;
    local->x = 1;
    int value = ptr->x;
}
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCExtractorWithOptions(mode.options).Extract("types.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{"next": "const int *", "values": "int [4]", "callback": "int (*)(int)", "left": "int *", "right": "int", "x": "int"}
			var functionID, fieldID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					functionID = node.ID
				}
				if node.Kind != basetypes.KindField {
					continue
				}
				want, ok := fields[node.Name]
				if !ok {
					continue
				}
				if got := node.Meta[basetypes.MetaFieldType]; got != want {
					t.Errorf("field %s type = %#v, want %q", node.Name, got, want)
				}
				if node.Name == "x" {
					fieldID = node.ID
				}
				delete(fields, node.Name)
			}
			if len(fields) != 0 || functionID == "" || fieldID == "" {
				t.Errorf("missing fields=%v function=%q x=%q", fields, functionID, fieldID)
			}
			access := map[basetypes.EdgeKind]bool{basetypes.EdgeReads: false, basetypes.EdgeWrites: false}
			for _, edge := range result.Edges {
				if edge.From != functionID {
					continue
				}
				if _, ok := access[edge.Kind]; !ok {
					continue
				}
				if edge.To != fieldID || edge.Meta[basetypes.MetaReceiverType] != "Point" {
					t.Errorf("noncanonical %s edge: target=%q meta=%#v", edge.Kind, edge.To, edge.Meta)
				}
				access[edge.Kind] = true
			}
			for kind, found := range access {
				if !found {
					t.Errorf("missing %s edge to Point.x", kind)
				}
			}
			fullStatus := basetypes.StageStatus("")
			for _, report := range result.Quality.StageReports {
				if report.Stage == basetypes.StageFullValueFlow {
					fullStatus = report.Status
				}
			}
			wantStatus := basetypes.StageStatusSkipped
			if mode.name == "full" {
				wantStatus = basetypes.StageStatusSuccess
			}
			if fullStatus != wantStatus {
				t.Errorf("full value flow status = %q, want %q", fullStatus, wantStatus)
			}
		})
	}
}

// TestCLocalDeclaratorsPreserveTypes checks per-declarator type shape in both flow modes.
func TestCLocalDeclaratorsPreserveTypes(t *testing.T) {
	source := []byte(`void run(void) {
    int *left, right;
    const int numbers[4];
    int (*callback)(int);
}

`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCExtractorWithOptions(mode.options).Extract("locals.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"left": "int *", "right": "int", "numbers": "const int [4]", "callback": "int (*)(int)"}
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindLocal {
					continue
				}
				declared, ok := want[node.Name]
				if !ok {
					continue
				}
				if got := node.Meta[basetypes.MetaFieldType]; got != declared {
					t.Errorf("local %s declared type = %#v, want %q", node.Name, got, declared)
				}
				found := false
				for _, edge := range result.Edges {
					if edge.From != node.ID || edge.Kind != basetypes.EdgeTypedAs {
						continue
					}
					if edge.Meta[basetypes.MetaDeclaredType] != declared || basetypes.ToNodeFromID(edge.To).Name != "int" {
						t.Errorf("local %s type edge = %#v", node.Name, edge)
					}
					found = true
				}
				if (node.Name == "left" || node.Name == "right") && !found {
					t.Errorf("missing typed_as for %s", node.Name)
				}
				if (node.Name == "callback" || node.Name == "numbers") && found {
					t.Errorf("composite type should use references, not typed_as")
				}
				delete(want, node.Name)
			}
			if len(want) > 0 {
				t.Errorf("missing local nodes: %v", want)
			}
		})
	}
}

// TestCStructTypeEdgesUseNamedTarget checks that C tag keywords stay in raw text, not target IDs.
func TestCStructTypeEdgesUseNamedTarget(t *testing.T) {
	source := []byte(`struct Point { int x; };
struct Point *make(struct Point *arg) {
    struct Point *local = arg;
    return local;
}

`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCExtractorWithOptions(mode.options).Extract("tags.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			found := map[string]bool{"return": false, "param": false, "local": false}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReturns && edge.Kind != basetypes.EdgeTypedAs {
					continue
				}
				name := basetypes.ToNodeFromID(edge.From).Name
				switch name {
				case "make":
					if edge.Kind != basetypes.EdgeReturns {
						continue
					}
					name = "return"
				case "arg":
					name = "param"
				case "local":
				default:
					continue
				}
				if got := basetypes.ToNodeFromID(edge.To).Name; got != "Point" {
					t.Errorf("%s target = %q, want Point", name, got)
				}
				found[name] = true
			}
			for name, ok := range found {
				if !ok {
					t.Errorf("missing %s type edge", name)
				}
			}
		})
	}
}

// TestCLocalBaseTypeForms verifies C tag, alias, and sized primitive declarations.
func TestCLocalBaseTypeForms(t *testing.T) {
	tests := []struct {
		name, prelude, declaration, local, raw, target string
	}{
		{name: "struct", prelude: "struct Point { int x; };", declaration: "struct Point point;", local: "point", raw: "struct Point", target: "Point"},
		{name: "union", prelude: "union Value { int x; };", declaration: "union Value value;", local: "value", raw: "union Value", target: "Value"},
		{name: "enum", prelude: "enum Flag { Ready };", declaration: "enum Flag flag;", local: "flag", raw: "enum Flag", target: "Flag"},
		{name: "alias", prelude: "typedef int Amount;", declaration: "Amount amount;", local: "amount", raw: "Amount", target: "Amount"},
		{name: "sized", declaration: "unsigned long count;", local: "count", raw: "unsigned long", target: "unsigned long"},
		{name: "static", declaration: "static int cached;", local: "cached", raw: "int", target: "int"},
		{name: "register_qualified", declaration: "register volatile int reg;", local: "reg", raw: "volatile int", target: "int"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(tt.prelude + "\nvoid run(void) { " + tt.declaration + " }\n")
			result, err := NewCExtractor().Extract("forms.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var localID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindLocal && node.Name == tt.local {
					localID = node.ID
					if got := node.Meta[basetypes.MetaFieldType]; got != tt.raw {
						t.Errorf("raw type = %#v, want %q", got, tt.raw)
					}
				}
			}
			if localID == "" {
				t.Fatal("missing local")
			}
			for _, edge := range result.Edges {
				if edge.From == localID && edge.Kind == basetypes.EdgeTypedAs {
					if got := basetypes.ToNodeFromID(edge.To).Name; got != tt.target {
						t.Errorf("type target = %q, want %q", got, tt.target)
					}
					return
				}
			}
			t.Fatal("missing typed_as")
		})
	}
}

// TestCFieldAccessUsesLexicalBinding checks that a nested shadow does not leak across blocks.
func TestCFieldAccessUsesLexicalBinding(t *testing.T) {
	source := []byte(`struct A { int x; };
struct B { int x; };
void run(struct A *p) {
    int first = p->x;
    {
        struct B *p;
        int middle = p->x;
    }
    int last = p->x;
}
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCExtractorWithOptions(mode.options).Extract("shadow.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					fields[node.Meta[basetypes.MetaReceiver].(string)] = node.ID
				}
			}
			want := map[int]string{4: fields["A"], 7: fields["B"], 9: fields["A"]}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads || basetypes.ToNodeFromID(edge.From).Name != "run" {
					continue
				}
				target, ok := want[edge.Line]
				if !ok || target == "" || edge.To != target {
					t.Errorf("line %d read target = %q, want %q", edge.Line, edge.To, target)
				}
				delete(want, edge.Line)
			}
			if len(want) != 0 {
				t.Errorf("missing field reads: %#v", want)
			}
		})
	}
}
