package testparser

import "testing"

func TestJavaFullDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full-demo parser fixture in short mode")
	}
	walkTestdata(t, "javafulldemo")
}
