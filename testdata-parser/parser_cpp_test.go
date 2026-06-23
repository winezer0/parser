package testparser

import "testing"

func TestCppVulnScenarios(t *testing.T) {
	walkTestdata(t, "cpp")
}
