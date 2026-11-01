package jsts_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/languages/typescript"
)

// TestRouterMiddlewareFacts verifies real JS/TS parsers retain repeated and dynamic registrations.
func TestRouterMiddlewareFacts(t *testing.T) {
	for _, language := range []string{basetypes.LanguageJavaScript, basetypes.LanguageTypeScript} {
		for _, framework := range []string{basetypes.FrameworkExpress, basetypes.FrameworkFastify} {
			t.Run(language+"/"+framework, func(t *testing.T) {
				source := "import express from 'express';\nconst app = express();\napp.use(auth, auth, ...dynamic);\napp.use('/api', auth);\n"
				if framework == basetypes.FrameworkFastify {
					source = "import fastify from 'fastify';\nconst app = fastify();\napp.addHook('preHandler', auth);\napp.addHook('onRequest', auth);\n"
				}
				var result *basetypes.ExtractionResult
				var err error
				if language == basetypes.LanguageJavaScript {
					result, err = javascript.NewJavaScriptExtractor().Extract("app.js", []byte(source), nil)
				} else {
					result, err = typescript.NewTypeScriptExtractor().Extract("app.ts", []byte(source), nil)
				}
				require.NoError(t, err)
				var sequences [][]basetypes.RouteParticipant
				for _, node := range result.Nodes {
					if node.Meta[basetypes.MetaRouterOperation] != basetypes.RouterOperationUse {
						continue
					}
					participants, valid := basetypes.DecodeRouteParticipants(node.Meta[basetypes.MetaRouteParticipants])
					require.True(t, valid)
					sequences = append(sequences, participants)
				}
				require.Len(t, sequences, 2)
				if framework == basetypes.FrameworkExpress {
					require.Len(t, sequences[0], 3)
					require.Equal(t, "auth", sequences[0][0].Expression)
					require.Equal(t, "auth", sequences[0][1].Expression)
					require.Equal(t, basetypes.RouteParticipantUnknown, sequences[0][2].Kind)
				} else {
					require.Equal(t, "preHandler", sequences[0][0].Property)
					require.Equal(t, "onRequest", sequences[1][0].Property)
				}
			})
		}
	}
	fact, ok := jsts.RouterMiddlewareFact(nil, nil, basetypes.FrameworkExpress)
	require.False(t, ok)
	require.Empty(t, fact.Participants)
}
