package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoFramework 验证 framework.go 的解析结果
func assertGoFramework(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证函数
	for _, name := range []string{"GinRouteDemo", "GRPCDemo", "SQLDemo", "SQLDatabaseSQL",
		"PubSubNats", "ConfigKeyDemo", "ObservabilityDemo", "ObservabilityWithReturn",
		"StringMetricDemo", "WebsocketUpgrade", "FlagsOrFeatureCheck",
		"KeyedElementRef", "KeyedElementString", "KeyedElementSelector",
		"TimeValue", "ChanType", "GoGenerateDemo"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// 验证类型
	for _, name := range []string{"UserServiceClient", "GetUserRequest", "GetUserResponse",
		"StatusInfo", "ExtraInfo", "Product"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type: %s", name)
		}
	}

	// 验证方法
	for _, name := range []string{"GetUser", "TableName"} {
		if n := findNode(result, basetypes.KindMethod, name); n == nil {
			t.Errorf("missing method: %s", name)
		}
	}

	// 验证 config_key 节点（环境变量读取）
	configKeys := findNodeKind(result, basetypes.KindConfigKey)
	if len(configKeys) == 0 {
		t.Error("framework.go: no config_key nodes (env var reads)")
	}

	// 验证 table 节点（ORM 模型）
	tables := findNodeKind(result, basetypes.KindTable)
	if len(tables) == 0 {
		t.Error("framework.go: no table nodes (ORM model)")
	}

	// 验证 column 节点
	columns := findNodeKind(result, basetypes.KindColumn)
	if len(columns) == 0 {
		t.Error("framework.go: no column nodes")
	}

	// 验证 event 节点（日志/观测）
	events := findNodeKind(result, basetypes.KindEvent)
	if len(events) == 0 {
		t.Error("framework.go: no event nodes")
	}

	// 验证 calls 边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("framework.go: no calls edges")
	}

	// 验证 reads_config 边
	readsConfig := findEdge(result, basetypes.EdgeReadsConfig)
	if len(readsConfig) == 0 {
		t.Error("framework.go: no reads_config edges")
	}

	// 验证 emits 边
	emits := findEdge(result, basetypes.EdgeEmits)
	if len(emits) == 0 {
		t.Error("framework.go: no emits edges")
	}
}
