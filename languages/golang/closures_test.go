package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// TestGoClosureNode validates closure node emission with ID format
func TestGoClosureNode(t *testing.T) {
	src := []byte(`package main

func Outer() {
	_ = func() int { return 42 }
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureNode = n
			break
		}
	}
	if closureNode == nil {
		t.Fatal("expected KindClosure node")
	}
	// Parse IDs via ParseToNode, validating key fields instead of hard-coded format strings
	tn := result.EndpointIdentity(closureNode.ID)
	if tn.NodeKind != basetypes.KindClosure {
		t.Fatalf("closure ID kind mismatch: got %q", tn.NodeKind)
	}
	if !strings.HasPrefix(closureNode.Name, "closure@") {
		t.Fatalf("closure name should start with 'closure@', got %s", closureNode.Name)
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatalf("expected is_closure meta on closure node")
	}
}

// TestGoClosureMaterializesLexicalDeclarations verifies default extraction binds closure parameters and locals.
func TestGoClosureMaterializesLexicalDeclarations(t *testing.T) {
	src := []byte(`package main

func consume(string) {}

func Runner() {
	fn := func(network string) {
		addr := network
		consume(addr)
	}
	_ = fn
}
`)
	result, err := NewGoExtractor().Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closureID, localID, paramID := "", "", ""
	for _, node := range result.Nodes {
		switch {
		case node.Kind == basetypes.KindClosure:
			closureID = node.ID
		case node.Kind == basetypes.KindLocal && node.Name == "addr":
			localID = node.ID
		case node.Kind == basetypes.KindParam && node.Name == "network":
			paramID = node.ID
		}
	}
	if closureID == "" || localID == "" || paramID == "" {
		t.Fatalf("closure declarations missing: closure=%q local=%q param=%q", closureID, localID, paramID)
	}
	var localRead, closureCall bool
	for _, edge := range result.Edges {
		localRead = localRead || edge.Kind == basetypes.EdgeReferences && edge.From == closureID && edge.To == localID
		closureCall = closureCall || edge.Kind == basetypes.EdgeCalls && edge.From == closureID && result.EdgeTargetIdentity(edge).Name == "consume"
	}
	if !localRead || !closureCall {
		t.Fatalf("closure ownership missing: local_read=%t closure_call=%t", localRead, closureCall)
	}
}

// TestGoClosureMemberOf verifies that EdgeMemberOf points to an external function
func TestGoClosureMemberOf(t *testing.T) {
	src := []byte(`package main

func Runner() {
	fn := func() int { return 1 }
	_ = fn
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && result.EdgeTargetIdentity(e).SymbolName() == "Runner" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to Runner")
	}
}

// TestGoClosureCaptures verifies that closures capture external variables
func TestGoClosureCaptures(t *testing.T) {
	src := []byte(`package main

func Outer() {
	msg := "hello"
	fn := func() string { return msg }
	_ = fn
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	var hasMsgCapture bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta[basetypes.MetaName].(string); ok && name == "msg" {
				hasMsgCapture = true
			}
		}
	}
	if !hasMsgCapture {
		t.Fatal("expected EdgeCaptures for 'msg' on closure")
	}
}

// TestGoClosureNoCaptureParams verifies that parameters are not accidentally captured
func TestGoClosureNoCaptureParams(t *testing.T) {
	src := []byte(`package main

func Outer() {
	fn := func(s string) string { return s }
	_ = fn
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta[basetypes.MetaName].(string); ok && name == "s" {
				t.Fatalf("parameter 's' should not be captured")
			}
		}
	}
}

// TestGoClosureNoCaptureLocals verifies that local variables within the closure are not captured
func TestGoClosureNoCaptureLocals(t *testing.T) {
	src := []byte(`package main

func Outer() {
	fn := func() int {
		x := 42
		return x
	}
	_ = fn
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta[basetypes.MetaName].(string); ok && name == "x" {
				t.Fatalf("local variable 'x' should not be captured")
			}
		}
	}
}

// TestGoClosureGoroutineSpawn Verify go func() {...}() Emit EdgeSpawns
func TestGoClosureGoroutineSpawn(t *testing.T) {
	src := []byte(`package main

import "fmt"

func Runner() {
	go func() {
		fmt.Println("hello")
	}()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	var hasSpawn bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeSpawns && e.To == closureID {
			hasSpawn = true
			if mode, ok := e.Meta[basetypes.MetaMode].(string); !ok || mode != basetypes.MetaModeGoroutine {
				t.Fatalf("expected spawn mode 'goroutine', got %v", mode)
			}
		}
	}
	if !hasSpawn {
		t.Fatal("expected EdgeSpawns from Runner to closure for go func()")
	}
}

// TestGoClosureNonSpawnNoEdge verifies that non-go-initiated closures do not generate EdgeSpawns
func TestGoClosureNonSpawnNoEdge(t *testing.T) {
	src := []byte(`package main

func Runner() []int {
	fn := func() int { return 42 }
	return []int{fn()}
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeSpawns {
			t.Fatalf("expected no EdgeSpawns for non-go closure, got %s -> %s", e.From, e.To)
		}
	}
}

// TestGoClosureCapturesSelector verifies that the selector expression only captures the left operand.
func TestGoClosureCapturesSelector(t *testing.T) {
	src := []byte(`package main

type Config struct{ Name string }

func Runner(cfg Config) {
	fn := func() string { return cfg.Name }
	_ = fn
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && edge.From == closureID && edge.Meta[basetypes.MetaName] == "cfg" {
			return
		}
	}
	t.Fatal("expected EdgeCaptures for 'cfg' (selector operand)")
}

// TestGoClosureDeclarationFormsStayLocal verifies closure declarations do not become captures.
func TestGoClosureDeclarationFormsStayLocal(t *testing.T) {
	src := []byte(`package main

func Runner(items []string, shared string) {
	fn := func() (result string) {
		var declared = shared
		const label = "label"
		for index, value := range items {
			local := value
			result = declared + label + local
			_ = index
		}
		return result
	}
	_ = fn
}
`)
	result, err := NewGoExtractor().Extract("closure-declarations.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closureID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("missing closure")
	}
	captures := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && edge.From == closureID {
			name, _ := edge.Meta[basetypes.MetaName].(string)
			captures[name] = true
		}
	}
	if !captures["shared"] || !captures["items"] {
		t.Fatalf("external captures=%v", captures)
	}
	for _, local := range []string{"result", "declared", "label", "index", "value", "local"} {
		if captures[local] {
			t.Fatalf("closure-local declaration captured: %s in %v", local, captures)
		}
	}
}

// TestGoClosureMaterializesConstDeclaration verifies closure constants receive local nodes and reads.
func TestGoClosureMaterializesConstDeclaration(t *testing.T) {
	src := []byte(`package main

func consume(string) {}

func Runner() {
	fn := func() {
		const label = "ready"
		consume(label)
	}
	_ = fn
}
`)
	result, err := NewGoExtractor().Extract("closure-const.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closureID, constID := "", ""
	for _, node := range result.Nodes {
		switch {
		case node.Kind == basetypes.KindClosure:
			closureID = node.ID
		case node.Kind == basetypes.KindLocal && node.Name == "label":
			constID = node.ID
		}
	}
	if closureID == "" || constID == "" {
		t.Fatalf("closure constant nodes missing: closure=%q constant=%q", closureID, constID)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == closureID && edge.To == constID {
			return
		}
	}
	t.Fatal("missing closure read of local constant")
}

// TestGoNestedClosuresKeepOwnershipAndCaptures verifies inner closures have their own owner and capture facts.
func TestGoNestedClosuresKeepOwnershipAndCaptures(t *testing.T) {
	src := []byte(`package main

func consume(string) {}

func Runner(shared string) {
	outer := func() {
		inner := func() { consume(shared) }
		inner()
	}
	outer()
}

`)
	result, err := NewGoExtractor().Extract("nested-closures.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closures := []*basetypes.Node{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closures = append(closures, node)
		}
	}
	if len(closures) != 2 {
		t.Fatalf("closure nodes = %d, want 2", len(closures))
	}
	outer, inner := closures[0], closures[1]
	if outer.StartLine > inner.StartLine {
		outer, inner = inner, outer
	}
	memberOfInner, captureShared := false, false
	for _, edge := range result.Edges {
		memberOfInner = memberOfInner || edge.Kind == basetypes.EdgeMemberOf && edge.From == inner.ID && edge.To == outer.ID
		captureShared = captureShared || edge.Kind == basetypes.EdgeCaptures && edge.From == inner.ID && edge.Meta[basetypes.MetaName] == "shared"
	}
	if !memberOfInner || !captureShared {
		t.Fatalf("nested closure facts: member_of=%t capture_shared=%t", memberOfInner, captureShared)
	}
}

// TestGoClosureValueReferences distinguishes binding declarations from captured value references.
func TestGoClosureValueReferences(t *testing.T) {
	const source = `package p
type record struct { Field string }
func run(param string, obj record, values []string) {
	const constant = "value"
	local := param
	for index, item := range values {
		_ = index
		_ = item
	}
	_ = obj.Field
	_ = local
}`
	want := map[int]map[string]bool{
		3:  {"param": false, "obj": false, "values": false},
		4:  {"constant": false},
		5:  {"local": false, "param": true},
		6:  {"index": false, "item": false, "values": true},
		7:  {"index": true},
		8:  {"item": true},
		10: {"obj": true},
		11: {"local": true},
	}
	seen := map[int]map[string]bool{}
	root := parseGo(t, source)
	walkGoNodes(root, func(node *sitter.Node) bool {
		if node == nil || node.Type() != "identifier" {
			return true
		}
		line := int(node.StartPoint().Row) + 1
		name := node.Content([]byte(source))
		expected, ok := want[line][name]
		if !ok {
			return true
		}
		if got := isGoClosureValueRef(node); got != expected {
			t.Errorf("line %d identifier %q reference=%t, want %t", line, name, got, expected)
		}
		if seen[line] == nil {
			seen[line] = map[string]bool{}
		}
		seen[line][name] = true
		return true
	})
	for line, expectedByName := range want {
		for name := range expectedByName {
			if !seen[line][name] {
				t.Errorf("missing identifier %q on line %d", name, line)
			}
		}
	}
}
