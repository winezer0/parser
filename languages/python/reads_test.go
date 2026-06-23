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
		if e.Kind == basetypes.EdgeReads && strings.Contains(string(e.To), "name") {
			readEdge = true
		}
		if e.Kind == basetypes.EdgeWrites && strings.Contains(string(e.To), "name") {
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
		if e.Kind == basetypes.EdgeWrites && strings.Contains(string(e.To), "value") {
			writeEdge = true
		}
		if e.Kind == basetypes.EdgeReads && strings.Contains(string(e.To), "value") {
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
		if strings.Contains(string(e.To), "data") {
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
