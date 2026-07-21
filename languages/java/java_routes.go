package java

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// Spring MVC 注解 → HTTP method
var springRouteMethods = map[string]string{
	"GetMapping":     "GET",
	"PostMapping":    "POST",
	"PutMapping":     "PUT",
	"DeleteMapping":  "DELETE",
	"PatchMapping":   "PATCH",
	"RequestMapping": "ANY",
}

// JAX-RS 注解 → HTTP method
var jaxrsRouteMethods = map[string]string{
	"GET":     "GET",
	"POST":    "POST",
	"PUT":     "PUT",
	"DELETE":  "DELETE",
	"PATCH":   "PATCH",
	"OPTIONS": "OPTIONS",
	"HEAD":    "HEAD",
}

// springRouteRe 匹配 @XxxMapping(value="/path", ...) 中的路径
var springNamedPathRe = regexp.MustCompile(`(?:value|path)\s*=\s*"([^"]+)"`)
var springPositionalPathRe = regexp.MustCompile(`@\w+\s*\(\s*"([^"]+)"`)

// springAnnotationPath 读取 Spring 路由注解的命名或位置路径。
func springAnnotationPath(text string) (string, bool) {
	for _, pattern := range []*regexp.Regexp{springNamedPathRe, springPositionalPathRe} {
		match := pattern.FindStringSubmatch(text)
		if len(match) > 1 {
			return strings.TrimSpace(match[1]), true
		}
	}
	return "", false
}

// ProcessRoutes 发射 Java 框架路由事件节点（Spring Boot + JAX-RS）
// 实现 RouteProcessor 接口
func (h *JavaHandler) ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitSpringRoutes(em.Root, src, em)
}

func (h *JavaHandler) emitSpringRoutes(root *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	classPrefixes := detectSpringClassPrefixes(root, src)
	seen := make(map[string]struct{})
	walkJavaNodes(root, func(n *sitter.Node) bool {
		if n.Type() == "annotation" {
			h.emitSpringAnnotationRoute(n, src, em, classPrefixes, seen)
		}
		return true
	})
}

func detectSpringClassPrefixes(root *sitter.Node, src []byte) map[int]string {
	prefixes := make(map[int]string)
	walkJavaNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "class_declaration" {
			return true
		}
		body := n.ChildByFieldName("body")
		if body == nil {
			return true
		}
		// 查找类上的 @RequestMapping
		for i := 0; i < int(n.NamedChildCount()); i++ {
			mod := n.NamedChild(i)
			if mod == nil || mod.Type() != "modifiers" {
				continue
			}
			for j := 0; j < int(mod.NamedChildCount()); j++ {
				a := mod.NamedChild(j)
				if a == nil || a.Type() != "annotation" {
					continue
				}
				text := a.Content(src)
				if strings.Contains(text, "@RequestMapping") || strings.Contains(text, "@RestController") {
					if prefix, ok := springAnnotationPath(text); ok {
						if !strings.HasPrefix(prefix, "/") {
							prefix = "/" + prefix
						}
						startLine := int(body.StartPoint().Row) + 1
						endLine := int(body.EndPoint().Row) + 1
						for ln := startLine; ln <= endLine; ln++ {
							prefixes[ln] = prefix
						}
					}
				}
			}
		}
		return true
	})
	return prefixes
}

func (h *JavaHandler) emitSpringAnnotationRoute(n *sitter.Node, src []byte, em *basetypes.NodeEmitter, classPrefixes map[int]string, seen map[string]struct{}) {
	text := n.Content(src)
	// 检测 Spring MVC 注解
	for anno, method := range springRouteMethods {
		if !strings.Contains(text, "@"+anno) {
			continue
		}
		path, hasPath := springAnnotationPath(text)
		if !hasPath {
			if anno == "RequestMapping" {
				continue
			}
			// 无显式路径 → 用默认
		}
		line := int(n.StartPoint().Row) + 1

		// 拼接类级前缀
		if prefix, ok := classPrefixes[line]; ok {
			path = prefix + path
		}
		if path == "" {
			path = "/"
		}
		canonical, paramNames := basetypes.NormalizeRoutePath(path)
		contractID := basetypes.BuildContractID("http", method, canonical)

		meta := map[string]any{
			basetypes.MetaEventKind:  "route",
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: method,
			basetypes.MetaFramework:  "spring",
			basetypes.MetaContractID: contractID,
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		node := &basetypes.Node{
			Kind:     basetypes.KindEvent,
			Name:     canonical,
			FilePath: em.FilePath, Language: basetypes.LanguageJava,
			StartLine: line, EndLine: line, Meta: meta,
		}
		em.PrepareNode(node)
		if _, ok := seen[node.ID]; ok {
			return
		}
		seen[node.ID] = struct{}{}
		em.Result.AddNode(em.PrepareNode(node))
		h.emitSpringRouteHandlerEdge(n, src, em, node.ID)
		return
	}
}

func (h *JavaHandler) emitSpringRouteHandlerEdge(routeNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, routeID string) {
	methodNode := findSpringRouteMethod(routeNode)
	if methodNode == nil || routeID == "" {
		return
	}
	methodID := findEmittedJavaMethodID(methodNode, src, em)
	if methodID == "" {
		return
	}
	line := int(routeNode.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: routeID, IsResolved: true}
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: methodID, To: toNode, Kind: basetypes.EdgeHandlesRoute, Line: line}))
}

func findSpringRouteMethod(routeNode *sitter.Node) *sitter.Node {
	if routeNode == nil {
		return nil
	}
	for p := routeNode.Parent(); p != nil; p = p.Parent() {
		switch p.Type() {
		case "method_declaration":
			return p
		case "class_declaration", "interface_declaration", "enum_declaration":
			return nil
		}
	}
	return nil
}

func findEmittedJavaMethodID(methodNode *sitter.Node, src []byte, em *basetypes.NodeEmitter) string {
	name := javaIdentifierName(methodNode, src)
	if name == "" {
		return ""
	}
	startLine := int(methodNode.StartPoint().Row) + 1
	for _, node := range em.Result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == name &&
			node.FilePath == em.FilePath && node.StartLine == startLine {
			return node.ID
		}
	}
	return ""
}
