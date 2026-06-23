// Package tsitter 是基于 go-tree-sitter 的轻量兼容适配层
// 设计目标：对外接口风格完全对齐 smacker/go-tree-sitter 旧版 API
// 项目内约90个语言解析器仅需修改导入路径即可完成迁移，方法名、函数签名保持不变
//
// 该适配层对 Tree-sitter 原生核心类型（节点、语法树、解析器、查询器）做封装与字段/方法映射：
//  1. 方法别名转换：Type() 对应底层 Kind()
//  2. 文本获取：Content(src) 对应底层 Utf8Text(src)
//  3. 位置结构体适配：StartPoint/EndPoint 统一转为 StartPosition/EndPosition，
//     行、列使用 uint32 类型存储
//  4. 子节点索引适配：内部完成 int 与 uint 索引类型转换，对外保持一致调用形式
//  5. 基于原生 ParseWithOptions 封装出带上下文、支持增量解析的 ParseCtx 方法
//
// 注意：基于游标（cursor）的查询遍历逻辑不在本包暴露，
// 该部分功能由上层 parser 包直接使用官方原生 API 实现
//
//兼容性适配垫片（shim），并非全新封装 Tree-sitter，核心目的是平滑迁移：
// 项目原有代码依赖 smacker/go-tree-sitter 旧库；
// 底层切换为官方 go-tree-sitter 后，通过本层做方法、字段、类型翻译；

package tsitter

import (
	"unsafe"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Language 代表一门可被解析的编程语言实例
// 此处直接作为底层 ts.Language 类型别名对外暴露
// 目的：让各语法子包可以直接返回原生 *ts.Language 指针，省去额外封装转换
type Language = ts.Language

// NewLanguage 通过语法库原始 C 指针创建语言实例
// 专供各语言适配子包内部调用
func NewLanguage(ptr unsafe.Pointer) *Language { return ts.NewLanguage(ptr) }
