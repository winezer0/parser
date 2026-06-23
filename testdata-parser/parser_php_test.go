package testparser

import "testing"

func TestPHPVulnScenarios(t *testing.T) {
	walkTestdata(t, "php")
}
