package testparser

import "testing"

func TestKotlinFullDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full-demo parser fixture in short mode")
	}
	walkTestdata(t, "kotlinfulldemo")
}
