package golang

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type goRouterFactEvent struct {
	fact   basetypes.RouterFact
	offset uint32
}

var goRouterReturnRe = regexp.MustCompile(`\breturn\s+([A-Za-z_]\w*)`)

// detectGoRouterFact extracts single-file router creation and composition operations.
func detectGoRouterFact(selection goSelectorCallMatch, src []byte, imports map[string]string) (goRouterFactEvent, bool) {
	evidenceSource := goRouterScopeSource(selection.expr.Node, src)
	operation := goRouterOperation(selection.method)
	framework := goFrameworkForImport(imports[selection.receiver])
	if operation != basetypes.RouterOperationCreate {
		framework = goRouteFramework(selection.receiver, imports, evidenceSource, 0)
	}
	if framework == "" {
		return goRouterFactEvent{}, false
	}
	if operation == "" && goFrameworkRouteMethod(framework, selection.method) {
		operation = basetypes.RouterOperationRoute
	}
	if operation == "" {
		return goRouterFactEvent{}, false
	}
	path, state := goRouterFactPath(selection.expr.Node, src)
	router := goAssignedRouterSymbol(selection.expr.Node, src)
	parent := selection.receiver
	if operation == basetypes.RouterOperationGroup && router == "" && selection.method == "Route" {
		router = goRouterClosureParameter(selection.expr.Node, src)
	}
	handlers, middlewares := []string(nil), []string(nil)
	if operation == basetypes.RouterOperationRoute {
		router = parent
		parent = ""
		handlers, middlewares = goRouteParticipants(selection.expr.Node, src, framework)
	}
	if operation == basetypes.RouterOperationMount {
		router = goRouterMountTarget(selection.expr.Node, src)
	}
	if operation == basetypes.RouterOperationUse {
		router = parent
		parent = ""
		path, state = "", basetypes.RouterResolutionResolved
	}
	if operation == basetypes.RouterOperationWith {
		path, state = "", basetypes.RouterResolutionResolved
	}
	participants := goRouterMiddlewareArguments(selection.expr.Node, src, operation, framework)
	return goRouterFactEvent{offset: selection.expr.Node.StartByte(), fact: basetypes.RouterFact{
		Framework: framework, FrameworkProof: "import_receiver", RouterSymbol: router,
		ParentRouter: parent, Operation: operation, RawPath: path, NormalizedPath: path,
		Handlers: handlers, Middlewares: middlewares,
		Participants: participants,
		Line:         basetypes.SourceLineFromZeroBased(selection.expr.StartLine), Origin: routerFactOrigin(state), ResolutionState: state,
	}}, true
}

// goRouterClosureParameter extracts the router parameter introduced by chi.Route.
func goRouterClosureParameter(call *sitter.Node, src []byte) string {
	args := call.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() < 2 {
		return ""
	}
	closure := args.NamedChild(1)
	if closure == nil || closure.Type() != "func_literal" {
		return ""
	}
	parameters := closure.ChildByFieldName("parameters")
	if parameters == nil || parameters.NamedChildCount() == 0 {
		return ""
	}
	return firstGoIdentifier(parameters.NamedChild(0).Content(src))
}

// goRouterOperation maps a framework method to a router composition operation.
func goRouterOperation(method string) string {
	switch method {
	case "Default", "New", "NewRouter":
		return basetypes.RouterOperationCreate
	case "Group", "Route":
		return basetypes.RouterOperationGroup
	case "Mount":
		return basetypes.RouterOperationMount
	case "Use":
		return basetypes.RouterOperationUse
	case "With":
		return basetypes.RouterOperationWith
	default:
		return ""
	}
}

// goRouterFactPath extracts a literal path or preserves a dynamic expression.
func goRouterFactPath(call *sitter.Node, src []byte) (string, string) {
	args := call.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() == 0 {
		return "", basetypes.RouterResolutionResolved
	}
	first := args.NamedChild(0)
	if first == nil {
		return "", basetypes.RouterResolutionResolved
	}
	value := strings.TrimSpace(first.Content(src))
	if first.Type() == "interpreted_string_literal" || first.Type() == "raw_string_literal" {
		return strings.Trim(value, "\"`"), basetypes.RouterResolutionResolved
	}
	return value, basetypes.RouterResolutionDynamic
}

// goAssignedRouterSymbol finds the assignment target receiving a router operation result.
func goAssignedRouterSymbol(call *sitter.Node, src []byte) string {
	for node, depth := call, 0; node != nil && depth < 4; node, depth = node.Parent(), depth+1 {
		if node.Type() != "short_var_declaration" && node.Type() != "assignment_statement" {
			continue
		}
		left := node.ChildByFieldName("left")
		if left == nil && node.NamedChildCount() > 0 {
			left = node.NamedChild(0)
		}
		if left != nil {
			return firstGoIdentifier(left.Content(src))
		}
	}
	return ""
}

// goRouterMountTarget extracts the mounted router or exported factory expression.
func goRouterMountTarget(call *sitter.Node, src []byte) string {
	args := call.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() < 2 {
		return ""
	}
	value := strings.TrimSpace(args.NamedChild(1).Content(src))
	return regexp.MustCompile(`[A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*`).FindString(value)
}

// firstGoIdentifier returns the first identifier contained in an expression.
func firstGoIdentifier(value string) string {
	return regexp.MustCompile(`[A-Za-z_]\w*`).FindString(value)
}

// goRouterExportFacts records functions that return a locally composed router.
func goRouterExportFacts(src []byte, result *basetypes.ExtractionResult, bodies *functions.FunctionBodyIndex) []goRouterFactEvent {
	if bodies == nil {
		return nil
	}
	var events []goRouterFactEvent
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindFunction {
			continue
		}
		entry, ok := bodies.ByID[node.ID]
		if !ok || entry.Body == nil {
			continue
		}
		match := goRouterReturnRe.FindStringSubmatch(entry.Body.Content(src))
		if len(match) != 2 {
			continue
		}
		// Resolve ownership inside the function body, where caller lookup includes the function.
		events = append(events, goRouterFactEvent{offset: entry.Body.StartByte(), fact: basetypes.RouterFact{
			FrameworkProof: "function_return", RouterSymbol: node.Name, ParentRouter: match[1],
			ScopeID: node.ID, Operation: basetypes.RouterOperationExport, Line: node.StartLine,
			Origin: basetypes.OriginASTInferredFallback, ResolutionState: basetypes.RouterResolutionCandidate,
		}})
	}
	return events
}

func routerFactOrigin(state string) string {
	if state == basetypes.RouterResolutionDynamic {
		return basetypes.OriginSpeculative
	}
	if state == basetypes.RouterResolutionCandidate {
		return basetypes.OriginASTInferredFallback
	}
	return basetypes.OriginASTResolved
}

// emitGoRouterFacts materializes router composition facts as scoped event nodes.
func (h *GoHandler) emitGoRouterFacts(events []goRouterFactEvent, callerLookup func(uint32) string, em *tsemitter.NodeEmitter) {
	seen := map[string]bool{}
	for _, event := range events {
		fact := event.fact
		ownerID, ok := graphrelations.NormalizeRouteOwnerID(em.Result, callerLookup(event.offset))
		if !ok {
			ownerID = em.FileID
		}
		fact.ScopeID = ownerID
		for index := range fact.Participants {
			fact.Participants[index].SourceFile = em.FilePath
		}
		canonical, _ := graphrelations.NormalizeRoutePath(fact.NormalizedPath)
		fact.NormalizedPath = canonical
		name := basetypes.EventKindRouterFact + ":" + fact.Operation + ":" + fact.ParentRouter + ":" + fact.RouterSymbol + ":" + canonical + ":" + fmt.Sprint(event.offset)
		id := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Ecosys: fact.Framework, Name: name, FilePath: em.FilePath, IsResolved: true})
		if seen[id] {
			continue
		}
		seen[id] = true
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{
			OwnedByCurrentModule: true,
			ID:                   id, Kind: basetypes.KindEvent, Name: name, FilePath: em.FilePath,
			Language: basetypes.LanguageGo, StartLine: fact.Line, EndLine: fact.Line,
			Meta: fact.Meta(),
		}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: fact.ScopeID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: fact.Line, Origin: basetypes.OriginASTInferred,
		}))
	}
}
