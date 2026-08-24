package testparser

import "testing"

// TestGoFullDemo runs parsing tests against the testdata/gofulldemo directory.
func TestGoFullDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full-demo parser fixture in short mode")
	}
	walkTestdata(t, "gofulldemo")
}
