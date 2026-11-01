package graphrelations

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestAppendRouteParticipantsPreservesObservations checks handler retention and conflict isolation.
func TestAppendRouteParticipantsPreservesObservations(t *testing.T) {
	addition := []basetypes.RouteParticipant{{Expression: "layer", Role: basetypes.RouteParticipantRoleMiddleware}}
	meta := map[string]any{basetypes.MetaRouteHandlers: []string{"serve"}}
	AppendRouteParticipants(meta, nil)
	require.NotContains(t, meta, basetypes.MetaRouteParticipants)
	AppendRouteParticipants(meta, addition)
	participants, ok := basetypes.DecodeRouteParticipants(meta[basetypes.MetaRouteParticipants])
	require.True(t, ok)
	require.Equal(t, "serve", participants[0].Expression)
	require.Equal(t, addition[0], participants[1])
	conflict := map[string]any{basetypes.MetaRouteParticipantState: basetypes.RouteParticipantStateConflict,
		basetypes.MetaRouteParticipantAlternatives: [][]basetypes.RouteParticipant{{{Expression: "a"}}, {{Expression: "b"}}}}
	AppendRouteParticipants(conflict, addition)
	require.NotContains(t, conflict, basetypes.MetaRouteParticipants)
	alternatives := basetypes.DecodeRouteParticipantAlternatives(conflict[basetypes.MetaRouteParticipantAlternatives])
	require.Equal(t, []basetypes.RouteParticipant{{Expression: "a"}, addition[0]}, alternatives[0])
	require.Equal(t, []basetypes.RouteParticipant{{Expression: "b"}, addition[0]}, alternatives[1])
}
