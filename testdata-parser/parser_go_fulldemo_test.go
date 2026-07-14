package testparser

import "testing"

// TestGoFullDemo 对 testdata/gofulldemo 目录进行解析测试
func TestGoFullDemo(t *testing.T) {
	walkTestdata(t, "gofulldemo")
}
