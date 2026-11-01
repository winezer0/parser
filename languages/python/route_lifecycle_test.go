package python

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestPythonLifecycleRegistrations checks actual framework imports and syntax-produced registrations.
func TestPythonLifecycleRegistrations(t *testing.T) {
	for _, test := range []struct{ name, source, phase string }{
		{"flask before", "from flask import Flask\napp = Flask(__name__)\n@app.before_request\ndef auth(): pass\n", pyBeforeRequest},
		{"flask after", "from flask import Flask\napp = Flask(__name__)\n@app.after_request\ndef auth(response): return response\n", pyAfterRequest},
		{"fastapi decorated", "from fastapi import FastAPI\napp = FastAPI()\n@app.middleware('http')\nasync def auth(request, call_next): pass\n", pyHTTPMiddleware},
		{"fastapi class", "from fastapi import FastAPI\napp = FastAPI()\napp.add_middleware(Auth)\n", pyAddMiddleware},
		{"unrelated receiver", "from custom import Flask\napp = Flask()\n@app.before_request\ndef auth(): pass\n", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewPythonExtractor().Extract("app.py", []byte(test.source), nil)
			require.NoError(t, err)
			phases := []string{}
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRouterFact || node.Meta[basetypes.MetaRouterOperation] != basetypes.RouterOperationUse {
					continue
				}
				participants, ok := basetypes.DecodeRouteParticipants(node.Meta[basetypes.MetaRouteParticipants])
				require.True(t, ok)
				for _, participant := range participants {
					phases = append(phases, participant.Phase)
					require.Positive(t, participant.Column)
				}
			}
			if test.phase == "" {
				require.Empty(t, phases)
			} else {
				require.Equal(t, []string{test.phase}, phases)
			}
		})
	}
}
