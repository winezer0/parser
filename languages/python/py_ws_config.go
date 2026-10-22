package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var pyWSRe = regexp.MustCompile(`(?:websocket|WebSocket|ws_connect|websocket_connect)\s*\(\s*['"]([^'"]+)['"]`)
var pyFastAPIWebSocketRe = regexp.MustCompile(`(?ms)@([A-Za-z_]\w*)\.websocket\s*\(\s*['"]([^'"]+)['"]\s*\)\s*(?:async\s+)?def\s+([A-Za-z_]\w*)`)
var pyFastAPIWebSocketDecoratorRe = regexp.MustCompile(`@[A-Za-z_]\w*\.websocket\s*\(`)
var pyDjangoChannelsListRe = regexp.MustCompile(`(?ms)^\s*websocket_urlpatterns\s*=\s*\[(.*?)\]`)
var pyDjangoChannelsRouteRe = regexp.MustCompile(`(?m)(?:path|re_path)\s*\(\s*[rR]?["']([^"']+)["']\s*,\s*([^,\n]+)`)
var pyQualifiedCallableRe = regexp.MustCompile(`^[A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*`)

func (h *PyHandler) ProcessWebSocket(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	functionBodies := h.pyFunctionBodies(em, ctx)
	callNodes := make(map[uint32]*sitter.Node)
	walkPyTree(em.Root, func(node *sitter.Node) {
		if node.Type() == "call" {
			callNodes[node.StartByte()] = node
		}
	})
	h.emitPyDjangoChannelsWebSockets(src, em, functionBodies, callNodes)
	text := string(src)
	seen := make(map[string]struct{})
	for _, match := range pyFastAPIWebSocketRe.FindAllStringSubmatchIndex(text, -1) {
		if len(match) != 8 {
			continue
		}
		path := text[match[4]:match[5]]
		handler := text[match[6]:match[7]]
		line := srcutils.LineAt(src, match[0])
		decoratorCall := callNodes[uint32(match[0]+1)]
		callerID := pythonCallableBodyOwnerAt(functionBodies, decoratorCall, em.Result)
		if callerID == "" {
			callerID = em.FileID
		}
		contractID := graphrelations.BuildContractID("ws", "", path)
		startCol := basetypes.SourceColumnFromTreeSitterColumn(uint32(srcutils.ColumnAt(src, match[0])))
		wsNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindEvent, Name: path, FilePath: em.FilePath,
			Language: basetypes.LanguagePython, StartLine: line, StartCol: startCol, EndLine: line, Meta: map[string]any{
				basetypes.MetaEventKind: basetypes.EventKindWebSocket, basetypes.MetaPath: path,
				basetypes.MetaContractID: contractID, basetypes.MetaFramework: basetypes.FrameworkFastAPI,
				basetypes.MetaRouteHandlers: []string{handler}, basetypes.MetaRouterSymbol: matchString(text, match, 1),
				basetypes.MetaRouterFrameworkProof:  "fastapi_websocket_decorator",
				basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
			}})
		if _, ok := seen[wsNode.ID]; ok {
			continue
		}
		seen[wsNode.ID] = struct{}{}
		em.Result.AddNode(wsNode)
		edgeKind := basetypes.EdgeEmits
		if callerID == em.FileID {
			edgeKind = basetypes.EdgeDefines
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNodeFromID(wsNode.ID), Kind: edgeKind,
			SourceFile: em.FilePath, Line: line, SourceCol: startCol, SourceNode: decoratorCall, Origin: basetypes.OriginASTResolved}))
	}
	for _, match := range pyWSRe.FindAllStringSubmatchIndex(text, -1) {
		if len(match) != 4 {
			continue
		}
		if pyFastAPIWebSocketDecoratorRe.MatchString(linePrefix(text, match[0])) {
			continue
		}
		path := text[match[2]:match[3]]
		line := srcutils.LineAt(src, match[0])
		callNode := callNodes[uint32(match[0])]
		if callNode == nil {
			continue
		}
		callerID := pythonCallableBodyOwnerAt(functionBodies, callNode, em.Result)
		if callerID == "" {
			continue
		}
		contractID := graphrelations.BuildContractID("ws", "", path)
		// A generic call may connect to a remote endpoint; it proves no ownership.
		wsNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindEvent, Name: path, FilePath: em.FilePath,
			Language: basetypes.LanguagePython, StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(callNode.StartPoint().Column), EndLine: line,
			QualName: "route::ws", Meta: map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindWebSocket,
				basetypes.MetaPath:       path,
				basetypes.MetaContractID: contractID,
			},
		})
		if _, ok := seen[wsNode.ID]; ok {
			continue
		}
		seen[wsNode.ID] = struct{}{}
		em.Result.AddNode(wsNode)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNodeFromID(wsNode.ID), Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: line, SourceNode: callNode, Origin: basetypes.OriginASTInferred}))
	}
}

// emitPyDjangoChannelsWebSockets extracts Django Channels websocket_urlpatterns entries.
func (h *PyHandler) emitPyDjangoChannelsWebSockets(src []byte, em *tsemitter.NodeEmitter, functionBodies *functions.FunctionBodyIndex, callNodes map[uint32]*sitter.Node) {
	text := string(src)
	if !strings.Contains(text, "websocket_urlpatterns") || (!strings.Contains(text, "channels") && !strings.Contains(text, "URLRouter")) {
		return
	}
	seen := make(map[string]struct{})
	for _, listMatch := range pyDjangoChannelsListRe.FindAllStringSubmatchIndex(text, -1) {
		bodyStart, bodyEnd := listMatch[2], listMatch[3]
		body := text[bodyStart:bodyEnd]
		for _, routeMatch := range pyDjangoChannelsRouteRe.FindAllStringSubmatchIndex(body, -1) {
			path := body[routeMatch[2]:routeMatch[3]]
			handler := pyChannelsHandlerName(body[routeMatch[4]:routeMatch[5]])
			if path == "" || handler == "" {
				continue
			}
			offset := bodyStart + routeMatch[0]
			line := srcutils.LineAt(src, offset)
			callNode := callNodes[uint32(offset)]
			contractID := graphrelations.BuildContractID("ws", "", path)
			if _, exists := seen[contractID]; exists {
				continue
			}
			seen[contractID] = struct{}{}
			meta := map[string]any{
				basetypes.MetaEventKind:             basetypes.EventKindWebSocket,
				basetypes.MetaPath:                  path,
				basetypes.MetaContractID:            contractID,
				basetypes.MetaFramework:             basetypes.FrameworkDjango,
				basetypes.MetaRouteHandlers:         []string{handler},
				basetypes.MetaRouterSymbol:          "websocket_urlpatterns",
				basetypes.MetaRouterFrameworkProof:  "django_channels_websocket_urlpatterns",
				basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
			}
			startCol := basetypes.SourceColumnFromTreeSitterColumn(uint32(srcutils.ColumnAt(src, offset)))
			wsNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindEvent, Name: path, FilePath: em.FilePath,
				Language: basetypes.LanguagePython, StartLine: line, StartCol: startCol, EndLine: line, Meta: meta})
			em.Result.AddNode(wsNode)
			callerID := pythonCallableBodyOwnerAt(functionBodies, callNode, em.Result)
			if callerID == "" {
				callerID = em.FileID
			}
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNodeFromID(wsNode.ID), Kind: basetypes.EdgeDefines,
				SourceFile: em.FilePath, Line: line, SourceCol: startCol, SourceNode: callNode, Origin: basetypes.OriginASTInferred}))
		}
	}
}

func findPythonCallAtByte(root *sitter.Node, offset uint32) *sitter.Node {
	var match *sitter.Node
	walkPyTree(root, func(node *sitter.Node) {
		if node.Type() == "call" && node.StartByte() == offset {
			match = node
		}
	})
	return match
}

func pythonCallableBodyOwnerAt(functionBodies *functions.FunctionBodyIndex, node *sitter.Node, result *basetypes.ExtractionResult) string {
	if node == nil {
		return ""
	}
	if closureID := pyLambdaBodyOwner(node, result); closureID != "" {
		return closureID
	}
	offset := node.StartByte()
	ownerID := ""
	ownerWidth := ^uint32(0)
	if functionBodies == nil {
		return ownerID
	}
	for _, candidateID := range functionBodies.Order {
		body := functionBodies.ByID[candidateID].Body
		if body == nil || offset < body.StartByte() || offset >= body.EndByte() {
			continue
		}
		width := body.EndByte() - body.StartByte()
		if width < ownerWidth {
			ownerID, ownerWidth = candidateID, width
		}
	}
	return ownerID
}

func pyChannelsHandlerName(expression string) string {
	match := pyQualifiedCallableRe.FindString(strings.TrimSpace(expression))
	if len(match) == 0 {
		return ""
	}
	return match
}

func linePrefix(source string, offset int) string {
	if offset < 0 || offset > len(source) {
		return ""
	}
	start := strings.LastIndexByte(source[:offset], '\n') + 1
	return source[start:offset]
}

func matchString(source string, indexes []int, group int) string {
	if group < 0 || 2*group+1 >= len(indexes) {
		return ""
	}
	return source[indexes[2*group]:indexes[2*group+1]]
}

func (h *PyHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	functionBodies := h.pyFunctionBodies(em, ctx)
	var imports map[string]string
	if hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey); ok {
		imports = hc.imports
	}
	seen := make(map[string]struct{})
	walkPyTree(em.Root, func(node *sitter.Node) {
		key := pyConfigKeyLiteral(node, src, imports)
		if key == "" {
			return
		}
		access := node.ChildByFieldName("function")
		if node.Type() == "subscript" {
			access = node.ChildByFieldName("value")
		}
		if access != nil && pyCallShadowsImport(node, strings.SplitN(access.Content(src), ".", 2)[0], src, em.Result.ImportBindingFacts) {
			return
		}
		line := int(node.StartPoint().Row) + 1
		callerID := pythonCallableBodyOwnerAt(functionBodies, node, em.Result)
		if callerID == "" {
			return
		}
		contractID := graphrelations.BuildContractID("env", "read", key)
		configNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindConfigKey, Name: key, FilePath: em.FilePath,
			Language: basetypes.LanguagePython, StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaSource:     "env",
				basetypes.MetaKey:        key,
				basetypes.MetaContractID: contractID,
			},
		})
		if _, ok := seen[configNode.ID]; ok {
			return
		}
		seen[configNode.ID] = struct{}{}
		em.Result.AddNode(configNode)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNodeFromID(configNode.ID), Kind: basetypes.EdgeReadsConfig,
			SourceFile: em.FilePath, Line: line, SourceNode: node, Origin: basetypes.OriginASTInferred}))
	})
}

// pyConfigKeyLiteral returns a statically known key from an os environment read.
func pyConfigKeyLiteral(node *sitter.Node, src []byte, imports map[string]string) string {
	if node == nil {
		return ""
	}
	if node.Type() == "call" {
		fn := node.ChildByFieldName("function")
		if fn == nil || strings.HasSuffix(fn.Content(src), ".environ") || !pyIsOSConfigAccess(fn.Content(src), imports) {
			return ""
		}
		args := node.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() == 0 {
			return ""
		}
		return pyStringLiteralContent(args.NamedChild(0), src)
	}
	if node.Type() != "subscript" {
		return ""
	}
	value := node.ChildByFieldName("value")
	if value == nil || !strings.HasSuffix(value.Content(src), ".environ") || !pyIsOSConfigAccess(value.Content(src), imports) {
		return ""
	}
	index := node.ChildByFieldName("subscript")
	return pyStringLiteralContent(index, src)
}

// pyIsOSConfigAccess recognizes direct and module-aliased os environment reads.
func pyIsOSConfigAccess(name string, imports map[string]string) bool {
	parts := strings.SplitN(name, ".", 2)
	if len(parts) != 2 || (parts[1] != "getenv" && parts[1] != "environ.get" && parts[1] != "environ") {
		return false
	}
	return parts[0] == "os" || imports[parts[0]] == "os"
}
