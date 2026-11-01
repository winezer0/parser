package routing_test

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript"
)

// TestRouteParticipantsRetainUnknownAndDuplicateArguments checks source registration facts.
func TestRouteParticipantsRetainUnknownAndDuplicateArguments(t *testing.T) {
	for _, test := range []struct{ name, prefix, framework string }{
		{"express", "const express = require('express'); const app = express();", basetypes.FrameworkExpress},
		{"hono", "import { Hono } from 'hono'; const app = new Hono();", basetypes.FrameworkHono},
		{"fastify", "const app = require('fastify')();", basetypes.FrameworkFastify},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := test.prefix + "\napp.get('/x',\n  auth,\n  ...others,\n  auth,\n  handler);"
			result, err := javascript.NewJavaScriptExtractor().Extract("app.js", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			want := []basetypes.RouteParticipant{
				{Expression: "auth", Kind: basetypes.RouteParticipantArgument, Role: basetypes.RouteParticipantRoleUnknown, Origin: basetypes.OriginASTInferred, Position: 1, Line: 3, Column: 3},
				{Expression: "...others", Kind: basetypes.RouteParticipantUnknown, Role: basetypes.RouteParticipantRoleUnknown, Origin: basetypes.OriginASTInferred, Position: 2, Line: 4, Column: 3},
				{Expression: "auth", Kind: basetypes.RouteParticipantArgument, Role: basetypes.RouteParticipantRoleUnknown, Origin: basetypes.OriginASTInferred, Position: 3, Line: 5, Column: 3},
				{Expression: "handler", Kind: basetypes.RouteParticipantArgument, Role: basetypes.RouteParticipantRoleUnknown, Origin: basetypes.OriginASTInferred, Position: 4, Line: 6, Column: 3},
			}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == test.framework && node.Meta[basetypes.MetaPath] == "/x" {
					if got := node.Meta[basetypes.MetaRouteParticipants]; !reflect.DeepEqual(got, want) {
						t.Fatalf("participants = %#v, want %#v", got, want)
					}
					return
				}
			}
			t.Fatal("route not found")
		})
	}
}
