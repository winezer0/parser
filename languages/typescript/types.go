package typescript

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// typeEnv 类型环境
type typeEnv = map[string]string

// deferredCall 延迟处理的函数调用
type deferredCall struct {
	name     string
	method   string
	receiver string
	line     int
	isMember bool
	isNew    bool
	expr     *sitter.Node
	argCount *int
}

// deferredVar 延迟处理的变量声明
type deferredVar struct {
	name    string
	defNode *sitter.Node
	startLn int
	endLn   int
}

// classCarry 类携带信息
type classCarry struct {
	node *sitter.Node
	id   basetypes.NodeString
}
