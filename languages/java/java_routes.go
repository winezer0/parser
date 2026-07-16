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
var springPathRe = regexp.MustCompile(`(?:value|path)\s*=\s*"([^"]+)"`)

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
					m := springPathRe.FindStringSubmatch(text)
					if m != nil {
						prefix := strings.TrimSpace(m[1])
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
		m := springPathRe.FindStringSubmatch(text)
		if m == nil {
			if anno == "RequestMapping" {
				continue
			}
			// 无显式路径 → 用默认
		}
		path := ""
		if m != nil {
			path = strings.TrimSpace(m[1])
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

		routeID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Language: "spring", Name: method + ":" + canonical, IsResolved: true}.ToNodeID()
		if _, ok := seen[routeID]; ok {
			return
		}
		seen[routeID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:   "route",
			basetypes.MetaPath:        canonical,
			basetypes.MetaHTTPMethod:  method,
			basetypes.MetaFramework:   "spring",
			basetypes.MetaContractID:  contractID,
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		node := &basetypes.Node{
			ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
			FilePath: em.FilePath, Language: basetypes.LanguageJava,
			StartLine: line, EndLine: line, Meta: meta,
		}
		em.AddNodeObj(node)
		return
	}
}
