package testparser

import "testing"

// TestTypescriptFullDemo 测试 TypeScript 解析器全功能覆盖
// 覆盖: 函数/箭头函数/类/接口/类型别名/枚举/导入/重导出/闭包/装饰器/泛型/数据流
func TestTypescriptFullDemo(t *testing.T) {
	walkTestdata(t, "tsfulldemo")
}
