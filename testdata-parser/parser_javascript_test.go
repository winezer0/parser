package testparser

import "testing"

func TestJavascriptVulnScenarios(t *testing.T) {
	walkTestdata(t, "javascript")
}
