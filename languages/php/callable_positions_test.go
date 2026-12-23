package php

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPMethodSourceExtents preserves exact method ranges and canonical declaration identities.
func TestPHPMethodSourceExtents(t *testing.T) {
	const source = "<?php\nclass T {\n public function run(){return '中';} public function next(){return 1;}\n}\n"
	extractor := NewPHPExtractor()
	t.Cleanup(func() { require.NoError(t, extractor.Close()) })
	result, err := extractor.Extract("positions.php", []byte(source), nil)
	require.NoError(t, err)
	var spans []string
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindMethod {
			continue
		}
		spans = append(spans, fmt.Sprintf("%s=%d:%d-%d:%d", node.Name, node.StartLine, node.StartCol, node.EndLine, node.EndCol))
		clone := *node
		clone.ID = ""
		require.Equal(t, node.ID, clone.InitNodeID())
	}
	sort.Strings(spans)
	require.Equal(t, "next=3:39-3:72|run=3:2-3:38", strings.Join(spans, "|"))
}
