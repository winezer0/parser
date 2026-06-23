package testparser

import "testing"

func TestTypescriptVulnScenarios(t *testing.T) {
	walkTestdata(t, "typescript")
}
