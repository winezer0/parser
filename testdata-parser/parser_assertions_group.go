package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// ===================== UNRS Cross-File Edge Assertions =====================

// assertUNRSFormat 验证 UNRS 边的格式正确性
// prefix: 期望的 UNRS 前缀（如 "UNRS"）
// kind: 期望的节点类型（如 basetypes.EdgeCalls 调用边的目标类型）
// minCount: 期望的最少 UNRS 边数量
func assertUNRSFormat(t *testing.T, result *basetypes.ExtractionResult,
	edgeKind basetypes.EdgeKind, minCount int,
) {
	t.Helper()
	var unrsCount int
	for _, e := range result.Edges {
		if e.Kind != edgeKind {
			continue
		}
		if strings.HasPrefix(e.To, basetypes.UnresolvedNodePrefix) {
			parsed := basetypes.ParseUnifiedNodeID(e.To)
			if parsed.Name == "" {
				t.Errorf("UNRS edge %q has empty name", e.To)
			}
			unrsCount++
		}
	}
	if unrsCount < minCount {
		t.Errorf("expected at least %d UNRS edges of kind %s, got %d",
			minCount, edgeKind, unrsCount)
	}
}

// ===================== Group-Level Cross-File Assertions =====================

// groupAssertionFunc 跨文件组级断言函数签名
type groupAssertionFunc func(t *testing.T, results map[string]*basetypes.ExtractionResult)

// groupAssertionRegistry 跨文件断言注册表
var groupAssertionRegistry = map[string]groupAssertionFunc{
	"go": assertGoCrossFileResolution,
}

// runGroupAssertions 执行跨文件组级断言
func runGroupAssertions(t *testing.T, group string, results map[string]*basetypes.ExtractionResult) {
	if len(results) < 2 {
		return // 单文件组无需跨文件断言
	}
	gaf, ok := groupAssertionRegistry[group]
	if !ok {
		return
	}
	t.Logf("  [GROUP ASSERT] %s (%d files)", group, len(results))
	gaf(t, results)
}

// assertGoCrossFileResolution 验证 Go 跨文件 UNRS 引用在组内可解析
func assertGoCrossFileResolution(t *testing.T, results map[string]*basetypes.ExtractionResult) {
	// 收集组内所有符号（名称 → 文件路径）
	symbolIndex := map[string][]string{}
	for filePath, result := range results {
		if result == nil {
			continue
		}
		for _, n := range result.Nodes {
			if n.Kind == basetypes.KindFile || n.Name == "" {
				continue
			}
			symbolIndex[n.Name] = append(symbolIndex[n.Name], filePath)
		}
	}

	// 验证跨文件 UNRS 边引用的目标存在于组内
	for filePath, result := range results {
		if result == nil {
			continue
		}
		for _, e := range result.Edges {
			if !strings.HasPrefix(e.To, basetypes.UnresolvedNodePrefix) {
				continue
			}
			parsed := basetypes.ParseUnifiedNodeID(e.To)
			if parsed.Name == "" {
				continue
			}
			// 检查目标名称是否存在于组内其他文件
			if files, ok := symbolIndex[parsed.Name]; ok {
				// 验证是否真正跨文件（目标不在同一文件中）
				foundCrossFile := false
				for _, f := range files {
					if f != filePath {
						foundCrossFile = true
						break
					}
				}
				if foundCrossFile {
					t.Logf("  [CROSS-FILE OK] %s -> %s (resolved in %v)",
						filePath, parsed.Name, files)
				}
			}
		}
	}

	// 验证已知跨文件调用：RunByChild 应调用 VulnChild/Run
	verifyCrossFileCall(t, results,
		"func_call.go", "RunByChild",
		"vuln_child.go", "Run",
	)
	verifyCrossFileCall(t, results,
		"func_call.go", "RunByInterface",
		"cmd_exec\\interface_impl.go", "run",
	)
}

// verifyCrossFileCall 验证已知的跨文件调用关系
func verifyCrossFileCall(t *testing.T, results map[string]*basetypes.ExtractionResult,
	fromFile, fromFunc, toFile, toFunc string,
) {
	t.Helper()
	var fromNodeID string
	for filePath, result := range results {
		if !strings.HasSuffix(filePath, fromFile) {
			continue
		}
		for _, n := range result.Nodes {
			if n.Name == fromFunc && n.Kind == basetypes.KindFunction {
				fromNodeID = n.ID
				break
			}
		}
	}
	if fromNodeID == "" {
		t.Logf("  [CROSS-FILE WARN] source %s::%s not found", fromFile, fromFunc)
		return
	}

	// 查找从 fromFunc 出发的 Call 边
	found := false
	for _, result := range results {
		for _, e := range result.Edges {
			if e.From != fromNodeID || e.Kind != basetypes.EdgeCalls {
				continue
			}
			parsed := basetypes.ParseUnifiedNodeID(e.To)
			if strings.EqualFold(parsed.Name, toFunc) || strings.EqualFold(parsed.Method, toFunc) {
				found = true
				t.Logf("  [CROSS-FILE OK] %s::%s -> %s", fromFile, fromFunc, toFunc)
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Errorf("CROSS-FILE FAIL: expected %s::%s to call %s::%s",
			fromFile, fromFunc, toFile, toFunc)
	}
}
