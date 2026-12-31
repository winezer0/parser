package framework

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

// EmitAspNet emits ASP.NET controller and action facts using indexed syntax.
func (h *Handler) EmitAspNet(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	result := em.Result
	hasAspNet := false
	for _, n := range index.Nodes("using_directive") {
		if strings.Contains(n.Content(src), "Microsoft.AspNetCore") {
			hasAspNet = true
		}
	}
	if !hasAspNet {
		return
	}
	emitAspNetMiddleware(index, src, em)

	for _, n := range index.Nodes("attribute_list") {
		parent := n.Parent()
		if parent == nil {
			continue
		}
		switch parent.Type() {
		case "class_declaration":
			h.emitAspNetControllerAttr(n, parent, src, result)
		case "method_declaration":
			h.EmitAction(n, parent, src, em)
		}
	}
}

// EmitAzureRoutes extracts explicit Azure Functions HTTP trigger routes.
func (h *Handler) EmitAzureRoutes(em *tsemitter.NodeEmitter, src []byte) {
	text := string(src)
	for _, match := range azureHTTPTriggerRe.FindAllStringSubmatchIndex(text, -1) {
		body := text[match[2]:match[3]]
		routeMatch := azureHTTPRouteRe.FindStringSubmatch(body)
		if len(routeMatch) != 2 || routeMatch[1] == "" {
			continue
		}
		line := lineAtCSharpOffset(text, match[0])
		methodID := h.OwnerAtByte(uint32(match[0]))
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
			emitCSharpRouteEvent(routeEvent{path: canonical, method: method, contractID: contractID, callerID: methodNode.ID, line: line, framework: basetypes.FrameworkASPNet, handler: methodNode.Name, proof: "azure_functions_http_trigger"}, em)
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

func (h *Handler) emitAspNetControllerAttr(attrList *sitter.Node, classNode *sitter.Node, src []byte, result *basetypes.ExtractionResult) {
	className := ClassName(classNode, src)
	if className == "" {
		return
	}

	isController := false
	for i := 0; i < int(attrList.ChildCount()); i++ {
		a := attrList.Child(i)
		if a == nil || a.Type() != "attribute" {
			continue
		}
		name := AttrName(a, src)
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

// EmitAction emits route facts only when the action has an indexed declaration owner.
func (h *Handler) EmitAction(attrList *sitter.Node, methodNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	methodName := MethodName(methodNode, src)
	if methodName == "" {
		return
	}

	classNode := h.Container(methodNode)
	if classNode == nil {
		return
	}
	className := ClassName(classNode, src)
	if className == "" {
		return
	}

	for i := 0; i < int(attrList.ChildCount()); i++ {
		a := attrList.Child(i)
		if a == nil || a.Type() != "attribute" {
			continue
		}
		attrName := AttrName(a, src)
		httpMethod, isRoute := aspnetRouteAttrs[attrName]
		if !isRoute && attrName != "Route" && attrName != "AcceptVerbs" {
			continue
		}
		if !isRoute {
			httpMethod = "ANY"
		}

		routePath := AttributeRoutePath(a, src)
		line := int(attrList.StartPoint().Row) + 1
		callerID := h.OwnerAt(methodNode)
		if callerID == "" {
			continue
		}
		callerID, ok := graphrelations.NormalizeRouteOwnerID(em.Result, callerID)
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
			emitCSharpRouteEvent(routeEvent{path: canonical, method: httpMethod, contractID: contractID, callerID: callerID, line: line, framework: basetypes.FrameworkASPNet, handler: methodName}, em)
		}
	}
}

type routeEvent struct {
	path, method, contractID, callerID, framework, handler, proof string
	line                                                          int
}

// emitCSharpRouteEvent emits a routing event with its authoritative owner and proof.
func emitCSharpRouteEvent(route routeEvent, em *tsemitter.NodeEmitter) {
	path, method, contractID, callerID := route.path, route.method, route.contractID, route.callerID
	line, framework, handler, proof := route.line, route.framework, route.handler, route.proof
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

// AttrName returns the final identifier of an attribute name.
func AttrName(a *sitter.Node, src []byte) string {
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

// AttributeRoutePath accepts only a positional or template-named literal argument.
func AttributeRoutePath(a *sitter.Node, src []byte) string {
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

// ClassName returns the declared class name.
func ClassName(classNode *sitter.Node, src []byte) string {
	nameNode := classNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}

// MethodName returns the declared method or property name.
func MethodName(methodNode *sitter.Node, src []byte) string {
	nameNode := methodNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}
