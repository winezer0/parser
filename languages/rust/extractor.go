package rust

import (
	"github.com/winezer0/parser/pipeline"
)

// rustDeferredCall 延迟处理的函数调用
type rustDeferredCall struct {
	name       string
	receiver   string
	line       int
	isSelector bool
	path       string
}

// rustDeferredRead 延迟处理的字段读取
type rustDeferredRead struct {
	receiver string
	field    string
	line     int
}

// rustDeferredWrite 延迟处理的字段写入
type rustDeferredWrite struct {
	receiver string
	field    string
	line     int
}

// typeEnv 类型环境
type typeEnv = map[string]string

// NewRustExtractor 创建新的 Rust 提取器
func NewRustExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewRustHandler())
}
