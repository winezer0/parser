package jsts_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/tsitter"
	jsgrammar "github.com/winezer0/parser/tsitter/javascript"
)

// TestRouteParticipantSyntax checks shared JavaScript/TypeScript source contracts.
func TestRouteParticipantSyntax(t *testing.T) {
	for _, tc := range []struct {
		source, want string
		fastify      bool
	}{
		{"app.get('/x', auth, ...rest, auth)", "auth|unknown||1;...rest|unknown||2;auth|unknown||3", false},
		{"app.get('/x', /* before */ auth, /* middle */ auth)", "auth|unknown||1;auth|unknown||2", false},
		{"app.route({preHandler:[/* before */ auth, , auth]})", "auth|middleware|preHandler|1;auth|middleware|preHandler|3", true},
		{"app.route({preHandler:[auth, auth, ...rest],handler:serve,other:42})", "auth|middleware|preHandler|1;auth|middleware|preHandler|2;...rest|unknown|preHandler|3;serve|handler|handler|0", true},
		{"app.route({onRequest:auth,handler,...options})", "auth|middleware|onRequest|0;handler|handler|handler|0;...options|unknown||0", true},
		{"app.route({handler(){}, [hook]: auth})", "handler(){}|handler|handler|0;[hook]: auth|unknown||0", true},
		{"app.get('/x', {preHandler:auth}, serve)", "auth|middleware|preHandler|0;serve|handler||2", true},
		{"app.get('/x', () => 1)", "() => 1|handler||1", true},
		{"app.get('/x', ...rest)", "...rest|unknown||1", true},
		{"app.get()", "", true},
		{"app.get('/x')", "", false},
	} {
		t.Run(tc.source, func(t *testing.T) {
			parser := tsitter.NewParser()
			defer parser.Close()
			parser.SetLanguage(jsgrammar.GetLanguage())
			src := []byte(tc.source)
			tree, err := parser.ParseCtx(t.Context(), nil, src)
			require.NoError(t, err)
			defer tree.Close()
			call := tree.RootNode().NamedChild(0).NamedChild(0)
			var participants []basetypes.RouteParticipant
			if tc.fastify {
				participants = jsts.FastifyRouteParticipants(call, src)
			} else {
				participants = jsts.RouteArguments(call, src)
			}
			var got []string
			for _, participant := range participants {
				require.Positive(t, participant.Line)
				require.Positive(t, participant.Column)
				got = append(got, fmt.Sprintf("%s|%s|%s|%d", participant.Expression, participant.Role, participant.Property, participant.Position))
			}
			require.Equal(t, tc.want, strings.Join(got, ";"))
		})
	}
	require.Nil(t, jsts.RouteArguments(nil, nil))
	require.Nil(t, jsts.FastifyRouteParticipants(nil, nil))
}
