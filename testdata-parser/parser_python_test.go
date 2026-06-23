package testparser

import "testing"

func TestPythonVulnScenarios(t *testing.T) {
	walkTestdata(t, "python")
}
