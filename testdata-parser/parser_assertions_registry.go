package testparser

import (
	"fmt"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// 断言函数签名：对单个文件的解析结果进行精确语义验证
type fileAssertion func(t *testing.T, result *basetypes.ExtractionResult)

// assertionRegistry 注册表，键为 "testGroup/relativeFilePath"
// 在 walkTestdata 中每个文件解析完成后自动调用对应的断言函数
var assertionRegistry = map[string]fileAssertion{
	// ====== Go FullDemo ======
	"gofulldemo/basic_types.go":    assertGoBasicTypes,
	"gofulldemo/functions.go":      assertGoFunctions,
	"gofulldemo/methods.go":        assertGoMethods,
	"gofulldemo/calls_and_flow.go": assertGoCallsAndFlow,
	"gofulldemo/framework.go":      assertGoFramework,

	// ====== TypeScript FullDemo ======
	"tsfulldemo/tsfulldemo.ts": assertTSCoverage,

	// ====== Go VulnScenarios ======
	"go/cmd_exec/interface_impl.go": assertGoCmdExecInterfaceImpl,
	"go/common/vuln_child.go":       assertGoVulnChild,
	"go/common/vuln_parent.go":      assertGoVulnParent,
	"go/func_call.go":               assertGoFuncCall,
	"go/iface/vuln_runner.go":       assertGoVulnRunner,
	"go/main.go":                    assertGoMain,

	// ====== TypeScript VulnScenarios ======
	"typescript/iface/vuln_runner.ts":       assertTSVulnRunner,
	"typescript/cmd_exec/interface_impl.ts": assertTSCmdExecInterfaceImpl,
	"typescript/common/vuln_child.ts":       assertTSVulnChild,
	"typescript/common/vuln_parent.ts":      assertTSVulnParent,
	"typescript/func_call.ts":               assertTSFuncCall,
	"typescript/main.ts":                    assertTSMain,

	// ====== Negative Tests ======
	"go/negative_test.go": assertGoNegativeTest,
}

// ===================== 通用断言辅助 =====================

// runAssertions 在 walkTestdata 中调用，根据 testGroup 和 filePath 执行断言
func runAssertions(t *testing.T, group string, filePath string, result *basetypes.ExtractionResult) {
	key := fmt.Sprintf("%s/%s", group, filePath)
	af, ok := assertionRegistry[key]
	if !ok {
		return
	}
	t.Logf("  [ASSERT] %s", key)
	af(t, result)
}
