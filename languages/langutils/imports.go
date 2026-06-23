package langutils

import (
	"github.com/winezer0/parser/basetypes"
)

// BuildImportToNode 构建 JS/TS 等语言的未解析导入目标节点。
func BuildImportToNode(path string, language string, importType string) basetypes.ToNode {
	return basetypes.ToNode{
		NodeKind:   basetypes.KindImport,
		ImportPath: path,
		Name:       path,
		ImportType: importType,
		Language:   language,
		IsResolved: false,
	}
}

// BuildSymbolToNode 构建未解析的普通符号目标节点。
func BuildSymbolToNode(name string, language string, kind basetypes.NodeKind) basetypes.ToNode {
	return basetypes.ToNode{
		Name:       name,
		Language:   language,
		NodeKind:   kind,
		IsResolved: false,
	}
}

// BuildMemberToNode 构建未解析的成员调用目标节点。
func BuildMemberToNode(typeName string, method string, language string) basetypes.ToNode {
	return basetypes.ToNode{
		TypeName:   typeName,
		Method:     method,
		Language:   language,
		NodeKind:   basetypes.KindMethod,
		IsResolved: false,
	}
}
