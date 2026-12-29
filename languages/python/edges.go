package python

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type pyDeferredCall struct {
	name      string
	receiver  string
	line      int
	isAttr    bool
	isDynamic bool
	mechanism basetypes.DynamicCallMechanism
	key       string
	keyNode   *sitter.Node
	expr      *sitter.Node
	src       []byte
	argCount  *basetypes.ArityRange
}

func pyCallArgCount(callNode *sitter.Node) *basetypes.ArityRange {
	if args, ok := pyLiteralArguments(callNode); ok {
		return basetypes.ArityPtr(basetypes.ExactArity(len(args)))
	}
	return arity.CountFieldArguments(callNode, "arguments")
}

func (h *PyHandler) resolveCallEdges(
	calls []pyDeferredCall, em *tsemitter.NodeEmitter,
	imports map[string]string, tenv typeEnv, bodies *functions.FunctionBodyIndex,
) {
	filePath := em.FilePath
	result := em.Result
	for _, c := range calls {
		callerID := pythonCallableBodyOwnerAt(bodies, c.expr, result)
		if callerID == "" {
			callerID = em.FileID
		}
		switch {
		case c.isDynamic:
			h.resolveDynamicCall(em, callerID, em.ScopeID(), c, filePath, result)
		case c.isAttr:
			h.resolveAttrCall(em, callerID, em.ScopeID(), c, filePath, imports, tenv, result)
		default:
			h.resolvePlainCall(em, callerID, em.ScopeID(), c, filePath, imports, result)
		}
	}
}

func (h *PyHandler) resolveDynamicCall(
	em *tsemitter.NodeEmitter, callerID, scopeID string, c pyDeferredCall, filePath string,
	result *basetypes.ExtractionResult,
) {
	if c.mechanism == basetypes.DynamicMechanismReflection {
		reflected, ok := pyReflectionCall(c, result)
		if !ok {
			h.resolveOpaqueReturnedCall(em, callerID, c)
			return
		}
		c = reflected
	}
	toNode := pyCallCandidate(scopeID, filePath, c, basetypes.KindFunction, "*", "")
	toNode.ArgCount = c.argCount
	key, keyKind := pyDynamicKey(c)
	mechanism := c.mechanism
	if mechanism == "" {
		mechanism = basetypes.DynamicMechanismDynamicProperty
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Origin: basetypes.OriginSpeculative, Meta: map[string]any{
		basetypes.MetaDynShape:    "subscript",
		basetypes.MetaDynKey:      key,
		basetypes.MetaDynReceiver: c.receiver,
	}, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved},
	})
	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: mechanism, Expression: boundedDynamicExpression(c),
		Key: key, KeyKind: keyKind, Receiver: c.receiver,
		FilePath: filePath, Line: c.line,
	})
	result.AddEdge(edge)
}

func normalizeDynamicKey(raw string) (string, basetypes.DynamicKeyKind) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", basetypes.DynamicKeyUnknown
	}
	if value, err := strconv.Unquote(trimmed); err == nil && value != "" {
		return value, basetypes.DynamicKeyLiteral
	}
	if len(trimmed) >= 2 && trimmed[0] == '\'' && trimmed[len(trimmed)-1] == '\'' {
		inner := strings.ReplaceAll(trimmed[1:len(trimmed)-1], `\'`, `'`)
		inner = strings.ReplaceAll(inner, `"`, `\"`)
		if value, err := strconv.Unquote(`"` + inner + `"`); err == nil && value != "" {
			return value, basetypes.DynamicKeyLiteral
		}
	}
	if isDynamicIdentifier(trimmed) {
		return trimmed, basetypes.DynamicKeyConstant
	}
	return trimmed, basetypes.DynamicKeyUnknown
}

func isDynamicIdentifier(value string) bool {
	if value == "" || (value[0] < 'A' || value[0] > 'Z') && (value[0] < 'a' || value[0] > 'z') && value[0] != '_' {
		return false
	}
	for i := 1; i < len(value); i++ {
		ch := value[i]
		if (ch < 'A' || ch > 'Z') && (ch < 'a' || ch > 'z') && (ch < '0' || ch > '9') && ch != '_' {
			return false
		}
	}
	return true
}

func boundedDynamicExpression(call pyDeferredCall) string {
	if call.expr == nil || len(call.src) == 0 {
		return ""
	}
	text := call.expr.Content(call.src)
	if len(text) > 512 {
		return text[:512]
	}
	return text
}

func (h *PyHandler) resolveAttrCall(
	em *tsemitter.NodeEmitter, callerID, scopeID string, c pyDeferredCall, filePath string,
	imports map[string]string, tenv typeEnv,
	result *basetypes.ExtractionResult,
) {
	if importPath, ok := lookupPyModuleImport(c.receiver, c.expr, c.src, result); ok {
		toNode := pyCallCandidate(scopeID, filePath, c, basetypes.KindFunction, c.name, importPath)
		classification, meta := pyImportCallSpec(c.receiver, importPath)
		meta = pyReturnUsageMeta(meta, c.expr, c.src)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Classification: classification, Meta: meta})
		result.AddEdge(edge)
		if c.name == "Depends" && pyFastAPIModule(importPath) {
			h.emitFastAPIDependsEdge(em, callerID, c, filePath, result)
		}
		return
	}
	toNode := pyCallCandidate(scopeID, filePath, c, basetypes.KindMethod, c.name, "")
	meta := map[string]any{}
	pyStampCallReceiverMode(meta, c, result)
	recvType, chainType := pyScopedCallTypes(c, tenv, result)
	if recvType != "" {
		basetypes.StampReceiverTypeEvidence(meta, result, recvType, basetypes.ReceiverEvidenceTyped)
	} else if recvType := pyReceiverFieldCallType(c, callerID, result); recvType != "" {
		basetypes.StampReceiverTypeEvidence(meta, result, recvType, basetypes.ReceiverEvidenceTyped)
	}
	if chainType != "" {
		meta[basetypes.MetaChainType] = chainType
	}
	meta = pyReturnUsageMeta(meta, c.expr, c.src)
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Origin: basetypes.OriginASTInferred, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})
	result.AddEdge(edge)
}

func pyReceiverFieldCallType(call pyDeferredCall, callerID string, result *basetypes.ExtractionResult) string {
	parts := strings.Split(call.receiver, ".")
	if len(parts) != 2 || (parts[0] != "self" && parts[0] != "cls") || result == nil {
		return ""
	}
	ownerType := pyCallerReceiverType(callerID, result)
	if ownerType == "" {
		return ""
	}
	classNode := pyEnclosingClass(call.expr)
	if classNode == nil {
		return ""
	}
	return pyConstructorFieldType(classNode, parts[0], parts[1], call.src)
}

func pyEnclosingClass(node *sitter.Node) *sitter.Node {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() == "class_definition" {
			return current
		}
	}
	return nil
}

func pyConstructorFieldType(classNode *sitter.Node, selfName, fieldName string, src []byte) string {
	body := classNode.ChildByFieldName("body")
	if body == nil {
		return ""
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		constructor := body.NamedChild(i)
		if constructor == nil || constructor.Type() != "function_definition" {
			continue
		}
		name := constructor.ChildByFieldName("name")
		if name == nil || name.Content(src) != "__init__" {
			continue
		}
		paramType := ""
		params := constructor.ChildByFieldName("parameters")
		for j := 0; params != nil && j < int(params.NamedChildCount()); j++ {
			param := params.NamedChild(j)
			if extractPyParamName(param, src) == fieldName {
				paramType = canonicalizePyTypeRef(extractPyParamTypeText(param, src))
			}
		}
		if paramType == "" {
			return ""
		}
		assigned := false
		walkPyTree(constructor.ChildByFieldName("body"), func(node *sitter.Node) {
			if node.Type() != "assignment" {
				return
			}
			left, right := node.ChildByFieldName("left"), node.ChildByFieldName("right")
			if left != nil && right != nil && strings.TrimSpace(left.Content(src)) == selfName+"."+fieldName &&
				strings.TrimSpace(right.Content(src)) == fieldName {
				assigned = true
			}
		})
		if assigned {
			return paramType
		}
	}
	return ""
}

func (h *PyHandler) resolvePlainCall(
	em *tsemitter.NodeEmitter, callerID, scopeID string, c pyDeferredCall, filePath string,
	imports map[string]string,
	result *basetypes.ExtractionResult,
) {
	if importPath, importedName, ok := lookupPyImport(c.name, c.expr, result); ok {
		toNode := pyCallCandidate(scopeID, filePath, c, basetypes.KindFunction, importedName, importPath)
		classification, meta := pyImportCallSpec(c.name, importPath)
		meta = pyReturnUsageMeta(meta, c.expr, c.src)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Classification: classification, Meta: meta})
		result.AddEdge(edge)
		if importedName == "Depends" && pyFastAPIModule(importPath) {
			h.emitFastAPIDependsEdge(em, callerID, c, filePath, result)
		}
		return
	}
	toNode := pyCallCandidate(scopeID, filePath, c, basetypes.KindFunction, c.name, "")
	meta := pyReturnUsageMeta(nil, c.expr, c.src)
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Origin: basetypes.OriginASTInferred, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})
	result.AddEdge(edge)
}

// pyFastAPIModule reports a module that can define FastAPI dependencies.
func pyFastAPIModule(importPath string) bool {
	return importPath == "fastapi" || strings.HasPrefix(importPath, "fastapi.")
}

// pyCallShadowsImport checks callable bindings and preceding module rebindings.
func pyCallShadowsImport(call *sitter.Node, name string, result *basetypes.ExtractionResult) bool {
	selected := pyLexicalAt(call, name, result.LexicalIndex)
	return selected.State != basetypes.LexicalBound || selected.Binding.Kind != basetypes.LexicalImport
}

// pyCallCandidate constructs a location-scoped unresolved Python call target.
func pyCallCandidate(scopeID, filePath string, call pyDeferredCall, kind basetypes.NodeKind, name, importPath string) basetypes.ToNode {
	startCol := 0
	if call.expr != nil {
		startCol = basetypes.SourceColumnFromTreeSitterColumn(call.expr.StartPoint().Column)
	}
	return basetypes.ToNode{
		NodeKind: kind, Name: name, PkgName: importPath,
		FilePath: filePath, StartLine: call.line, StartCol: startCol, ScopeID: scopeID,
		Language: basetypes.LanguagePython, ArgCount: call.argCount, IsResolved: false,
	}
}

// stampPyImportCallCandidate records the import binding evidence carried by a Python call.
func pyImportCallSpec(localName, importPath string) (basetypes.TargetClassification, map[string]any) {
	return basetypes.TargetClassification{State: basetypes.ResolutionUnresolved, Evidence: basetypes.EvidenceExplicitImport}, map[string]any{
		basetypes.MetaImportPath: importPath, basetypes.MetaImportLocalName: localName,
		basetypes.MetaBindingOrigin:  basetypes.OriginASTResolved,
		basetypes.MetaResolverReason: basetypes.ResolverReasonCrossFileOrDynamic,
	}
}

func (h *PyHandler) emitFastAPIDependsEdge(
	em *tsemitter.NodeEmitter, callerID string, c pyDeferredCall, filePath string,
	result *basetypes.ExtractionResult,
) {
	if c.expr == nil {
		return
	}
	arg := pyFirstIdentifierArg(c.expr, c.src)
	if arg == "" {
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: arg,
		Language: basetypes.LanguagePython, IsResolved: false,
	}
	toNode.ArgCount = c.argCount
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Vias: []string{basetypes.ViaFastAPIDepends}, Origin: basetypes.OriginASTInferred, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	result.AddEdge(edge)
}

func pyFirstIdentifierArg(callNode *sitter.Node, src []byte) string {
	if callNode == nil {
		return ""
	}
	argList := callNode.ChildByFieldName("arguments")
	if argList == nil {
		return ""
	}
	for i := 0; i < int(argList.NamedChildCount()); i++ {
		arg := argList.NamedChild(i)
		if arg == nil {
			continue
		}
		if arg.Type() == "keyword_argument" {
			name := arg.ChildByFieldName("name")
			if name == nil || name.Content(src) != "dependency" {
				continue
			}
			arg = arg.ChildByFieldName("value")
			if arg == nil {
				return ""
			}
		}
		if arg.Type() == "identifier" {
			return arg.Content(src)
		}
		if arg.Type() == "attribute" {
			text := arg.Content(src)
			if idx := strings.LastIndexByte(text, '.'); idx >= 0 {
				return text[idx+1:]
			}
			return text
		}
		break
	}
	return ""
}

func pyReturnUsageMeta(meta map[string]any, callNode *sitter.Node, src []byte) map[string]any {
	if callNode == nil {
		return meta
	}
	meta = pyArgumentMetadata(meta, callNode, src)
	usage := returns.ClassifyReturnUsage(callNode, src, returns.PyReturnUsageSpec)
	if usage == "" {
		return meta
	}
	if meta == nil {
		meta = make(map[string]any)
	}
	meta[basetypes.MetaReturnUsage] = usage
	return meta
}

// pyRemoveRouteRegistrationCalls removes only the outer decorator call at a proven route site.
func pyRemoveRouteRegistrationCalls(result *basetypes.ExtractionResult, syntax *basetypes.SyntaxFacts) {
	lines := make(map[int]bool)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			lines[node.StartLine] = true
		}
	}
	sites := make(map[basetypes.LexicalPosition]bool)
	for _, decorator := range syntax.Nodes("decorator") {
		call := decorator.NamedChild(0)
		if call == nil || call.Type() != "call" {
			continue
		}
		at := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}
		if lines[at.Line] {
			sites[at] = true
		}
	}
	kept := make([]*basetypes.Edge, 0, len(result.Edges))
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && sites[basetypes.LexicalPosition{Line: edge.Line, Column: edge.SourceCol}] {
			continue
		}
		kept = append(kept, edge)
	}
	if len(kept) != len(result.Edges) {
		result.ReplaceEdges(kept)
	}
}
