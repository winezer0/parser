package testparser

import "testing"

func TestGoVulnScenarios(t *testing.T) {
	walkTestdata(t, "go")
}
