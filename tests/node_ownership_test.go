package tests_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/pipeline"
)

// TestRouteOwnership verifies producer ownership survives real language extraction.
func TestRouteOwnership(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		source  string
		handler pipeline.NodeHandler
	}{
		{"go", "main.go", "package main\nimport \"github.com/gin-gonic/gin\"\nfunc setup() { r := gin.Default(); r.GET(\"/owned\", handler) }\nfunc handler(c *gin.Context) {}", golang.NewGoHandler()},
		{"javascript", "main.js", "const express = require('express'); const app = express(); app.get('/owned', (req, res) => res.send('ok'));", javascript.NewJSHandler()},
		{"python", "main.py", "from flask import Flask\napp = Flask(__name__)\n@app.route('/owned')\ndef handler():\n    return 'ok'\n", python.NewPyHandler()},
		{"python websocket server", "main.py", "from fastapi import FastAPI\napp = FastAPI()\n@app.websocket('/owned')\nasync def handler(ws):\n    await ws.accept()\n", python.NewPyHandler()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := pipeline.NewExtractPipelineWithOptions(tt.handler, pipeline.ExtractOptions{})
			for _, class := range []basetypes.ModuleClass{basetypes.ModuleUnknown, basetypes.ModuleLocalProject, basetypes.ModuleDependency} {
				pc := &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleClass: class}}
				result, err := extractor.Extract(tt.file, []byte(tt.source), pc)
				if err != nil {
					t.Fatal(err)
				}
				assertRouteModuleClass(t, result, class)
			}
		})
	}
}

// assertRouteModuleClass checks the exact route identity and its ownership.
func assertRouteModuleClass(t *testing.T, result *basetypes.ExtractionResult, class basetypes.ModuleClass) {
	t.Helper()
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Name != "/owned" {
			continue
		}
		if node.ModuleClass != class {
			t.Fatalf("route class = %v, want %v", node.ModuleClass, class)
		}
		return
	}
	t.Fatal("missing /owned route event")
}
