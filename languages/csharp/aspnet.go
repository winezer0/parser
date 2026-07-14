package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

var aspnetRouteAttrs = map[string]string{
	"HttpGet":     "GET",
	"HttpPost":    "POST",
	"HttpPut":     "PUT",
	"HttpDelete":  "DELETE",
	"HttpPatch":   "PATCH",
	"HttpHead":    "HEAD",
	"HttpOptions": "OPTIONS",
}

func (h *CSharpHandler) emitAspNetEdges(root *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	hasAspNet := false

	inspectCSharpNode(root, src, func(n *sitter.Node, _ []byte) {
		if n.Type() == "using_directive" {
			text := n.Content(src)
			if strings.Contains(text, "Microsoft.AspNetCore") {
				hasAspNet = true
			}
		}
	})
	if !hasAspNet {
		return
	}

	funcRanges := buildFuncRanges(result)

	inspectCSharpNode(root, src, func(n *sitter.Node, _ []byte) {
		if n.Type() == "attribute_list" {
			parent := n.Parent()
			if parent == nil {
				return
			}
			switch parent.Type() {
			case "class_declaration":
				h.emitAspNetControllerAttr(n, parent, src, filePath, result)
			case "method_declaration":
				h.emitAspNetActionAttr(n, parent, src, filePath, result, funcRanges)
			}
		}
	})
}

func (h *CSharpHandler) emitAspNetControllerAttr(attrList *sitter.Node, classNode *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	className := extractCSharpClassName(classNode, src)
	if className == "" {
		return
	}

	isController := false
	for i := 0; i < int(attrList.ChildCount()); i++ {
		a := attrList.Child(i)
		if a == nil || a.Type() != "attribute" {
			continue
		}
		name := extractCSharpAttrName(a, src)
		if name == "ApiController" || name == "Controller" || name == "Route" {
			isController = true
			break
		}
	}

	if !isController {
		return
	}

	for _, n := range result.Nodes {
		if n.Name == className && n.Kind == basetypes.KindType {
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaAspnetController] = true
			break
		}
	}
}

func (h *CSharpHandler) emitAspNetActionAttr(attrList *sitter.Node, methodNode *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, funcRanges []funcRange) {
	methodName := extractCSharpMethodName(methodNode, src)
	if methodName == "" {
		return
	}

	classNode := findEnclosingCSharpContainerNode(methodNode)
	if classNode == nil {
		return
	}
	className := extractCSharpClassName(classNode, src)
	if className == "" {
		return
	}

	for i := 0; i < int(attrList.ChildCount()); i++ {
		a := attrList.Child(i)
		if a == nil || a.Type() != "attribute" {
			continue
		}
		attrName := extractCSharpAttrName(a, src)
		httpMethod, isRoute := aspnetRouteAttrs[attrName]
		if !isRoute && attrName != "Route" && attrName != "AcceptVerbs" {
			continue
		}
		if !isRoute {
			httpMethod = "ANY"
		}

		routePath := extractCSharpAttrRoutePath(a, src)
		line := int(attrList.StartPoint().Row) + 1
		callerID := findEnclosingFunc(funcRanges, line)
		if callerID == "" {
			continue
		}

		meta := map[string]any{
			basetypes.MetaVia:        "aspnet.action",
			basetypes.MetaHTTPMethod: httpMethod,
			basetypes.MetaHandler:    methodName,
			"controller":             className,
		}
		var canonical string
		var contractID string
		if routePath != "" {
			var paramNames []string
			canonical, paramNames = basetypes.NormalizeRoutePath(routePath)
			meta[basetypes.MetaRoutePath] = canonical
			contractID = basetypes.BuildContractID("http", httpMethod, canonical)
			meta[basetypes.MetaContractID] = contractID
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
		}

		toNode := basetypes.ToNode{Name: methodName, Language: basetypes.LanguageCSharp, NodeKind: basetypes.KindMethod, IsResolved: false}
		edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeCalls, filePath, line, meta)
		result.AddEdge(edge)
		// 发射路由事件节点
		if routePath != "" {
			emitCSharpRouteEvent(canonical, httpMethod, contractID, callerID, line, "aspnet", filePath, result)
		}
	}
}

// emitCSharpRouteEvent 发射 C# ASP.NET 路由事件 KindEvent 节点
func emitCSharpRouteEvent(path, method, contractID, callerID string, line int, framework, filePath string, result *basetypes.ExtractionResult) {
	eventID := basetypes.ToNode{
		NodeKind: basetypes.KindEvent, Name: path,
		Method: method, FilePath: filePath, Language: basetypes.LanguageCSharp, IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID: eventID, Kind: basetypes.KindEvent, Name: path,
		FilePath: filePath, Language: basetypes.LanguageCSharp,
		StartLine: line, EndLine: line,
		Meta: map[string]any{
			basetypes.MetaEventKind:  "route",
			basetypes.MetaPath:       path,
			basetypes.MetaHTTPMethod: method,
			basetypes.MetaFramework:  framework,
			basetypes.MetaContractID: contractID,
		},
	})
	result.AddEdge(&basetypes.Edge{
		From: callerID, To: eventID, Kind: basetypes.EdgeEmits,
		SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred,
	})
}

func extractCSharpAttrName(a *sitter.Node, src []byte) string {
	nameNode := a.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	name := nameNode.Content(src)
	if idx := strings.LastIndex(name, "."); idx >= 0 {
		name = name[idx+1:]
	}
	return name
}

func extractCSharpAttrRoutePath(a *sitter.Node, src []byte) string {
	for i := 0; i < int(a.ChildCount()); i++ {
		inner := a.Child(i)
		if inner == nil || inner.Type() != "attribute_argument_list" {
			continue
		}
		txt := inner.Content(src)
		txt = strings.TrimPrefix(txt, "(")
		txt = strings.TrimSuffix(txt, ")")
		txt = strings.TrimSpace(txt)
		if txt == "" {
			return ""
		}
		parts := strings.Split(txt, ",")
		path := strings.TrimSpace(parts[0])
		path = strings.Trim(path, "\"")
		if strings.HasPrefix(path, "name") || strings.HasPrefix(path, "order") {
			return ""
		}
		return path
	}
	return ""
}

func extractCSharpClassName(classNode *sitter.Node, src []byte) string {
	nameNode := classNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}

func extractCSharpMethodName(methodNode *sitter.Node, src []byte) string {
	nameNode := methodNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}

func inspectCSharpNode(node *sitter.Node, src []byte, visit func(*sitter.Node, []byte)) {
	if node == nil {
		return
	}
	visit(node, src)
	for i := 0; i < int(node.ChildCount()); i++ {
		inspectCSharpNode(node.Child(i), src, visit)
	}
}
