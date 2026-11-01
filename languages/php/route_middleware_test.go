package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestLaravelRouteMiddlewareScope verifies route-local and enclosing group candidates survive together.
func TestLaravelRouteMiddlewareScope(t *testing.T) {
	const source = `<?php
use Illuminate\Support\Facades\Route;
Route::middleware('auth')->group(function () {
  Route::get('/inside', 'Users@index')->middleware('audit');
});
Route::get('/outside', 'Users@index');
`
	result, err := NewPHPExtractor().Extract("routes.php", []byte(source), nil)
	require.NoError(t, err)
	found := map[string][]string{}
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		path, _ := node.Meta[basetypes.MetaPath].(string)
		found[path] = []string{}
		participants, _ := basetypes.DecodeRouteParticipants(node.Meta[basetypes.MetaRouteParticipants])
		for _, participant := range participants {
			if participant.Role == basetypes.RouteParticipantRoleMiddleware {
				found[path] = append(found[path], participant.Expression)
			}
		}
	}
	require.Equal(t, map[string][]string{"/inside": {"'audit'", "'auth'"}, "/outside": {}}, found)
}
