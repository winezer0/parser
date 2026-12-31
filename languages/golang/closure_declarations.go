package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	goClosureFactsKey     = "goClosureFacts"
	goCallableBodyField   = "body"
	goCallableParamsField = "parameters"
	goCallableResultField = "result"
)

type goClosureFact struct {
	declaration *sitter.Node
	callable    *basetypes.Node
}

type goClosureDeclarationContext struct {
	bodies           *functions.FunctionBodyIndex
	paramsByFunc     map[string]typeEnv
	paramNamesByFunc map[string]map[string]bool
	imports          map[string]string
}

// emitGoClosureDeclarations creates every literal declaration before optional extraction stages.
func (h *GoHandler) emitGoClosureDeclarations(src []byte, em *tsemitter.NodeEmitter, context goClosureDeclarationContext) []goClosureFact {
	var facts []goClosureFact
	walkGoNodes(em.Root, func(literal *sitter.Node) bool {
		if literal.Type() != operationSyntaxFunctionLiteral {
			return true
		}
		ownerID := goCallableOwner(literal, context.bodies)
		ownerName := ""
		if owner := em.Result.NodeByID(ownerID); owner != nil {
			ownerName = owner.Name
		}
		line := basetypes.SourceLineFromTreeSitterRow(literal.StartPoint().Row)
		params, result := literal.ChildByFieldName(goCallableParamsField), literal.ChildByFieldName(goCallableResultField)
		name := langnaming.MakeClosureName(line)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindClosure, Name: name, TypeName: ownerName,
			StartLine: line, EndLine: basetypes.SourceLineFromTreeSitterRow(literal.EndPoint().Row),
			StartCol: basetypes.SourceColumnFromTreeSitterColumn(literal.StartPoint().Column),
			EndCol:   basetypes.SourceColumnFromTreeSitterColumn(literal.EndPoint().Column),
			Language: basetypes.LanguageGo, ArgCount: arity.CountGoParameters(params),
			Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		node.Meta[basetypes.MetaSignature] = buildFuncSignature(name, goLiteralCapture(params, src), goLiteralCapture(result, src))
		if result != nil {
			node.Meta[basetypes.MetaReturnType] = normalizeGoTypeName(result.Content(src))
		}
		em.Result.AddNode(node)
		emitGoClosureOwnership(node, literal, ownerID, em)
		h.emitGoFunctionShape(node.ID, literal, goLiteralCapture(params, src), goLiteralCapture(result, src), src, em, line, context.imports)
		emitGoClosureLocals(node.ID, literal, src, em)
		context.paramsByFunc[node.ID] = goClosureParameterTypes(ownerID, params, src, context.paramsByFunc)
		context.paramNamesByFunc[node.ID] = extractGoParamNames(params, src)
		context.bodies.ByID[node.ID] = functions.FunctionBody{Declaration: literal, Body: literal.ChildByFieldName(goCallableBodyField), StartLine: line}
		context.bodies.Order = append(context.bodies.Order, node.ID)
		facts = append(facts, goClosureFact{declaration: literal, callable: node})
		return true
	})
	return facts
}

// goLiteralCapture adapts a literal signature field to the shared function-shape emitter.
func goLiteralCapture(node *sitter.Node, src []byte) *prequery.CapturedNode {
	if node == nil {
		return nil
	}
	return &prequery.CapturedNode{Node: node, Text: node.Content(src)}
}

// emitGoClosureOwnership distinguishes file definitions from callable membership.
func emitGoClosureOwnership(node *basetypes.Node, literal *sitter.Node, ownerID string, em *tsemitter.NodeEmitter) {
	from, to, kind := node.ID, ownerID, basetypes.EdgeMemberOf
	if ownerID == "" {
		from, to, kind = em.FileID, node.ID, basetypes.EdgeDefines
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: from, To: em.Result.EndpointIdentity(to), Kind: kind, SourceNode: literal, Origin: basetypes.OriginASTResolved}))
}

// goClosureParameterTypes preserves captured receiver types while letting literal parameters shadow them.
func goClosureParameterTypes(ownerID string, params *sitter.Node, src []byte, scopes map[string]typeEnv) typeEnv {
	result := make(typeEnv)
	for name, declaredType := range scopes[ownerID] {
		result[name] = declaredType
	}
	for name, declaredType := range extractGoParamTypes(params, src) {
		result[name] = declaredType
	}
	return result
}

// goCallableOwner selects the smallest body containing the whole operation, excluding an IIFE's own body.
func goCallableOwner(node *sitter.Node, bodies *functions.FunctionBodyIndex) string {
	if node == nil {
		return ""
	}
	return goCallableOwnerSpan(node.StartByte(), node.EndByte(), bodies)
}

// goCallableOwnerAtByte selects body operations without treating literal construction as execution.
func goCallableOwnerAtByte(offset uint32, bodies *functions.FunctionBodyIndex) string {
	return goCallableOwnerSpan(offset, offset+1, bodies)
}

// goCallableOwnerSpan resolves exact body containment for AST operations and byte-based framework facts.
func goCallableOwnerSpan(start, end uint32, bodies *functions.FunctionBodyIndex) string {
	if bodies == nil {
		return ""
	}
	owner, width := "", uint32(0)
	for _, id := range bodies.Order {
		body := bodies.ByID[id].Body
		if body == nil || start < body.StartByte() || end > body.EndByte() {
			continue
		}
		candidateWidth := body.EndByte() - body.StartByte()
		if owner == "" || candidateWidth < width {
			owner, width = id, candidateWidth
		}
	}
	return owner
}
