package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoClosureNode 验证闭包节点发射与 ID 格式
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
	// 通过 ParseToNode 解析 ID，验证关键字段而非硬编码格式字符串
	tn := basetypes.ParseToNode(closureNode.ID)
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

// TestGoClosureMemberOf 验证 EdgeMemberOf 指向外部函数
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
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && strings.Contains(e.To, "Runner") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to Runner")
	}
}

// TestGoClosureCaptures 验证闭包捕获外部变量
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

// TestGoClosureNoCaptureParams 验证参数不被误捕获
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

// TestGoClosureNoCaptureLocals 验证闭包内局部变量不被捕获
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

// TestGoClosureGoroutineSpawn 验证 go func() {...}() 发射 EdgeSpawns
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
			if mode, ok := e.Meta[basetypes.MetaMode].(string); !ok || mode != "goroutine" {
				t.Fatalf("expected spawn mode 'goroutine', got %v", mode)
			}
		}
	}
	if !hasSpawn {
		t.Fatal("expected EdgeSpawns from Runner to closure for go func()")
	}
}

// TestGoClosureNonSpawnNoEdge 验证非 go 启动的闭包不产生 EdgeSpawns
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

// TestGoClosureCapturesSelector 验证选择器表达式只捕获左操作数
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
	var hasCfgCapture bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta[basetypes.MetaName].(string); ok && name == "cfg" {
				hasCfgCapture = true
			}
		}
	}
	if !hasCfgCapture {
		t.Fatal("expected EdgeCaptures for 'cfg' (selector operand)")
	}
}
