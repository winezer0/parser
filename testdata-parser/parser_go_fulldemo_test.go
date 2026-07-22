package testparser

import "testing"

// TestGoFullDemo runs parsing tests against the testdata/gofulldemo directory.
func TestGoFullDemo(t *testing.T) {
	walkTestdata(t, "gofulldemo")
}
