package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoFramework verifies the parse result of framework.go.
func assertGoFramework(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify functions.
	for _, name := range []string{"GinRouteDemo", "GRPCDemo", "SQLDemo", "SQLDatabaseSQL",
		"PubSubNats", "ConfigKeyDemo", "ObservabilityDemo", "ObservabilityWithReturn",
		"StringMetricDemo", "WebsocketUpgrade", "FlagsOrFeatureCheck",
		"KeyedElementRef", "KeyedElementString", "KeyedElementSelector",
		"TimeValue", "ChanType", "GoGenerateDemo"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// Verify types.
	for _, name := range []string{"UserServiceClient", "GetUserRequest", "GetUserResponse",
		"StatusInfo", "ExtraInfo", "Product"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type: %s", name)
		}
	}

	// Verify methods.
	for _, name := range []string{"GetUser", "TableName"} {
		if n := findNode(result, basetypes.KindMethod, name); n == nil {
			t.Errorf("missing method: %s", name)
		}
	}

	// Verify config_key nodes (environment variable reads).
	configKeys := findNodeKind(result, basetypes.KindConfigKey)
	if len(configKeys) == 0 {
		t.Error("framework.go: no config_key nodes (env var reads)")
	}

	// Verify table nodes (ORM models).
	tables := findNodeKind(result, basetypes.KindTable)
	if len(tables) == 0 {
		t.Error("framework.go: no table nodes (ORM model)")
	}

	// Verify column nodes.
	columns := findNodeKind(result, basetypes.KindColumn)
	if len(columns) == 0 {
		t.Error("framework.go: no column nodes")
	}

	// Verify event nodes (logging/observability).
	events := findNodeKind(result, basetypes.KindEvent)
	if len(events) == 0 {
		t.Error("framework.go: no event nodes")
	}

	// Verify calls edges.
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("framework.go: no calls edges")
	}

	// Verify reads_config edges.
	readsConfig := findEdge(result, basetypes.EdgeReadsConfig)
	if len(readsConfig) == 0 {
		t.Error("framework.go: no reads_config edges")
	}

	// Verify emits edges.
	emits := findEdge(result, basetypes.EdgeEmits)
	if len(emits) == 0 {
		t.Error("framework.go: no emits edges")
	}
}
