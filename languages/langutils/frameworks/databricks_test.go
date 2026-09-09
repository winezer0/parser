package frameworks

import (
	"strings"
	"sync"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestDatabricksRegexCacheConcurrent verifies that parallel parsing safely reuses the regular cache.
func TestDatabricksRegexCacheConcurrent(t *testing.T) {
	const workers = 32
	var group sync.WaitGroup
	group.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer group.Done()
			if !IsDatabricksSourceFile("job.py", []byte("# Databricks notebook source\nprint(1)\n")) {
				t.Error("expected Databricks source")
			}
			_ = databricksSep("#")
		}()
	}
	group.Wait()
}

func TestIsDatabricksSourceFile(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		src      string
		expected bool
	}{
		{"python notebook", "etl/job.py", "# Databricks notebook source\nimport pandas\n", true},
		{"no header", "lib.py", "import os\nx = 1\n", false},
		{"wrong ext", "main.go", "# Databricks notebook source\npackage main\n", false},
		{"go file", "main.go", "package main\nfunc f() {}", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsDatabricksSourceFile(tc.path, []byte(tc.src))
			if got != tc.expected {
				t.Errorf("IsDatabricksSourceFile(%q) = %v, want %v", tc.path, got, tc.expected)
			}
		})
	}
}

func TestMaybeEnrichDatabricks_PythonNotebook(t *testing.T) {
	src := []byte(`# Databricks notebook source

# COMMAND ----------

data = spark.read.csv("data.csv")

# COMMAND ----------

data.show()
`)
	filePath := "etl/job.py"
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: filePath, Kind: basetypes.KindFile, Name: filePath,
		FilePath: filePath, StartLine: 1,
	}
	result.AddNode(node)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: filePath, FileID: filePath, Language: basetypes.LanguagePython, Result: result})
	ok := MaybeEnrichDatabricks(src, em)
	if !ok {
		t.Fatal("expected Databricks enrichment")
	}
	cellCount := 0
	for _, n := range result.Nodes {
		if strings.Contains(n.ID, "dbx_cell") {
			cellCount++
			if n.Meta == nil || n.Meta[basetypes.MetaNotebook] != "databricks" {
				t.Errorf("cell missing notebook meta")
			}
			if n.Meta == nil || n.Meta[basetypes.MetaHostLanguage] != "python" {
				t.Errorf("cell missing host_language")
			}
		}
	}
	if cellCount != 2 {
		t.Fatalf("expected 2 Databricks cells, got %d", cellCount)
	}
	cellEdges := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeDefines {
			cellEdges++
		}
	}
	if cellEdges != 2 {
		t.Fatalf("expected 2 EdgeDefines for cells, got %d", cellEdges)
	}
}

func TestMaybeEnrichDatabricks_NotADatabricksFile(t *testing.T) {
	src := []byte(`import os

x = os.getenv("HOME")
`)
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "lib.py", Kind: basetypes.KindFile, Name: "lib.py",
		FilePath: "lib.py", StartLine: 1,
	}
	result.AddNode(node)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "lib.py", FileID: "lib.py", Language: basetypes.LanguagePython, Result: result})
	ok := MaybeEnrichDatabricks(src, em)
	if ok {
		t.Fatal("expected no enrichment for non-Databricks file")
	}
}

func TestMaybeEnrichDatabricks_NoSeparators(t *testing.T) {
	src := []byte(`# Databricks notebook source

data = spark.read.csv("data.csv")
`)
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "etl/job.py", Kind: basetypes.KindFile, Name: "etl/job.py",
		FilePath: "etl/job.py", StartLine: 1,
	}
	result.AddNode(node)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "etl/job.py", FileID: "etl/job.py", Language: basetypes.LanguagePython, Result: result})
	ok := MaybeEnrichDatabricks(src, em)
	if !ok {
		t.Fatal("expected enrichment even without COMMAND separators")
	}
	hasCell := false
	for _, n := range result.Nodes {
		if strings.Contains(n.ID, "dbx_cell") {
			hasCell = true
			break
		}
	}
	if !hasCell {
		t.Fatal("expected at least one cell from non-separated notebook")
	}
}
