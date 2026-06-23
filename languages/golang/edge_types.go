package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- 延迟处理缓冲类型 ---

// goDeferredTypeRef 延迟处理的类型引用
type goDeferredTypeRef struct {
	typeName string
	pkg      string
	line     int
	kind     basetypes.EdgeKind
}

// goDeferredValueSel 延迟处理的选择器值引用
type goDeferredValueSel struct {
	field    string
	receiver string
	line     int
	kind     basetypes.EdgeKind
}

// goDeferredValueIdent 延迟处理的标识符值引用
type goDeferredValueIdent struct {
	name string
	line int
}

// goDeferredCall 延迟处理的函数调用
type goDeferredCall struct {
	callName    string
	method      string
	receiver    string
	line        int
	isSelector  bool
	spawn       bool
	returnUsage string
	callNode    *sitter.Node
	// gRPC 字段
	grpcRegService string
	grpcRegArgNode *sitter.Node
	// Temporal 字段
	tempKind           string
	tempName           string
	tempLocal          bool
	tempEnvDefault     bool
	tempVarTrace       bool
	tempDefaultConst   string
	tempEnvSource      string
	tempHandlerKind    string
	tempRegisteredName string
	tempRegisterPlural bool
	tempStartName      string
	tempOutKind        string
}
