package csharp

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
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

var (
	azureHTTPTriggerRe = regexp.MustCompile(`(?s)\[HttpTrigger\s*\((.*?)\)\]`)
	azureHTTPMethodRe  = regexp.MustCompile(`(?i)["'](GET|POST|PUT|DELETE|PATCH|HEAD|OPTIONS)["']`)
	azureHTTPRouteRe   = regexp.MustCompile(`(?i)\bRoute\s*=\s*["']([^"']+)["']`)
)

func (h *CSharpHandler) emitAspNetEdges(em *tsemitter.NodeEmitter, src []byte, ctx *basetypes.HandlerCtx) {
	result := em.Result
	hasAspNet := false
	index := ctx.GetSyntaxFacts(em.Root)
	for _, n := range index.Nodes("using_directive") {
		if strings.Contains(n.Content(src), "Microsoft.AspNetCore") {
			hasAspNet = true
		}
	}
	if !hasAspNet {
		return
	}

	functionBodies := h.csharpFunctionBodies(em, ctx, src)

	for _, n := range index.Nodes("attribute_list") {
		parent := n.Parent()
		if parent == nil {
			continue
		}
		switch parent.Type() {
		case "class_declaration":
			h.emitAspNetControllerAttr(n, parent, src, result)
		case "method_declaration":
			h.emitAspNetActionAttr(n, parent, src, em, functionBodies)
		}
	}
}

// emitAzureFunctionRoutes extracts explicit Azure Functions HTTP trigger routes.
func (h *CSharpHandler) emitAzureFunctionRoutes(em *tsemitter.NodeEmitter, src []byte) {
	text := string(src)
	functionBodies := buildCSharpFunctionBodyIndex(em.Root, buildFuncRanges(em.Result), em.Result, src)
	for _, match := range azureHTTPTriggerRe.FindAllStringSubmatchIndex(text, -1) {
		body := text[match[2]:match[3]]
		routeMatch := azureHTTPRouteRe.FindStringSubmatch(body)
		if len(routeMatch) != 2 || routeMatch[1] == "" {
			continue
		}
		line := lineAtCSharpOffset(text, match[0])
		methodID := csharpOwnerIDAtByte(uint32(match[0]), functionBodies)
		methodNode := em.Result.NodeByID(methodID)
		if methodNode == nil || methodNode.Kind != basetypes.KindMethod {
			continue
		}
		methods := azureHTTPMethods(body)
		if len(methods) == 0 {
			methods = []string{"ANY"}
		}
		canonical, _ := graphrelations.NormalizeRoutePath(routeMatch[1])
		for _, method := range methods {
			contractID := graphrelations.BuildContractID("http", method, canonical)
			emitCSharpRouteEventWithProof(canonical, method, contractID, methodNode.ID, line, basetypes.FrameworkASPNet, methodNode.Name, "azure_functions_http_trigger", em)
		}
	}
}

func azureHTTPMethods(body string) []string {
	seen := make(map[string]struct{})
	var methods []string
	for _, match := range azureHTTPMethodRe.FindAllStringSubmatch(body, -1) {
		method := strings.ToUpper(match[1])
		if _, exists := seen[method]; exists {
			continue
		}
		seen[method] = struct{}{}
		methods = append(methods, method)
	}
	return methods
}

func (h *CSharpHandler) emitAspNetControllerAttr(attrList *sitter.Node, classNode *sitter.Node, src []byte, result *basetypes.ExtractionResult) {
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

func (h *CSharpHandler) emitAspNetActionAttr(attrList *sitter.Node, methodNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, functionBodies csharpFunctionBodyIndex) {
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
		callerID := csharpOwnerIDAt(methodNode, functionBodies, nil)
		if callerID == "" {
			continue
		}
		callerID, ok := graphrelations.NormalizeRouteOwnerID(callerID)
		if !ok {
			continue
		}

		var canonical string
		var contractID string
		if routePath != "" {
			canonical, _ = graphrelations.NormalizeRoutePath(routePath)
			contractID = graphrelations.BuildContractID("http", httpMethod, canonical)
		}

		// Emit routing event node; the event metadata is the source for route Provides edges.
		if routePath != "" {
			emitCSharpRouteEvent(canonical, httpMethod, contractID, callerID, line, basetypes.FrameworkASPNet, methodName, em)
		}
	}
}

// emitCSharpRouteEvent emits a C# ASP.NET routing event KindEvent node
func emitCSharpRouteEvent(path, method, contractID, callerID string, line int, framework, handler string, em *tsemitter.NodeEmitter) {
	emitCSharpRouteEventWithProof(path, method, contractID, callerID, line, framework, handler, "", em)
}

func emitCSharpRouteEventWithProof(path, method, contractID, callerID string, line int, framework, handler, proof string, em *tsemitter.NodeEmitter) {
	result := em.Result
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindEvent, Name: path, StartLine: line, EndLine: line,
		Language: basetypes.LanguageCSharp,
		Meta: map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       path,
			basetypes.MetaHTTPMethod: method,
			basetypes.MetaFramework:  framework,
			basetypes.MetaContractID: contractID,
		},
	})
	if proof != "" {
		node.Meta[basetypes.MetaRouterFrameworkProof] = proof
		node.Meta[basetypes.MetaRouterResolutionState] = basetypes.RouterResolutionResolved
	}
	if handler != "" {
		node.Meta[basetypes.MetaRouteHandlers] = []string{handler}
	}
	result.AddNode(node)
	result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: callerID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
		Kind: basetypes.EdgeEmits, Line: line, Origin: basetypes.OriginASTInferred,
	}))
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

// extractCSharpAttrRoutePath accepts only a positional or template-named literal argument.
func extractCSharpAttrRoutePath(a *sitter.Node, src []byte) string {
	for i := 0; i < int(a.NamedChildCount()); i++ {
		args := a.NamedChild(i)
		if args.Type() != "attribute_argument_list" {
			continue
		}
		for j := 0; j < int(args.NamedChildCount()); j++ {
			arg := args.NamedChild(j)
			if arg.Type() != "attribute_argument" || arg.NamedChildCount() == 0 {
				continue
			}
			if name := arg.ChildByFieldName("name"); name != nil && name.Content(src) != "template" {
				continue
			}
			value := arg.NamedChild(int(arg.NamedChildCount()) - 1)
			switch value.Type() {
			case "string_literal":
				text, err := strconv.Unquote(value.Content(src))
				if err == nil {
					return text
				}
			case "verbatim_string_literal":
				text := value.Content(src)
				if len(text) >= 3 {
					return strings.ReplaceAll(text[2:len(text)-1], `""`, `"`)
				}
			}
			return ""
		}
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
