package php

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgevalidation"
)

func TestPHPFileScopeVariableOwnershipUsesDefines(t *testing.T) {
	result, err := NewPHPExtractor().Extract("file_scope.php", []byte("<?php\n$host = 'one';\n$host = 'two';\n"), nil)
	require.NoError(t, err)

	fileID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFile {
			fileID = node.ID
			break
		}
	}
	require.NotEmpty(t, fileID)

	defined := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.To == fileID {
			t.Fatalf("file-scoped value used member_of: %+v", edge)
		}
		if edge.Kind == basetypes.EdgeDefines && edge.From == fileID && basetypes.ToNodeFromID(edge.To).Name == "host" {
			defined = true
		}
	}
	require.True(t, defined, "file scope should define its variable declaration")
	require.NoError(t, edgevalidation.ValidateAll(result.Edges))
}
