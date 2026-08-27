package testparser

import "testing"

// TestGoFullDemo runs parsing tests against the centralized full-demo fixture.
func TestGoFullDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full-demo parser fixture in short mode")
	}
	walkTestdata(t, "gofulldemo")
}
