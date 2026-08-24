package testparser

import "testing"

// TestTypescriptFullDemo tests the TypeScript parser with full feature coverage.
// Coverage: functions / arrow functions / classes / interfaces / type aliases / enums /
// imports / re-exports / closures / decorators / generics / data flow.
func TestTypescriptFullDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full-demo parser fixture in short mode")
	}
	walkTestdata(t, "tsfulldemo")
}
