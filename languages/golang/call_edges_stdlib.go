package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/languages/langutils"
)

// applyGoStdlibReceiverTarget upgrades a stdlib receiver method call to a resolved target.
func applyGoStdlibReceiverTarget(edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	if edge == nil || !c.isSelector || c.method == "" {
		return
	}
	recvType, _ := ensureGoEdgeMeta(edge)[basetypes.MetaReceiverType].(string)
	toNode, ok := goStdlibReceiverMethodToNode(recvType, c, ctx.imports)
	if !ok {
		return
	}
	edge.To = basetypes.ToNodeIDWithContext(toNode, ctx.em.Context)
	edge.Source = basetypes.SourceStd
	edge.Origin = basetypes.OriginASTResolved
}

// goStdlibReceiverMethodToNode constructs a stdlib receiver method target node.
func goStdlibReceiverMethodToNode(recvType string, c goDeferredCall, imports map[string]string) (basetypes.ToNode, bool) {
	alias, typeName := splitGoQualifiedType(recvType)
	if alias == "" || typeName == "" {
		return basetypes.ToNode{}, false
	}
	importPath := imports[alias]
	if !stdlib.IsStdLib(basetypes.LanguageGo, importPath) {
		return basetypes.ToNode{}, false
	}
	return basetypes.ToNode{
		NodeKind:   basetypes.KindMethod,
		Name:       c.method,
		Method:     c.method,
		PkgName:    importPath,
		TypeName:   typeName,
		Language:   basetypes.LanguageGo,
		ArgCount:   langutils.CountFieldNamedChildren(c.callNode, "arguments"),
		IsResolved: true,
	}, true
}
