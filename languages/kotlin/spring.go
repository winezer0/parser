package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	ktdecl "github.com/winezer0/parser/languages/kotlin/declarations"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitSpringEdges scans the Spring framework semantics in Kotlin source code and emits associated edges
func (h *KtHandler) emitSpringEdges(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	filePath := em.FilePath
	result := em.Result
	functionBodies := h.kotlinFunctionBodies(em, ctx)
	index := ctx.GetSyntaxFacts(em.Root)
	for _, node := range index.Nodes("annotation") {
		text := strings.TrimSpace(node.Content(src))
		text = strings.TrimPrefix(text, "@")
		if idx := strings.Index(text, "("); idx >= 0 {
			text = text[:idx]
		}
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		switch text {
		case "Controller", "RestController", "Service", "Repository", "Component", "SpringBootApplication":
			h.emitSpringBeanMeta(node, src, filePath, result)
		case "GetMapping", "PostMapping", "PutMapping", "DeleteMapping", "PatchMapping", "RequestMapping":
			h.emitSpringRouteEdge(node, text, src, em, functionBodies)
		case "Autowired", "Inject":
			h.emitSpringInjectEdge(node, src, em)
		case "Entity", "Table":
			h.emitSpringEntityMeta(node, text, src, filePath, result)
		}
	}
}

// emitSpringBeanMeta marks the Spring Bean class node
func (h *KtHandler) emitSpringBeanMeta(ann *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	parent := ann.Parent()
	if parent == nil {
		return
	}
	classNode := findSpringAnnotatedClass(parent)
	if classNode == nil {
		return
	}
	var className string
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		c := classNode.NamedChild(i)
		if c != nil && c.Type() == "type_identifier" {
			className = c.Content(src)
			break
		}
	}
	if className == "" {
		return
	}
	for _, n := range result.Nodes {
		if n.Name == className && (n.Kind == basetypes.KindType) {
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaSpringBean] = true
		}
	}
}

// findSpringAnnotatedClass finds the class node to which the annotation belongs
func findSpringAnnotatedClass(node *sitter.Node) *sitter.Node {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() == "class_declaration" {
			return current
		}
	}
	return nil
}

// emitSpringRouteEdge emits Spring MVC routing edge
func (h *KtHandler) emitSpringRouteEdge(ann *sitter.Node, annName string, src []byte, em *tsemitter.NodeEmitter, functionBodies *functions.FunctionBodyIndex) {
	parent := ann.Parent()
	if parent == nil {
		return
	}
	methodNode := findSpringAnnotatedMethod(parent)
	if methodNode == nil {
		return
	}
	var methodName string
	for i := 0; i < int(methodNode.NamedChildCount()); i++ {
		c := methodNode.NamedChild(i)
		if c != nil && c.Type() == "simple_identifier" {
			methodName = c.Content(src)
			break
		}
	}
	if methodName == "" {
		return
	}
	routePath := extractSpringRoutePath(ann, src)
	methods := []string{springAnnotationToHTTP(annName)}
	if annName == "RequestMapping" {
		methods = kotlinRequestMappingMethods(ann, src)
	}
	if len(methods) == 0 {
		return
	}
	line := int(ann.StartPoint().Row) + 1
	callerID := functionBodies.FindEnclosingFuncAtByte(methodNode.StartByte())
	if callerID == "" {
		return
	}
	// Emit routing event node
	if routePath != "" {
		for _, method := range methods {
			emitKotlinRouteEvent(routePath, method, callerID, line, basetypes.FrameworkSpring, methodName, em)
		}
	}
}

// emitKotlinRouteEvent emits a Kotlin routing event KindEvent node
func emitKotlinRouteEvent(rawPath, method, callerID string, line int, framework, handler string, em *tsemitter.NodeEmitter) *basetypes.Node {
	filePath := em.FilePath
	result := em.Result
	canonical, paramNames := graphrelations.NormalizeRoutePath(rawPath)
	contractID := graphrelations.BuildContractID("http", method, canonical)
	meta := map[string]any{
		basetypes.MetaEventKind:  basetypes.EventKindRoute,
		basetypes.MetaPath:       canonical,
		basetypes.MetaHTTPMethod: method,
		basetypes.MetaFramework:  framework,
		basetypes.MetaContractID: contractID,
	}
	if handler != "" {
		meta[basetypes.MetaRouteHandlers] = []string{handler}
	}
	if len(paramNames) > 0 {
		meta[basetypes.MetaPathParams] = paramNames
	}
	eventNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID:   em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: contractID, FilePath: filePath, StartLine: line, IsResolved: true}),
		Kind: basetypes.KindEvent, Name: canonical, FilePath: filePath,
		Language: basetypes.LanguageKotlin, StartLine: line, EndLine: line, Meta: meta,
	})
	result.AddNode(eventNode)
	result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: callerID, To: basetypes.ToNode{ID: eventNode.ID, IsResolved: true},
		Kind: basetypes.EdgeEmits, SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred,
	}))
	return eventNode
}

// findSpringAnnotatedMethod finds the method node to which the annotation belongs
func findSpringAnnotatedMethod(node *sitter.Node) *sitter.Node {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() == "function_declaration" {
			return current
		}
	}
	return nil
}

// extractSpringRoutePath returns only a statically known annotation path.
func extractSpringRoutePath(ann *sitter.Node, src []byte) string {
	return kotlinStaticAnnotationString(ann, src, "path", "value")
}

// kotlinRequestMappingMethods accepts only explicit RequestMethod enum values.
func kotlinRequestMappingMethods(ann *sitter.Node, src []byte) []string {
	args := kotlinFindChild(kotlinFindChild(ann, "constructor_invocation"), "value_arguments")
	if args == nil {
		return []string{"ANY"}
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil || arg.Type() != "value_argument" || arg.NamedChildCount() < 2 {
			continue
		}
		key := arg.NamedChild(0)
		if key == nil || key.Type() != "simple_identifier" || key.Content(src) != "method" {
			continue
		}
		value := arg.NamedChild(1)
		if value.Type() == "collection_literal" {
			methods := make([]string, 0, value.NamedChildCount())
			seen := map[string]bool{}
			for j := 0; j < int(value.NamedChildCount()); j++ {
				method := kotlinStaticRequestMethod(value.NamedChild(j), src)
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
		if method := kotlinStaticRequestMethod(value, src); method != "" {
			return []string{method}
		}
		return nil
	}
	return []string{"ANY"}
}

// kotlinStaticRequestMethod validates the complete enum expression.
func kotlinStaticRequestMethod(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "navigation_expression" {
		return ""
	}
	value := strings.TrimSpace(node.Content(src))
	if !strings.HasPrefix(value, "RequestMethod.") {
		return ""
	}
	method := strings.TrimPrefix(value, "RequestMethod.")
	switch method {
	case "GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS", "TRACE":
		return method
	}
	return ""
}

// kotlinStaticAnnotationString reads a positional or named literal argument.
func kotlinStaticAnnotationString(ann *sitter.Node, src []byte, names ...string) string {
	invocation := kotlinFindChild(ann, "constructor_invocation")
	args := kotlinFindChild(invocation, "value_arguments")
	if args == nil {
		return ""
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil || arg.Type() != "value_argument" {
			continue
		}
		value := arg.NamedChild(0)
		if value != nil && value.Type() == "simple_identifier" {
			name := value.Content(src)
			matched := false
			for _, allowed := range names {
				matched = matched || name == allowed
			}
			if !matched {
				continue
			}
			value = arg.NamedChild(1)
		} else if i != 0 {
			continue
		}
		if value == nil || value.Type() != "string_literal" || value.NamedChildCount() != 1 {
			return ""
		}
		content := value.NamedChild(0)
		if content != nil && content.Type() == "string_content" {
			return content.Content(src)
		}
		return ""
	}
	return ""
}

// springAnnotationToHTTP maps Spring annotation names to HTTP methods
func springAnnotationToHTTP(ann string) string {
	switch ann {
	case "GetMapping":
		return "GET"
	case "PostMapping":
		return "POST"
	case "PutMapping":
		return "PUT"
	case "DeleteMapping":
		return "DELETE"
	case "PatchMapping":
		return "PATCH"
	case "RequestMapping":
		return "ANY"
	}
	return "GET"
}

// emitSpringInjectEdge emits Spring dependency injection edge
func (h *KtHandler) emitSpringInjectEdge(ann *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	var property *sitter.Node
	for current := ann.Parent(); current != nil; current = current.Parent() {
		if current.Type() == "property_declaration" {
			property = current
			break
		}
		if current.Type() == "class_declaration" || current.Type() == "source_file" {
			return
		}
	}
	if property == nil {
		return
	}
	owner := findEnclosingKotlinTypeOwner(property)
	if owner == nil {
		return
	}
	ownerName := kotlinContainerName(owner, src)
	dependency := ktdecl.PropertyType(property, src)
	if ownerName == "" || dependency == "" {
		return
	}
	var ownerID string
	for _, node := range em.Result.Nodes {
		if node != nil && node.Kind == basetypes.KindType && node.Name == ownerName {
			ownerID = node.ID
			break
		}
	}
	if ownerID == "" {
		return
	}
	line := int(ann.StartPoint().Row) + 1
	toNode := kotlinDeclaredTypeRef(dependency).Target
	if toNode.Name == "" {
		return
	}
	meta := map[string]any{
		basetypes.MetaDIToken:   toNode.Name,
		basetypes.MetaInjection: "field",
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeConsumes, Line: line, Vias: []string{basetypes.ViaSpringDI}, Meta: meta})
	em.Result.AddEdge(edge)
}

// emitSpringEntityMeta tags Spring Data entities
func (h *KtHandler) emitSpringEntityMeta(ann *sitter.Node, annName string, src []byte, filePath string, result *basetypes.ExtractionResult) {
	parent := ann.Parent()
	if parent == nil {
		return
	}
	classNode := findSpringAnnotatedClass(parent)
	if classNode == nil {
		return
	}
	var className string
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		c := classNode.NamedChild(i)
		if c != nil && c.Type() == "type_identifier" {
			className = c.Content(src)
			break
		}
	}
	if className == "" {
		return
	}
	tableName := className
	if annName == "Table" {
		if name := kotlinStaticAnnotationString(ann, src, "name"); name != "" {
			tableName = name
		}
	}
	for _, n := range result.Nodes {
		if n.Name == className && n.Kind == basetypes.KindType {
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaSpringEntity] = true
			n.Meta[basetypes.MetaTableName] = tableName
		}
	}
}
