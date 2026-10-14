package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSExpressSameContractKeepsDistinctHandlers checks separate route declarations.
func TestTSExpressSameContractKeepsDistinctHandlers(t *testing.T) {
	src := []byte(`import express from 'express';
const firstRouter = express.Router();
const secondRouter = express.Router();
function firstHandler() {}
function secondHandler() {}
firstRouter.get('/shared', firstHandler);
secondRouter.get('/shared', secondHandler);`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("express-occurrences.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			handlers := map[string]bool{}
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkExpress || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute || node.Meta[basetypes.MetaPath] != "/shared" {
					continue
				}
				if names, ok := node.Meta[basetypes.MetaRouteHandlers].([]string); ok && len(names) == 1 {
					handlers[names[0]] = true
				}
			}
			if !handlers["firstHandler"] || !handlers["secondHandler"] || len(handlers) != 2 {
				t.Fatalf("Express handlers=%v", handlers)
			}
		})
	}
}
