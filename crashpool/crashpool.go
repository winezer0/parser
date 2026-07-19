// Package crashpool 借助独立子进程运行 tree-sitter 代码解析任务
// 防止语法解析器出现段错误、内存溢出、卡死等问题，导致整个索引流程终止。
//
// 工作机制：
// 子进程解析中途异常退出时，主进程会检测到管道断开，将当前问题文件加入隔离名单，
// 并新建工作进程继续处理剩余任务；进程超时卡死会被强制终止，处理逻辑同上。
// 解析器内部触发 Go 恐慌并被捕获时，会以普通错误形式返回，工作进程可继续复用。
//
// 隔离文件会持久化存储，服务重启后依旧生效：被标记的文件会直接跳过解析，
// 仅当文件内容发生变更时，才会给予一次重试机会。
package crashpool

import (
	"encoding/gob"

	"github.com/winezer0/parser/basetypes"
)

func init() {
	// 为 gob 序列化注册自定义类型
	// 由于 graph.Node、graph.Edge 的 Meta 字段使用接口类型，
	// gob 要求提前注册接口内部实际存储的具体类型，此处与持久化模块注册规则保持一致
	gob.Register(map[string]any{})
	gob.Register([]any{})
	gob.Register([]string{})
	gob.Register([]int{})
	gob.Register([]map[string]string{})
	gob.Register([]map[string]any{})
}

// extractRequest 主进程下发至子工作进程的单条解析任务请求
type extractRequest struct {
	Seq      uint64
	RelPath  string
	Language string
	Content  []byte
	Context  *basetypes.ParserContext
}

// extractResponse 子工作进程向主进程返回的单条任务响应结果
type extractResponse struct {
	Seq         uint64
	Nodes       []*basetypes.Node
	Edges       []*basetypes.Edge
	ParseErrors int
	HasParseErr bool
	// Err：解析器返回普通错误，或捕获到代码恐慌时的错误描述
	// Panicked：区分是普通业务错误，还是程序运行恐慌（恐慌不会导致工作进程退出）
	Err      string
	Panicked bool
}

// Result 主进程侧对外暴露的单次任务执行结果
type Result struct {
	Nodes       []*basetypes.Node
	Edges       []*basetypes.Edge
	ParseErrors int
	HasParseErr bool
	// Crashed：子进程崩溃、卡死、超时被终止（段错误/内存溢出/强制杀死/超时）
	// 该类文件需要加入隔离名单，后续跳过解析
	Crashed bool
	// Panicked：解析代码触发恐慌但已被捕获，文件解析失败，工作进程正常存活
	Panicked bool
	// 错误详情，包含崩溃、恐慌、普通业务错误信息
	Err string
}

// Bad 判断当前文件是否解析失败
// 满足进程崩溃、代码恐慌、存在错误任意一种，都判定为异常文件，建议加入隔离名单
func (r Result) Bad() bool { return r.Crashed || r.Panicked || r.Err != "" }
