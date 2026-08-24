package testparser

import "testing"

func TestPythonFullDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full-demo parser fixture in short mode")
	}
	walkTestdata(t, "pyfulldemo")
}
