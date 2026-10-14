package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSFieldEdge_IndexSignature verifies index signature is extracted as a field node
func TestTSFieldEdge_IndexSignature(t *testing.T) {
	src := []byte(`class DynamicConfig {
  [key: string]: any;
}

`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "key" {
			found = true
			if n.Meta[basetypes.MetaReceiver] != "DynamicConfig" {
				t.Errorf("expected receiver DynamicConfig, got %v", n.Meta[basetypes.MetaReceiver])
			}
			if n.Meta[basetypes.MetaIsIndexSig] != true {
				t.Errorf("expected is_index_sig=true, got %v", n.Meta[basetypes.MetaIsIndexSig])
			}
			if n.Meta[basetypes.MetaFieldType] != "any" {
				t.Errorf("expected field_type any, got %v", n.Meta[basetypes.MetaFieldType])
			}
			// verify ID format
			parsed := basetypes.ToNodeFromID(n.ID)
			if parsed.NodeKind != basetypes.KindField {
				t.Errorf("expected KindField, got %s", parsed.NodeKind)
			}
			break
		}
	}
	if !found {
		t.Fatal("index signature field 'key' not found")
	}

	// verify member_of edge
	var foundEdge bool
	var ownerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "DynamicConfig" {
			ownerID = node.ID
		}
	}
	if ownerID == "" {
		t.Fatal("missing DynamicConfig type node")
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf {
			to := basetypes.ToNodeFromID(e.To)
			if to.NodeKind == basetypes.KindType && to.Name == "DynamicConfig" {
				if e.To != ownerID {
					t.Fatalf("index signature owner = %q, want emitted type ID %q", e.To, ownerID)
				}
				foundEdge = true
			}
		}
	}
	if !foundEdge {
		t.Error("expected member_of edge from index signature to DynamicConfig")
	}
}

// TestTSIndexSignaturesBindExactSameLineContainers checks class and interface owner IDs.
func TestTSIndexSignaturesBindExactSameLineContainers(t *testing.T) {
	src := []byte(`class Left { [key: string]: number; } class Right { [key: string]: boolean; }
interface Named { [key: string]: string; }`)
	result, err := NewTypeScriptExtractor().Extract("same-line-index.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface {
			owners[node.Name] = node.ID
		}
	}
	seen := map[string]bool{}
	for _, field := range result.Nodes {
		if field.Kind != basetypes.KindField || field.Meta[basetypes.MetaIsIndexSig] != true {
			continue
		}
		owner, _ := field.Meta[basetypes.MetaReceiver].(string)
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeMemberOf && edge.From == field.ID && edge.To == owners[owner] {
				seen[owner] = true
			}
		}
	}
	for _, owner := range []string{"Left", "Right", "Named"} {
		if !seen[owner] {
			t.Errorf("missing exact index signature member_of owner %s", owner)
		}
	}
}

// TestTSParameterPropertiesBindNearestSameNameClass checks scoped member ownership.
func TestTSParameterPropertiesBindNearestSameNameClass(t *testing.T) {
	src := []byte(`function first() { class Box { constructor(public value: string) {} } }
function second() { class Box { constructor(public value: number) {} } }`)
	result, err := NewTypeScriptExtractor().Extract("duplicate-box.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[int]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Box" {
			owners[node.StartLine] = node.ID
		}
	}
	if len(owners) != 2 {
		t.Fatalf("Box owners=%v, want two", owners)
	}
	for _, field := range result.Nodes {
		if field.Kind != basetypes.KindField || field.Meta[basetypes.MetaIsConstructorParam] != true || field.Name != "value" {
			continue
		}
		want := owners[field.StartLine]
		if want == "" {
			t.Fatalf("missing owner on line %d", field.StartLine)
		}
		var found bool
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeMemberOf && edge.From == field.ID && edge.To == want {
				found = true
			}
		}
		if !found {
			t.Errorf("parameter property on line %d does not belong to its Box", field.StartLine)
		}
	}
}

// TestTSMethodsAndPropertiesBindNearestSameNameClass checks scoped declaration identity.
func TestTSMethodsAndPropertiesBindNearestSameNameClass(t *testing.T) {
	src := []byte(`function first() { class Box { value: string; run() {} } }
function second() { class Box { value: number; run() {} } }`)
	result, err := NewTypeScriptExtractor().Extract("duplicate-class-members.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[int]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Box" {
			owners[node.StartLine] = node.ID
		}
	}
	seen := map[string]bool{}
	for _, node := range result.Nodes {
		if (node.Kind != basetypes.KindField || node.Name != "value") && (node.Kind != basetypes.KindMethod || node.Name != "run") {
			continue
		}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeMemberOf && edge.From == node.ID && edge.To == owners[node.StartLine] {
				seen[string(node.Kind)+":"+node.ID] = true
			}
		}
	}
	if len(owners) != 2 || len(seen) != 4 {
		t.Fatalf("same-name class owners=%v exact member edges=%v, want two owners and four members", owners, seen)
	}
}

// TestTSFieldEdge_ConstructorParamProps verifies constructor parameter properties are extracted as field nodes
func TestTSFieldEdge_ConstructorParamProps(t *testing.T) {
	src := []byte(`class UserService {
  constructor(
    public name: string,
    private _token: string,
    protected db: Database,
  ) {}
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	expected := map[string]struct {
		visibility string
		fieldType  string
	}{
		"name":   {"public", "string"},
		"_token": {"private", "string"},
		"db":     {"protected", "Database"},
	}

	var found int
	var ownerID string
	fieldIDs := make(map[string]string, len(expected))
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "UserService" {
			ownerID = n.ID
		}
		if n.Kind != basetypes.KindField {
			continue
		}
		exp, ok := expected[n.Name]
		if !ok {
			continue
		}
		found++
		fieldIDs[n.Name] = n.ID
		if n.Meta[basetypes.MetaIsConstructorParam] != true {
			t.Errorf("%s: expected is_constructor_param=true, got %v", n.Name, n.Meta[basetypes.MetaIsConstructorParam])
		}
		if n.Meta[basetypes.MetaVisibility] != exp.visibility {
			t.Errorf("%s: expected visibility %s, got %v", n.Name, exp.visibility, n.Meta[basetypes.MetaVisibility])
		}
		if n.Meta[basetypes.MetaFieldType] != exp.fieldType {
			t.Errorf("%s: expected field_type %s, got %v", n.Name, exp.fieldType, n.Meta[basetypes.MetaFieldType])
		}
		if n.Meta[basetypes.MetaReceiver] != "UserService" {
			t.Errorf("%s: expected receiver UserService, got %v", n.Name, n.Meta[basetypes.MetaReceiver])
		}
	}
	if found != len(expected) {
		t.Fatalf("expected %d constructor param props, found %d", len(expected), found)
	}
	if ownerID == "" {
		t.Fatal("expected UserService type node")
	}
	for name, fieldID := range fieldIDs {
		foundOwner := false
		for _, edge := range result.Edges {
			if edge.From == fieldID && edge.To == ownerID && edge.Kind == basetypes.EdgeMemberOf {
				foundOwner = true
				break
			}
		}
		if !foundOwner {
			t.Errorf("%s: expected member_of edge to canonical UserService node", name)
		}
	}
}

// TestTSFieldEdge_InterfaceProperty verifies interface properties are extracted as field nodes
func TestTSFieldEdge_InterfaceProperty(t *testing.T) {
	src := []byte(`interface DatabaseConfig {
  host: string;
  port?: number;
  readonly password: string;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	expected := map[string]string{
		"host":     "string",
		"port":     "number",
		"password": "string",
	}
	var ownerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindInterface && node.Name == "DatabaseConfig" {
			ownerID = node.ID
		}
	}
	if ownerID == "" {
		t.Fatal("missing DatabaseConfig interface")
	}

	var found int
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindField {
			continue
		}
		wantType, ok := expected[n.Name]
		if !ok {
			continue
		}
		found++
		var member bool
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeMemberOf && edge.From == n.ID && edge.To == ownerID {
				member = true
			}
		}
		if !member {
			t.Errorf("%s property missing exact interface member_of target", n.Name)
		}
		if n.Meta[basetypes.MetaIsInterface] != true {
			t.Errorf("%s: expected is_interface=true, got %v", n.Name, n.Meta[basetypes.MetaIsInterface])
		}
		if n.Meta[basetypes.MetaFieldType] != wantType {
			t.Errorf("%s: expected field_type %s, got %v", n.Name, wantType, n.Meta[basetypes.MetaFieldType])
		}
		if n.Meta[basetypes.MetaReceiver] != "DatabaseConfig" {
			t.Errorf("%s: expected receiver DatabaseConfig, got %v", n.Name, n.Meta[basetypes.MetaReceiver])
		}
	}
	if found != len(expected) {
		t.Fatalf("expected %d interface properties, found %d", len(expected), found)
	}
}

// TestTSFieldEdge_CombinedScenario combined scenario verification
func TestTSFieldEdge_CombinedScenario(t *testing.T) {
	src := []byte(`interface RequestBody {
  action: string;
  [key: string]: any;
}

class ApiService {
  constructor(
    private apiKey: string,
    public endpoint: string,
  ) {}
  private cache: Map<string, any> = new Map();
  [key: string]: any;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fieldIndex := map[string]map[string]any{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			fieldIndex[n.Name] = n.Meta
		}
	}

	// Interface fields
	if meta, ok := fieldIndex["action"]; ok {
		if meta[basetypes.MetaIsInterface] != true {
			t.Error("action should be interface field")
		}
	}

	// Index signatures
	if meta, ok := fieldIndex["key"]; ok {
		if meta[basetypes.MetaIsIndexSig] != true {
			t.Error("key should be index signature")
		}
	}

	// Constructor param props
	if meta, ok := fieldIndex["apiKey"]; ok {
		if meta[basetypes.MetaIsConstructorParam] != true {
			t.Error("apiKey should be constructor param prop")
		}
		if meta[basetypes.MetaVisibility] != "private" {
			t.Errorf("apiKey should be private, got %v", meta[basetypes.MetaVisibility])
		}
	}
	if meta, ok := fieldIndex["endpoint"]; ok {
		if meta[basetypes.MetaIsConstructorParam] != true {
			t.Error("endpoint should be constructor param prop")
		}
		if meta[basetypes.MetaVisibility] != "public" {
			t.Errorf("endpoint should be public, got %v", meta[basetypes.MetaVisibility])
		}
	}

	// Regular field
	if meta, ok := fieldIndex["cache"]; ok {
		if meta[basetypes.MetaVisibility] != "private" {
			t.Errorf("cache should be private, got %v", meta[basetypes.MetaVisibility])
		}
	} else {
		t.Error("regular field 'cache' should be extracted")
	}
}
