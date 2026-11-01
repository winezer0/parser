package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoRouteRegistrationArguments retains duplicate and dynamic syntax for proven routers.
func TestGoRouteRegistrationArguments(t *testing.T) {
	for _, tc := range []struct{ name, source, firstRole string }{
		{"gin", "package app\nimport \"github.com/gin-gonic/gin\"\nfunc routes() { r := gin.Default(); r.GET(\"/x\", auth, auth, others...) }", basetypes.RouteParticipantRoleUnknown},
		{"gin comments", "package app\nimport \"github.com/gin-gonic/gin\"\nfunc routes() { r := gin.Default(); r.GET(\"/x\", /* first */ auth, /* second */ auth, others...) }", basetypes.RouteParticipantRoleUnknown},
		{"echo", "package app\nimport \"github.com/labstack/echo/v4\"\nfunc routes() { r := echo.New(); r.GET(\"/x\", serve, auth, others...) }", basetypes.RouteParticipantRoleHandler},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewGoExtractor().Extract("routes.go", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
					continue
				}
				participants, ok := node.Meta[basetypes.MetaRouteParticipants].([]basetypes.RouteParticipant)
				if !ok || len(participants) != 3 {
					t.Fatalf("participants=%#v", node.Meta)
				}
				if participants[0].Role != tc.firstRole || participants[0].Position != 1 || participants[2].Expression != "others..." || participants[2].Kind != basetypes.RouteParticipantUnknown || participants[2].Role != basetypes.RouteParticipantRoleUnknown {
					t.Fatalf("participants=%#v", participants)
				}
				return
			}
			t.Fatal("route not found")
		})
	}
}
