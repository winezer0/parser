package langutils

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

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
	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString(filePath), Kind: basetypes.KindFile, Name: filePath,
		FilePath: filePath, StartLine: 1,
	})
	ok := MaybeEnrichDatabricks(filePath, filePath, src, result)
	if !ok {
		t.Fatal("expected Databricks enrichment")
	}
	cellCount := 0
	for _, n := range result.Nodes {
		if strings.Contains(string(n.ID), "dbx_cell") {
			cellCount++
			if n.Meta == nil || n.Meta["notebook"] != "databricks" {
				t.Errorf("cell missing notebook meta")
			}
			if n.Meta == nil || n.Meta["host_language"] != "python" {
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
	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString("lib.py"), Kind: basetypes.KindFile, Name: "lib.py",
		FilePath: "lib.py", StartLine: 1,
	})
	ok := MaybeEnrichDatabricks("lib.py", "lib.py", src, result)
	if ok {
		t.Fatal("expected no enrichment for non-Databricks file")
	}
}

func TestMaybeEnrichDatabricks_NoSeparators(t *testing.T) {
	src := []byte(`# Databricks notebook source

data = spark.read.csv("data.csv")
`)
	result := &basetypes.ExtractionResult{}
	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString("etl/job.py"), Kind: basetypes.KindFile, Name: "etl/job.py",
		FilePath: "etl/job.py", StartLine: 1,
	})
	ok := MaybeEnrichDatabricks("etl/job.py", "etl/job.py", src, result)
	if !ok {
		t.Fatal("expected enrichment even without COMMAND separators")
	}
	hasCell := false
	for _, n := range result.Nodes {
		if strings.Contains(string(n.ID), "dbx_cell") {
			hasCell = true
			break
		}
	}
	if !hasCell {
		t.Fatal("expected at least one cell from non-separated notebook")
	}
}
