package kotlin

import (
	"github.com/winezer0/parser/pipeline"
)

// kotlinDeferredCall 延迟处理的函数调用
type kotlinDeferredCall struct {
	name          string
	receiver      string
	line          int
	isMember      bool
	isConstructor bool
}

// kotlinDeferredRead 延迟处理的字段读取
type kotlinDeferredRead struct {
	name     string
	receiver string
	line     int
}

// kotlinDeferredWrite 延迟处理的字段写入
type kotlinDeferredWrite struct {
	name     string
	receiver string
	line     int
}

// typeEnv 类型环境
type typeEnv = map[string]string

// NewKotlinExtractor 创建新的 Kotlin 提取器
func NewKotlinExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewKtHandler())
}
