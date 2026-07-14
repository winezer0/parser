package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitSpringEdges 扫描 Kotlin 源码中的 Spring 框架语义并发射关联边
func (h *KtHandler) emitSpringEdges(src []byte, em *basetypes.NodeEmitter) {
	root := em.Root
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildFuncRanges(result)
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "annotation" {
			text := strings.TrimSpace(node.Content(src))
			text = strings.TrimPrefix(text, "@")
			if idx := strings.Index(text, "("); idx >= 0 {
				text = text[:idx]
			}
			text = strings.TrimSpace(text)
			if text == "" {
				return
			}
			switch text {
			case "Controller", "RestController", "Service", "Repository", "Component", "SpringBootApplication":
				h.emitSpringBeanMeta(node, src, filePath, result)
			case "GetMapping", "PostMapping", "PutMapping", "DeleteMapping", "PatchMapping", "RequestMapping":
				h.emitSpringRouteEdge(node, text, src, filePath, result, funcRanges)
			case "Autowired", "Inject":
				h.emitSpringInjectEdge(node, src, filePath, result, funcRanges)
			case "Entity", "Table":
				h.emitSpringEntityMeta(node, text, src, filePath, result)
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
}

// emitSpringBeanMeta 标记 Spring Bean 类节点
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

// findSpringAnnotatedClass 查找注解所属的类节点
func findSpringAnnotatedClass(node *sitter.Node) *sitter.Node {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() == "class_declaration" {
			return current
		}
	}
	return nil
}

// emitSpringRouteEdge 发射 Spring MVC 路由边
func (h *KtHandler) emitSpringRouteEdge(ann *sitter.Node, annName string, src []byte, filePath string, result *basetypes.ExtractionResult, funcRanges []funcRange) {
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
	annotationText := strings.TrimSpace(ann.Content(src))
	routePath := extractSpringRoutePath(annotationText)
	httpMethod := springAnnotationToHTTP(annName)
	line := int(ann.StartPoint().Row) + 1
	callerID := findEnclosingFunc(funcRanges, line)
	if callerID == "" {
		return
	}
	mapping := annName
	if routePath != "" {
		mapping = annName + "(" + routePath + ")"
	}
	meta := map[string]any{
		basetypes.MetaVia:        "spring.mvc",
		basetypes.MetaHTTPMethod: httpMethod,
		basetypes.MetaRoutePath:  routePath,
		"mapping":                mapping,
		basetypes.MetaHandler:    methodName,
	}
	toNode := basetypes.ToNode{Name: methodName, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindMethod, IsResolved: false}
	edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeCalls, filePath, line, meta)
	result.AddEdge(edge)
	// 发射路由事件节点
	if routePath != "" {
		emitKotlinRouteEvent(routePath, httpMethod, callerID, line, "spring", filePath, result)
	}
}

// emitKotlinRouteEvent 发射 Kotlin 路由事件 KindEvent 节点
func emitKotlinRouteEvent(rawPath, method, callerID string, line int, framework, filePath string, result *basetypes.ExtractionResult) {
	canonical, paramNames := basetypes.NormalizeRoutePath(rawPath)
	contractID := basetypes.BuildContractID("http", method, canonical)
	eventID := basetypes.ToNode{
		NodeKind: basetypes.KindEvent, Name: canonical,
		Method: method, FilePath: filePath, Language: basetypes.LanguageKotlin, IsResolved: true,
	}.ToNodeID()
	meta := map[string]any{
		basetypes.MetaEventKind:  "route",
		basetypes.MetaPath:       canonical,
		basetypes.MetaHTTPMethod: method,
		basetypes.MetaFramework:  framework,
		basetypes.MetaContractID: contractID,
	}
	if len(paramNames) > 0 {
		meta[basetypes.MetaPathParams] = paramNames
	}
	result.AddNode(&basetypes.Node{
		ID: eventID, Kind: basetypes.KindEvent, Name: canonical,
		FilePath: filePath, Language: basetypes.LanguageKotlin,
		StartLine: line, EndLine: line, Meta: meta,
	})
	result.AddEdge(&basetypes.Edge{
		From: callerID, To: eventID, Kind: basetypes.EdgeEmits,
		SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred,
	})
}

// findSpringAnnotatedMethod 查找注解所属的方法节点
func findSpringAnnotatedMethod(node *sitter.Node) *sitter.Node {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() == "function_declaration" {
			return current
		}
	}
	return nil
}

// extractSpringRoutePath 从 Spring 注解文本中提取路径
func extractSpringRoutePath(annotationText string) string {
	start := strings.Index(annotationText, "(")
	if start < 0 {
		return ""
	}
	inner := annotationText[start+1:]
	end := strings.LastIndex(inner, ")")
	if end >= 0 {
		inner = inner[:end]
	}
	parts := strings.Split(inner, ",")
	if len(parts) == 0 {
		return ""
	}
	path := strings.TrimSpace(parts[0])
	path = strings.Trim(path, "\"'")
	return path
}

// springAnnotationToHTTP 将 Spring 注解名映射为 HTTP 方法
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

// emitSpringInjectEdge 发射 Spring 依赖注入边
func (h *KtHandler) emitSpringInjectEdge(ann *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, funcRanges []funcRange) {
	parent := ann.Parent()
	if parent == nil {
		return
	}
	var fieldName string
	for i := 0; i < int(parent.NamedChildCount()); i++ {
		c := parent.NamedChild(i)
		if c != nil && c.Type() == "simple_identifier" {
			fieldName = c.Content(src)
			break
		}
	}
	if fieldName == "" {
		return
	}
	line := int(ann.StartPoint().Row) + 1
	callerID := findEnclosingFunc(funcRanges, line)
	if callerID == "" {
		return
	}
	meta := map[string]any{
		basetypes.MetaVia:     "spring.di",
		basetypes.MetaDIToken: fieldName,
		"injection":           "field",
	}
	toNode := basetypes.ToNode{Name: fieldName, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindField, IsResolved: false}
	edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeConsumes, filePath, line, meta)
	result.AddEdge(edge)
}

// emitSpringEntityMeta 标记 Spring Data 实体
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
		annotationText := strings.TrimSpace(ann.Content(src))
		if idx := strings.Index(annotationText, "("); idx >= 0 {
			inner := annotationText[idx+1:]
			if end := strings.LastIndex(inner, ")"); end >= 0 {
				inner = inner[:end]
			}
			for _, part := range strings.Split(inner, ",") {
				part = strings.TrimSpace(part)
				if strings.HasPrefix(part, "name=") || strings.HasPrefix(part, "name =") {
					val := strings.TrimSpace(strings.SplitN(part, "=", 2)[1])
					val = strings.Trim(val, "\"'")
					if val != "" {
						tableName = val
					}
				}
			}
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
