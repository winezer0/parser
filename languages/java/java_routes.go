package java

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// Spring MVC annotation → HTTP method
var springRouteMethods = map[string]string{
	"GetMapping":     "GET",
	"PostMapping":    "POST",
	"PutMapping":     "PUT",
	"DeleteMapping":  "DELETE",
	"PatchMapping":   "PATCH",
	"RequestMapping": "ANY",
}

// JAX-RS annotation → HTTP method
var jaxrsRouteMethods = map[string]string{
	"GET":     "GET",
	"POST":    "POST",
	"PUT":     "PUT",
	"DELETE":  "DELETE",
	"PATCH":   "PATCH",
	"OPTIONS": "OPTIONS",
	"HEAD":    "HEAD",
}

// springNamedPathRe matches the path in @XxxMapping(value="/path", ...)
var springNamedPathRe = regexp.MustCompile(`(?:value|path)\s*=\s*"([^"]+)"`)
var springPositionalPathRe = regexp.MustCompile(`@\w+\s*\(\s*"([^"]+)"`)

// springAnnotationPath reads the named or positional path from a Spring route annotation.
func springAnnotationPath(text string) (string, bool) {
	for _, pattern := range []*regexp.Regexp{springNamedPathRe, springPositionalPathRe} {
		match := pattern.FindStringSubmatch(text)
		if len(match) > 1 {
			return strings.TrimSpace(match[1]), true
		}
	}
	return "", false
}

// ProcessRoutes emits Java framework route event nodes (Spring Boot + JAX-RS)
// Implements RouteProcessor interface
func (h *JavaHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitSpringRoutes(em.Root, src, em)
}

func (h *JavaHandler) emitSpringRoutes(root *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	seen := make(map[string]struct{})
	walkSpringRouteNodes(root, src, em, seen, "", h)
}

// walkSpringRouteNodes visits Java annotations once while carrying the nearest class prefix.
func walkSpringRouteNodes(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, seen map[string]struct{}, classPrefix string, handler *JavaHandler) {
	if node == nil {
		return
	}
	if node.Type() == "class_declaration" {
		classPrefix = javaClassRoutePrefix(node, src)
	}
	if node.Type() == "annotation" {
		handler.emitSpringAnnotationRoute(node, src, em, classPrefix, seen)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		walkSpringRouteNodes(node.NamedChild(index), src, em, seen, classPrefix, handler)
	}
}

// javaClassRoutePrefix extracts a class-level Spring request mapping prefix.
func javaClassRoutePrefix(classNode *sitter.Node, src []byte) string {
	if classNode == nil {
		return ""
	}
	for index := 0; index < int(classNode.NamedChildCount()); index++ {
		modifiers := classNode.NamedChild(index)
		if modifiers == nil || modifiers.Type() != "modifiers" {
			continue
		}
		for modifierIndex := 0; modifierIndex < int(modifiers.NamedChildCount()); modifierIndex++ {
			annotation := modifiers.NamedChild(modifierIndex)
			if annotation == nil || annotation.Type() != "annotation" {
				continue
			}
			text := annotation.Content(src)
			if !strings.Contains(text, "@RequestMapping") {
				continue
			}
			prefix, ok := springAnnotationPath(text)
			if !ok {
				return ""
			}
			if !strings.HasPrefix(prefix, "/") {
				prefix = "/" + prefix
			}
			return prefix
		}
	}
	return ""
}

// springClassPrefixForAnnotation resolves the nearest class-level mapping without a second AST pass.
func springClassPrefixForAnnotation(annotation *sitter.Node, src []byte) string {
	for parent := annotation.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() != "class_declaration" {
			continue
		}
		return javaClassRoutePrefix(parent, src)
	}
	return ""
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
		// Look for @RequestMapping on the class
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

func (h *JavaHandler) emitSpringAnnotationRoute(n *sitter.Node, src []byte, em *tsemitter.NodeEmitter, classPrefix string, seen map[string]struct{}) {
	text := n.Content(src)
	// Detect Spring MVC annotations
	for anno, method := range springRouteMethods {
		if !strings.Contains(text, "@"+anno) {
			continue
		}
		path, hasPath := springAnnotationPath(text)
		if !hasPath {
			if anno == "RequestMapping" {
				continue
			}
			// No explicit path → use default
		}
		line := int(n.StartPoint().Row) + 1

		// Prepend class-level prefix
		if classPrefix != "" {
			path = classPrefix + path
		}
		if path == "" {
			path = "/"
		}
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)
		contractID := graphrelations.BuildContractID("http", method, canonical)

		meta := map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: method,
			basetypes.MetaFramework:  basetypes.FrameworkSpring,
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

func (h *JavaHandler) emitSpringRouteHandlerEdge(routeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, routeID string) {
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
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: methodID, To: toNode, Kind: basetypes.EdgeProvides, Line: line}))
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

func findEmittedJavaMethodID(methodNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter) string {
	name := javaIdentifierName(methodNode, src)
	if name == "" {
		return ""
	}
	startLine := int(methodNode.StartPoint().Row) + 1
	candidates := em.Result.Nodes
	if em.Result.FileAnalysisIndex != nil {
		candidates = em.Result.FileAnalysisIndex.FunctionsNamed(name)
	}
	for _, node := range candidates {
		if node.Kind == basetypes.KindMethod && node.Name == name &&
			node.FilePath == em.FilePath && node.StartLine == startLine {
			return node.ID
		}
	}
	return ""
}
