package php

import (
	sitter "github.com/winezer0/parser/tsitter"
)

// phpDeferredCall 延迟处理的 PHP 调用信息
type phpDeferredCall struct {
	name     string // 函数名或方法名
	receiver string // 方法调用的接收器（$obj / ClassName）
	line     int
	isMember bool // 是否为成员/静态调用
	isStatic bool // 是否为静态调用
	isNew    bool // 是否为 new 构造调用
	node     *sitter.Node
	argCount *int
}
