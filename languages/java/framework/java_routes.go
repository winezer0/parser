package framework

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// Spring MVC annotations map to HTTP methods.
var springRouteMethods = map[string]string{
	"GetMapping":     "GET",
	"PostMapping":    "POST",
	"PutMapping":     "PUT",
	"DeleteMapping":  "DELETE",
	"PatchMapping":   "PATCH",
	"RequestMapping": "ANY",
}

// JAX-RS annotations map to HTTP methods.
var jaxrsRouteMethods = map[string]string{
	"GET":     "GET",
	"POST":    "POST",
	"PUT":     "PUT",
	"DELETE":  "DELETE",
	"PATCH":   "PATCH",
	"OPTIONS": "OPTIONS",
	"HEAD":    "HEAD",
}

const springAnnotationPackage = "org/springframework/web/bind/annotation/"

// javaSpringAnnotationKind accepts only exact Spring annotation identities.
func javaSpringAnnotationKind(node *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) (string, string) {
	if node == nil {
		return "", ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return "", ""
	}
	name := nameNode.Content(src)
	for annotation, method := range springRouteMethods {
		if name == "org.springframework.web.bind.annotation."+annotation {
			return annotation, method
		}
		if name != annotation {
			continue
		}
		for _, binding := range imports {
			if binding.ImportPath == springAnnotationPackage+annotation && binding.LocalName == annotation {
				return annotation, method
			}
			if binding.ImportPath == springAnnotationPackage+"*" {
				return annotation, method
			}
		}
	}
	return "", ""
}

// javaSpringAnnotationArguments reads literal route arguments from the AST.
func javaSpringAnnotationArguments(node *sitter.Node, src []byte) (string, bool, bool, *sitter.Node) {
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return "", false, true, nil
	}
	path, hasPath, valid := "", false, true
	var methodNode *sitter.Node
	for index := 0; index < int(args.NamedChildCount()); index++ {
		arg := args.NamedChild(index)
		if arg == nil {
			continue
		}
		value := arg
		key := "value"
		if arg.Type() == "element_value_pair" {
			keyNode := arg.ChildByFieldName("key")
			value = arg.ChildByFieldName("value")
			if keyNode == nil {
				continue
			}
			key = keyNode.Content(src)
		}
		switch key {
		case "path", "value":
			hasPath = true
			literal, ok := javaSpringLiteralString(value, src)
			if !ok {
				valid = false
			}
			path = literal
		case "method":
			methodNode = value
		}
	}
	return path, hasPath, valid, methodNode
}

// javaSpringLiteralString accepts a complete Java string literal.
func javaSpringLiteralString(node *sitter.Node, src []byte) (string, bool) {
	if node == nil || node.Type() != "string_literal" {
		return "", false
	}
	value, err := strconv.Unquote(node.Content(src))
	return value, err == nil
}

// javaSpringRequestMethods accepts static RequestMethod enum members.
func javaSpringRequestMethods(node *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) []string {
	if node == nil {
		return []string{"ANY"}
	}
	if node.Type() == "element_value_array_initializer" {
		methods := make([]string, 0, node.NamedChildCount())
		seen := map[string]bool{}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			method := javaSpringRequestMethod(node.NamedChild(index), src, imports)
			if method == "" {
				return nil
			}
			if !seen[method] {
				methods = append(methods, method)
				seen[method] = true
			}
		}
		return methods
	}
	if method := javaSpringRequestMethod(node, src, imports); method != "" {
		return []string{method}
	}
	return nil
}

// javaSpringRequestMethod reads one known Spring enum member.
func javaSpringRequestMethod(node *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) string {
	if node == nil || node.Type() != "field_access" {
		return ""
	}
	object := node.ChildByFieldName("object")
	field := node.ChildByFieldName("field")
	if object == nil || field == nil {
		return ""
	}
	qualifier := object.Content(src)
	if qualifier != "org.springframework.web.bind.annotation.RequestMethod" && !javaSpringRequestMethodImported(qualifier, imports) {
		return ""
	}
	method := field.Content(src)
	if jaxrsRouteMethods[method] == method {
		return method
	}
	return ""
}

// javaSpringRequestMethodImported requires the Spring enum binding for simple qualifiers.
func javaSpringRequestMethodImported(qualifier string, imports []basetypes.ImportBindingFact) bool {
	if qualifier != "RequestMethod" {
		return false
	}
	for _, binding := range imports {
		if binding.ImportPath == springAnnotationPackage+"RequestMethod" && binding.LocalName == qualifier {
			return true
		}
		if binding.ImportPath == springAnnotationPackage+"*" {
			return true
		}
	}
	return false
}

// EmitRoutes emits Java framework route event nodes (Spring Boot + JAX-RS)
func EmitRoutes(src []byte, em *tsemitter.NodeEmitter) {
	routes := routeEmitter{source: src, emitter: em, seen: make(map[string]struct{})}
	routes.walk(em.Root, "")
}

// routeEmitter owns route traversal state for one extraction.
type routeEmitter struct {
	source  []byte
	emitter *tsemitter.NodeEmitter
	seen    map[string]struct{}
}

// walkSpringRouteNodes visits Java annotations once while carrying the nearest class prefix.
func (r *routeEmitter) walk(node *sitter.Node, classPrefix string) {
	src, em := r.source, r.emitter
	if node == nil {
		return
	}
	emitJavaInterceptor(node, src, em)
	if node.Type() == "class_declaration" {
		var known bool
		classPrefix, known = javaClassRoutePrefix(node, src, em.Result.ImportBindingFacts)
		if !known {
			return
		}
	}
	if node.Type() == "annotation" || node.Type() == "marker_annotation" {
		r.emitSpringAnnotationRoute(node, classPrefix)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		r.walk(node.NamedChild(index), classPrefix)
	}
}

// javaClassRoutePrefix extracts a class-level Spring request mapping prefix.
func javaClassRoutePrefix(classNode *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) (string, bool) {
	if classNode == nil {
		return "", true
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
			kind, _ := javaSpringAnnotationKind(annotation, src, imports)
			if kind != "RequestMapping" {
				continue
			}
			prefix, _, ok, _ := javaSpringAnnotationArguments(annotation, src)
			if !ok {
				return "", false
			}
			if prefix != "" && !strings.HasPrefix(prefix, "/") {
				prefix = "/" + prefix
			}
			return prefix, true
		}
	}
	return "", true
}

// emitSpringAnnotationRoute emits routes only for proven Spring annotations on methods.
func (r *routeEmitter) emitSpringAnnotationRoute(n *sitter.Node, classPrefix string) {
	src, em, seen := r.source, r.emitter, r.seen
	anno, method := javaSpringAnnotationKind(n, src, em.Result.ImportBindingFacts)
	if anno == "" || findSpringRouteMethod(n) == nil {
		return
	}
	path, hasPath, valid, methodNode := javaSpringAnnotationArguments(n, src)
	if !valid || (!hasPath && anno == "RequestMapping") {
		return
	}
	methods := []string{method}
	if anno == "RequestMapping" {
		methods = javaSpringRequestMethods(methodNode, src, em.Result.ImportBindingFacts)
	}
	if classPrefix != "" {
		path = classPrefix + path
	}
	if path == "" {
		path = "/"
	}
	ownerName := javasyntax.IdentifierName(findSpringRouteMethod(n), src)
	for _, method := range methods {
		line := int(n.StartPoint().Row) + 1
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)
		contractID := graphrelations.BuildContractID("http", method, canonical)

		meta := map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       canonical,
			basetypes.MetaHTTPMethod: method,
			basetypes.MetaFramework:  basetypes.FrameworkSpring,
			basetypes.MetaContractID: contractID,
		}
		if ownerName != "" {
			meta[basetypes.MetaRouteHandlers] = []string{ownerName}
		}
		if len(paramNames) > 0 {
			meta[basetypes.MetaPathParams] = paramNames
		}
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindEvent, Name: canonical, FilePath: em.FilePath,
			Language: basetypes.LanguageJava, StartLine: line, EndLine: line, Meta: meta,
		})
		node.ID = em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: contractID, FilePath: em.FilePath, StartLine: line, IsResolved: true})
		if _, ok := seen[node.ID]; ok {
			continue
		}
		seen[node.ID] = struct{}{}
		em.Result.AddNode(node)
		emitSpringRouteHandlerEdge(n, src, em, node.ID)
	}
}

// emitSpringRouteHandlerEdge connects a route contract to its source method.
func emitSpringRouteHandlerEdge(routeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, routeID string) {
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

// findSpringRouteMethod finds the method owning a route annotation.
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

// findEmittedJavaMethodID matches a source method with its emitted identity.
func findEmittedJavaMethodID(methodNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter) string {
	name := javasyntax.IdentifierName(methodNode, src)
	if name == "" {
		return ""
	}
	startLine := int(methodNode.StartPoint().Row) + 1
	candidates := em.Result.Nodes
	if em.Result.FileFactIndex != nil {
		candidates = em.Result.FileFactIndex.FunctionsNamed(name)
	}
	for _, node := range candidates {
		if node.Kind == basetypes.KindMethod && node.Name == name &&
			node.FilePath == em.FilePath && node.StartLine == startLine {
			return node.ID
		}
	}
	return ""
}
