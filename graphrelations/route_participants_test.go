package graphrelations

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestNormalizeRouteParticipants distinguishes candidates from ordered syntax.
func TestNormalizeRouteParticipants(t *testing.T) {
	for _, tc := range []struct {
		name  string
		meta  map[string]any
		state string
		want  []basetypes.RouteParticipant
	}{
		{name: "unknown", meta: map[string]any{}, state: basetypes.RouteParticipantStateUnknown},
		{name: "candidates", meta: map[string]any{basetypes.MetaRouteMiddlewares: []any{"auth", "auth"}, basetypes.MetaRouteHandlers: "serve"}, state: basetypes.RouteParticipantStatePartial, want: []basetypes.RouteParticipant{
			{Expression: "auth", Kind: basetypes.RouteParticipantCandidate, Role: basetypes.RouteParticipantRoleMiddleware, Origin: basetypes.OriginASTInferred},
			{Expression: "auth", Kind: basetypes.RouteParticipantCandidate, Role: basetypes.RouteParticipantRoleMiddleware, Origin: basetypes.OriginASTInferred},
			{Expression: "serve", Kind: basetypes.RouteParticipantCandidate, Role: basetypes.RouteParticipantRoleHandler, Origin: basetypes.OriginASTInferred},
		}},
		{name: "conflict", meta: map[string]any{basetypes.MetaRouteParticipantState: basetypes.RouteParticipantStateConflict}, state: basetypes.RouteParticipantStateConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			normalizeRouteParticipants(tc.meta)
			normalizeRouteParticipants(tc.meta)
			if tc.meta[basetypes.MetaRouteParticipantState] != tc.state {
				t.Fatalf("metadata = %#v", tc.meta)
			}
			got, _ := tc.meta[basetypes.MetaRouteParticipants].([]basetypes.RouteParticipant)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("participants = %#v, want %#v", got, tc.want)
			}
		})
	}
}
