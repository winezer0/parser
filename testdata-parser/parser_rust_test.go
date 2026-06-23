package testparser

import "testing"

func TestRustVulnScenarios(t *testing.T) {
	walkTestdata(t, "rust")
}
