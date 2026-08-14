package testparser

import (
	"fmt"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// fileAssertion is the signature for precise semantic validation of a single file's parse result.
type fileAssertion func(t *testing.T, result *basetypes.ExtractionResult)

// assertionRegistry maps "testGroup/relativeFilePath" to assertion functions.
// After each file is parsed in walkTestdata, the matching assertion is invoked automatically.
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

// ===================== Generic assertion helpers =====================

// runAssertions is called from walkTestdata; executes assertions based on testGroup and filePath.
func runAssertions(t *testing.T, group string, filePath string, result *basetypes.ExtractionResult) {
	key := fmt.Sprintf("%s/%s", group, normalizeFixturePath(filePath))
	af, ok := assertionRegistry[key]
	if !ok {
		return
	}
	t.Logf("  [ASSERT] %s", key)
	af(t, result)
}
