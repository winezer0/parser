package php

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPCallableStringBinding keeps exact initializer targets and uncertain writes distinct.
func TestPHPCallableStringBinding(t *testing.T) {
	for _, test := range []struct {
		name, source, target string
	}{
		{"literal", `<?php function run() {} function invoke() { $fn = 'run'; $fn(); }`, "run"},
		{"uppercase", `<?php function run() {} function invoke() { $fn = "RUN"; $fn(); }`, "run"},
		{"alias", `<?php function run() {} function invoke() { $first = 'run'; $fn = $first; $fn(); }`, "run"},
		{"reassigned", `<?php function run() {} function other() {} function invoke() { $fn = 'run'; $fn = unknown(); $fn(); }`, ""},
		{"conditional", `<?php function run() {} function invoke($condition) { if ($condition) { $fn = 'run'; } $fn(); }`, ""},
		{"namespace", `<?php namespace Service; function run() {} function invoke() { $fn = 'run'; $fn(); }`, ""},
		{"include boundary", `<?php require 'unknown.php'; function run() {} $fn = 'run'; $fn();`, ""},
		{"interpolated", `<?php function run() {} function invoke($name) { $fn = "$name"; $fn(); }`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewPHPExtractor().Extract("callable.php", []byte(test.source), nil)
			require.NoError(t, err)
			if result.Tree != nil {
				t.Cleanup(result.Tree.Release)
			}
			calls := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaLexicalName] != "$fn" {
					continue
				}
				calls++
				if test.target == "" {
					require.True(t, basetypes.IsUnresolvedTarget(edge.To), "%s", edge.To)
				} else {
					node := result.NodeByID(edge.To)
					require.NotNil(t, node)
					require.Equal(t, test.target, node.Name)
				}
			}
			require.Equal(t, 1, calls)
		})
	}
}
