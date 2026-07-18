package python

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPyFieldReadWrite_SimpleAttrAccess(t *testing.T) {
	src := []byte(`class User:
    def __init__(self):
        self.name = "alice"
    def greet(self):
        print(self.name)
`)

	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}

	var readEdge, writeEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads && strings.Contains(e.To, "name") {
			readEdge = true
		}
		if e.Kind == basetypes.EdgeWrites && strings.Contains(e.To, "name") {
			writeEdge = true
		}
	}
	if !writeEdge {
		t.Fatal("expected EdgeWrites for self.name = ...")
	}
	if !readEdge {
		t.Fatal("expected EdgeReads for self.name in print()")
	}
}

func TestPyFieldReadWrite_ChainedAccess(t *testing.T) {
	src := []byte(`class Config:
    def __init__(self):
        self.value = 42
    def get(self):
        return self.value
`)

	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}

	var writeEdge, readEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeWrites && strings.Contains(e.To, "value") {
			writeEdge = true
		}
		if e.Kind == basetypes.EdgeReads && strings.Contains(e.To, "value") {
			readEdge = true
		}
	}
	if !writeEdge {
		t.Fatal("expected EdgeWrites for self.value = 42")
	}
	if !readEdge {
		t.Fatal("expected EdgeReads for self.value in return")
	}
}

func TestPyFieldReadWrite_ExplicitObjectAttrAccess(t *testing.T) {
	src := []byte(`class Item:
    def set(self, val):
        self.data = val
    def get(self):
        return self.data

def process():
    item = Item()
    x = item.data
    item.data = 99
`)

	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}

	var readCount, writeCount int
	for _, e := range result.Edges {
		if strings.Contains(e.To, "data") {
			if e.Kind == basetypes.EdgeReads {
				readCount++
			}
			if e.Kind == basetypes.EdgeWrites {
				writeCount++
			}
		}
	}
	if readCount < 1 {
		t.Fatal("expected at least 1 EdgeReads for data (self.data + item.data)")
	}
	if writeCount < 1 {
		t.Fatal("expected at least 1 EdgeWrites for data (self.data = val + item.data = 99)")
	}
}

// TestPyFieldReadWriteNoDuplicate 测试不会出现重复边（BUG-008�?
func TestPyFieldReadWriteNoDuplicate(t *testing.T) {
	src := []byte(`class User:
    def __init__(self):
        self.name = "alice"
    def greet(self):
        self.name = "bob"
        return self.name
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}

	// Count reads and writes for "name" attribute
	readCount := 0
	writeCount := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "name" {
				readCount++
			}
		}
		if e.Kind == basetypes.EdgeWrites {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "name" {
				writeCount++
			}
		}
	}

	// self.name in __init__ = 1 write
	// self.name in greet = 1 write + 1 read
	// Total: 1 read, 2 writes (no duplicates)
	if readCount != 1 {
		t.Errorf("expected 1 EdgeReads for name, got %d", readCount)
	}
	if writeCount != 2 {
		t.Errorf("expected 2 EdgeWrites for name, got %d", writeCount)
	}
}

func TestPyFieldReadWrite_CallTargetDoesNotEmitAttributeRead(t *testing.T) {
	src := []byte(`class Service:
    def fetch(self):
        return 1

class Use:
    def run(self):
        svc = Service()
        return svc.fetch()
`)

	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}

	readCount := 0
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReads {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		if toNode.NodeKind == basetypes.KindField && toNode.Name == "fetch" {
			readCount++
		}
	}
	if readCount != 0 {
		t.Fatalf("expected 0 EdgeReads for call target attribute fetch, got %d", readCount)
	}
}

func TestPyFieldReadWrite_AugmentedAssignmentNoDuplicateReadWrite(t *testing.T) {
	src := []byte(`class Counter:
    def bump(self):
        self.value += 1
`)

	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}

	readCount := 0
	writeCount := 0
	for _, e := range result.Edges {
		toNode := basetypes.ParseToNode(e.To)
		if toNode.NodeKind != basetypes.KindField || toNode.Name != "value" {
			continue
		}
		if e.Kind == basetypes.EdgeReads {
			readCount++
		}
		if e.Kind == basetypes.EdgeWrites {
			writeCount++
		}
	}
	if readCount != 0 {
		t.Fatalf("expected 0 EdgeReads for augmented assignment target attribute, got %d", readCount)
	}
	if writeCount != 1 {
		t.Fatalf("expected 1 EdgeWrites for augmented assignment target attribute, got %d", writeCount)
	}
}
