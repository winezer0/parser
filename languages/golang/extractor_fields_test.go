package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestDocAndVisibility documentation comments and visibility
func TestDocAndVisibility(t *testing.T) {
	src := []byte(`package main

// Hello greets the user.
// It also returns nothing.
func Hello() {}

// helper is internal.
func helper() {}

// Server is the HTTP server.
type Server struct{}

// Start brings the server up.
func (s *Server) Start() {}

// MaxRetries is the cap.
const MaxRetries = 3
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	byID := map[string]*basetypes.Node{}
	for _, n := range result.Nodes {
		byID[n.ID] = n
	}

	hello := byID[basetypes.ToNode{
		FilePath:   "main.go",
		Name:       "Hello",
		QualName:   "main.Hello",
		NodeKind:   basetypes.KindFunction,
		StartLine:  5,
		StartCol:   0,
		PkgName:    "main",
		Language:   basetypes.LanguageGo,
		ArgCount:   basetypes.ArityPtr(basetypes.ExactArity(0)),
		IsResolved: true,
	}.ToNodeID()]
	if hello == nil {
		t.Fatal("expected Hello node")
	}
	if hello.Meta == nil {
		t.Fatal("expected Hello Meta")
	}
	if doc, ok := hello.Meta[basetypes.MetaDoc].(string); !ok || doc == "" {
		t.Error("expected non-empty doc for Hello")
	}
	if vis, ok := hello.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
		t.Errorf("expected visibility 'public', got %v", hello.Meta[basetypes.MetaVisibility])
	}

	server := byID[basetypes.ToNode{
		FilePath:   "main.go",
		Name:       "Server",
		QualName:   "main.Server",
		NodeKind:   basetypes.KindType,
		StartLine:  11,
		StartCol:   0,
		PkgName:    "main",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()]
	if server == nil {
		t.Fatal("expected Server node")
	}
	if vis, ok := server.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
		t.Errorf("expected visibility 'public', got %v", server.Meta[basetypes.MetaVisibility])
	}

	mr := byID[basetypes.ToNode{
		FilePath:   "main.go",
		Name:       "MaxRetries",
		QualName:   "main.MaxRetries",
		NodeKind:   basetypes.KindConstant,
		StartLine:  17,
		StartCol:   0,
		PkgName:    "main",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()]
	if mr == nil {
		t.Fatal("expected MaxRetries node")
	}
	if vis, ok := mr.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
		t.Errorf("expected visibility 'public', got %v", mr.Meta[basetypes.MetaVisibility])
	}
}

// TestStructFieldNodes structure field nodes
func TestStructFieldNodes(t *testing.T) {
	src := []byte(`package main

// User holds the basics.
type User struct {
	// Name is the public name.
	Name string
	age  int
	*Base
	pkg.Embedded
}

type Base struct{}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("user.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	byID := map[string]*basetypes.Node{}
	for _, n := range result.Nodes {
		byID[n.ID] = n
	}

	name := byID[basetypes.ToNode{
		FilePath:   "user.go",
		Name:       "Name",
		QualName:   "main.User.Name",
		NodeKind:   basetypes.KindField,
		StartLine:  6,
		StartCol:   0,
		PkgName:    "main",
		TypeName:   "User",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()]
	if name == nil {
		t.Fatal("expected User.Name field")
	}
	if name.Kind != basetypes.KindField {
		t.Errorf("expected KindField, got %v", name.Kind)
	}
	if vis, ok := name.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
		t.Errorf("expected visibility 'public', got %v", name.Meta[basetypes.MetaVisibility])
	}

	age := byID[basetypes.ToNode{
		FilePath:   "user.go",
		Name:       "age",
		QualName:   "main.User.age",
		NodeKind:   basetypes.KindField,
		StartLine:  7,
		StartCol:   0,
		PkgName:    "main",
		TypeName:   "User",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()]
	if age == nil {
		t.Fatal("expected User.age field")
	}
	if vis, ok := age.Meta[basetypes.MetaVisibility].(string); !ok || vis != "private" {
		t.Errorf("expected visibility 'private', got %v", age.Meta[basetypes.MetaVisibility])
	}

	// Embed pointer field
	base := byID[basetypes.ToNode{
		FilePath:   "user.go",
		Name:       "Base",
		QualName:   "main.User.Base",
		NodeKind:   basetypes.KindField,
		StartLine:  8,
		StartCol:   0,
		PkgName:    "main",
		TypeName:   "User",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()]
	if base == nil {
		t.Error("expected User.Base embedded field")
	}

	// Qualified name embedded field
	emb := byID[basetypes.ToNode{
		FilePath:   "user.go",
		Name:       "Embedded",
		QualName:   "main.User.Embedded",
		NodeKind:   basetypes.KindField,
		StartLine:  9,
		StartCol:   0,
		PkgName:    "main",
		TypeName:   "User",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()]
	if emb == nil {
		t.Error("expected User.Embedded embedded field")
	}

	composeEdges := edgesOfKind(result.Edges, basetypes.EdgeComposes)
	if len(composeEdges) != 2 {
		t.Fatalf("expected two embedded composition edges, got %d", len(composeEdges))
	}
	for _, edge := range composeEdges {
		if edge.Meta[basetypes.MetaCompositionKind] != basetypes.CompositionKindEmbedded || edge.Meta[basetypes.MetaPromotesMethods] != true {
			t.Errorf("expected embedded method-promotion metadata, got %v", edge.Meta)
		}
		target := basetypes.ToNodeFromID(edge.To)
		wantPointer := target.Name == "Base"
		if edge.Meta[basetypes.MetaEmbeddedPointer] != wantPointer {
			t.Errorf("embedded pointer metadata for %q = %v, want %v", target.Name, edge.Meta[basetypes.MetaEmbeddedPointer], wantPointer)
		}
		if target.Name == "Embedded" && target.PkgName != "pkg" {
			t.Errorf("qualified embedded target package = %q, want pkg", target.PkgName)
		}
	}

	// MemberOf edge should connect field → owner type
	memberOf := edgesOfKind(result.Edges, basetypes.EdgeMemberOf)
	nameNodeID := basetypes.ToNode{
		FilePath:   "user.go",
		Name:       "Name",
		QualName:   "main.User.Name",
		NodeKind:   basetypes.KindField,
		StartLine:  6,
		StartCol:   0,
		PkgName:    "main",
		TypeName:   "User",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()
	userNodeID := basetypes.ToNode{
		FilePath:   "user.go",
		Name:       "User",
		QualName:   "main.User",
		NodeKind:   basetypes.KindType,
		StartLine:  4,
		StartCol:   0,
		PkgName:    "main",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()
	hasNameToUser := false
	for _, edge := range memberOf {
		if string(edge.From) == nameNodeID && string(edge.To) == userNodeID {
			hasNameToUser = true
		}
	}
	if !hasNameToUser {
		t.Error("missing MemberOf edge User.Name → User")
	}
}

// TestFieldWrites EdgeWrites assignment/increment/decrement selector
func TestFieldWrites(t *testing.T) {
	src := []byte(`package main

type Server struct {
	port int
	addr string
}

func (s *Server) SetPort(p int) {
	s.port = p
	s.addr += "x"
	s.port++
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("server.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	writes := edgesOfKind(result.Edges, basetypes.EdgeWrites)
	if len(writes) < 3 {
		t.Fatalf("expected >=3 EdgeWrites, got %d", len(writes))
	}

	hasPort, hasAddr := false, false
	hasRecvType := false
	for _, w := range writes {
		toNode := basetypes.ToNodeFromID(w.To)
		if toNode.NodeKind == basetypes.KindField && toNode.Name == "port" {
			hasPort = true
		}
		if toNode.NodeKind == basetypes.KindField && toNode.Name == "addr" {
			hasAddr = true
		}
		// Verify receiver_type is set
		if w.Meta != nil {
			if rt, _ := w.Meta[basetypes.MetaReceiverType].(string); rt == "Server" {
				hasRecvType = true
			}
		}
	}
	if !hasPort {
		t.Error("expected EdgeWrites to port field")
	}
	if !hasAddr {
		t.Error("expected EdgeWrites to addr field")
	}
	if !hasRecvType {
		t.Error("expected EdgeWrites with receiver_type=Server")
	}
}

// TestFieldReads_SelectorValue Selector value reading EdgeReads
func TestFieldReads_SelectorValue(t *testing.T) {
	src := []byte(`package main

type Server struct {
	port int
	addr string
}

func (s *Server) Snapshot() (int, string) {
	return s.port, s.addr
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("server.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	reads := edgesOfKind(result.Edges, basetypes.EdgeReads)
	hasPort, hasAddr := false, false
	hasRecvType := false
	for _, r := range reads {
		toNode := basetypes.ToNodeFromID(r.To)
		if toNode.NodeKind == basetypes.KindField && toNode.Name == "port" {
			hasPort = true
		}
		if toNode.NodeKind == basetypes.KindField && toNode.Name == "addr" {
			hasAddr = true
		}
		// Verify receiver_type is set
		if r.Meta != nil {
			if rt, _ := r.Meta[basetypes.MetaReceiverType].(string); rt == "Server" {
				hasRecvType = true
			}
		}
	}
	if !hasPort {
		t.Error("expected EdgeReads to port field")
	}
	if !hasAddr {
		t.Error("expected EdgeReads to addr field")
	}
	if !hasRecvType {
		t.Error("expected EdgeReads with receiver_type=Server")
	}
}

// TestFieldWrites_TrackedReceiver Write edge with receiver type
func TestFieldWrites_TrackedReceiver(t *testing.T) {
	src := []byte(`package main

type Cfg struct{ port int }

func main() {
	c := Cfg{port: 8080}
	c.port = 9090
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	writes := edgesOfKind(result.Edges, basetypes.EdgeWrites)
	if len(writes) == 0 {
		t.Fatal("expected EdgeWrites")
	}

	hasReceiverType := false
	for _, w := range writes {
		if w.Meta != nil {
			if rt, _ := w.Meta[basetypes.MetaReceiverType].(string); rt == "Cfg" {
				hasReceiverType = true
			}
		}
	}
	if !hasReceiverType {
		t.Error("expected EdgeWrites with receiver_type=Cfg when receiver is tenv-tracked")
	}
}

// TestGoSQLCallsiteRPC tests SQL RPC call detection (client.rpc('fn_name'))
func TestGoSQLCallsiteRPC(t *testing.T) {
	src := []byte(`package main

import "github.com/supabase-community/supabase-go"

func Handler(client *supabase.Client) {
	client.rpc('get_users', map[string]any{})
}
`)
	result, err := NewGoExtractor().Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := e.To
			if strings.Contains(to, "QualName:sqlfn") {
				found = true
				if !strings.HasPrefix(to, "UNRS::") {
					t.Fatalf("expected UNRS:: prefix, got %s", to)
				}
				if len(e.Vias) != 1 || e.Vias[0] != basetypes.ViaSQLCallsite {
					t.Fatalf("expected vias=[sql.callsite], got %v", e.Vias)
				}
				if e.Meta == nil || e.Meta[basetypes.MetaSQLFunction] != "get_users" {
					t.Fatalf("expected sql_function=get_users, got %v", e.Meta[basetypes.MetaSQLFunction])
				}
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls with QualName:sqlfn (UNRS format) from RPC call")
	}
}

func TestGoSQLCallsitesKeepSameLineOwners(t *testing.T) {
	src := []byte("package main\nfunc first(client any) { client.rpc(\"first_fn\") }; func second(client any) { client.rpc(\"second_fn\") }\n")
	result, err := NewGoExtractor().Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
	}
	got := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite {
			got[edge.Meta[basetypes.MetaSQLFunction].(string)] = edge.From
		}
	}
	if got["first_fn"] != owners["first"] || got["second_fn"] != owners["second"] {
		t.Fatalf("SQL owners=%v, want first=%s second=%s", got, owners["first"], owners["second"])
	}
}

func TestGoSQLCallsiteInsideClosureUsesClosureOwner(t *testing.T) {
	src := []byte("package main\nfunc outer(client any) { query := func() { client.rpc(\"nested_fn\") }; _ = query }\n")
	result, err := NewGoExtractor().Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var functionID, closureID, sqlOwner string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			functionID = node.ID
		}
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite {
			sqlOwner = edge.From
		}
	}
	if functionID == "" || closureID == "" || sqlOwner != closureID || sqlOwner == functionID {
		t.Fatalf("function=%q closure=%q SQL owner=%q, want closure", functionID, closureID, sqlOwner)
	}
}

// TestGoSQLCallsiteNoMatch tests non-RPC calls without false positives
func TestGoSQLCallsiteNoMatch(t *testing.T) {
	src := []byte(`package main

func Handler() {
	process("no_rpc_here")
}
`)
	result, err := NewGoExtractor().Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := e.To
			if strings.Contains(to, "QualName:sqlfn") {
				t.Fatalf("unexpected SQL callsite edge: %s", to)
			}
		}
	}
}
