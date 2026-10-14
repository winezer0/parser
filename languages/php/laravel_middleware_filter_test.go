package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPLaravelMiddlewareFilterCases checks static and dynamic action filters.
func TestPHPLaravelMiddlewareFilterCases(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"empty_only", `<?php
class Guard { function handle() {} }
class C {
 function __construct() { $this->middleware(Guard::class)->only([]); }
 function index() {} function show() {}
}
`, ""},
		{"static_except", `<?php
class Guard { function handle() {} }
class C {
 function __construct() { $this->middleware(Guard::class)->except(['index']); }
 function index() {} function show() {}
}
`, "show"},
		{"dynamic_except", `<?php
class Guard { function handle() {} }
class C {
 function __construct($actions) { $this->middleware(Guard::class)->except($actions); }
 function index() {} function show() {}
}
`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(pipeline.DefaultExtractOptions()).Extract("filter.php", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			methodIDs := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.TypeName == "C" {
					methodIDs[node.Name] = node.ID
				}
			}
			seen := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDispatchMacro] != "middleware" {
					continue
				}
				seen++
				if tc.want == "" || edge.From != methodIDs[tc.want] {
					t.Errorf("unexpected middleware action: %#v", edge)
				}
			}
			if tc.want != "" && seen != 1 {
				t.Errorf("middleware edges=%d, want 1", seen)
			}
		})
	}
}
