package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitImport 记录导入边并填充 alias→path 映射
// 在分类选择器调用时使用
func (h *GoHandler) emitImport(m prequery.QueryResult, em *basetypes.NodeEmitter, imports map[string]string) {
	pathCap := m.Captures["import.path"]
	importPath := strings.Trim(pathCap.Text, `"`)
	line := pathCap.StartLine + 1

	// 标记文件是否使用 cgo
	for _, n := range em.Result.Nodes {
		if n.ID == em.FileID && importPath == "C" {
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaUsesCGO] = true
			break
		}
	}
	importSource := goImportSource(importPath)
	importPath, importSource = em.ApplyImportContext(importPath, importSource)

	rawAlias := ""
	if a, ok := m.Captures["import.alias"]; ok {
		rawAlias = strings.TrimSpace(a.Text)
	}
	displayName := rawAlias
	mapAlias := rawAlias
	switch rawAlias {
	case "_", ".":
		displayName = importPath
		if i := strings.LastIndex(importPath, "/"); i >= 0 {
			displayName = importPath[i+1:]
		}
	case "":
		displayName = importPath
		if i := strings.LastIndex(importPath, "/"); i >= 0 {
			displayName = importPath[i+1:]
		}
		mapAlias = displayName
	}

	importMeta := basetypes.ApplyImportSourceMeta(map[string]any{
		basetypes.MetaPath: importPath,
	}, importSource)
	if rawAlias != "" {
		importMeta[basetypes.MetaAlias] = rawAlias
	}
	node := &basetypes.Node{
		Kind:      basetypes.KindImport,
		Name:      displayName,
		FilePath:  em.FilePath,
		StartLine: line,
		EndLine:   line,
		Language:  basetypes.LanguageGo,
		PkgName:   em.PkgName,
		Meta:      importMeta,
	}
	em.InitNodeID(node)
	em.Result.AddPreparedNode(em.PrepareNodeObj(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: node.ID,
		Kind: basetypes.EdgeContains, SourceFile: em.FilePath, Line: line,
	}
	em.Result.AddEdge(em.PrepareEdgeObj(edge))
	importToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: importPath, Name: "", ImportType: basetypes.ImportTypePackage, Alias: rawAlias, IsResolved: true}
	importToNode.PkgName = importPath
	basetypes.ApplyParserContextToToNode(&importToNode, em.Context)
	importEdge := basetypes.MakeEdge(em.FileID, importToNode, basetypes.EdgeImports, em.FilePath, line)
	importEdge.Source = importSource
	importEdge.Alias = rawAlias
	em.Result.AddEdge(em.PrepareEdgeObj(importEdge))

	if rawAlias == "_" || rawAlias == "." {
		return
	}
	imports[mapAlias] = importPath
}

func goImportSource(importPath string) string {
	if stdlib.IsStdLib(basetypes.LanguageGo, importPath) {
		return basetypes.SourceStd
	}
	if isExternalGoImport(importPath) {
		return basetypes.SourceDep
	}
	return basetypes.SourceImport
}

// goWorkflowReceiverAlias 返回文件内 Temporal workflow 包的本地别名
// 处理显式别名（import wf "go.temporal.io/sdk/workflow" → "wf"）
// 处理无别名导入（import "go.temporal.io/sdk/workflow" → "workflow"）
// 未导入时返回 ""
func goWorkflowReceiverAlias(root *sitter.Node, src []byte) string {
	if root == nil {
		return ""
	}
	var found string
	walkAST(root, func(n *sitter.Node) bool {
		if n == nil || found != "" {
			return false
		}
		if n.Type() == "import_spec" {
			pathNode := n.ChildByFieldName("path")
			if pathNode != nil {
				p := pathNode.Content(src)
				if len(p) >= 2 {
					p = p[1 : len(p)-1]
				}
				if p == goWorkflowPkgPath {
					if nameNode := n.ChildByFieldName("name"); nameNode != nil {
						found = nameNode.Content(src)
					} else {
						found = "workflow"
					}
					return false
				}
			}
		}
		return true
	})
	return found
}

// goCanonicalWorkflowReceiver 将别名化的 workflow 接收器规范化
func goCanonicalWorkflowReceiver(receiver, wfAlias string) string {
	if wfAlias != "" && receiver == wfAlias {
		return "workflow"
	}
	return receiver
}
