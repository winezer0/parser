package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	goValueSelectorCapture = "valuesel.expr"
	goValueSelectorPrefix  = "valuesel"
)

type goQueryWalkCtx struct {
	src              []byte
	em               *tsemitter.NodeEmitter
	seenTypeName     map[string]bool
	paramsByFunc     map[string]typeEnv
	paramNamesByFunc map[string]map[string]bool
	packageTypes     map[string]*basetypes.Node
	imports          map[string]string
	tenv             typeEnv
	wfAlias          string
	state            *goQueryState
}

func (h *GoHandler) handleGoQueryMatch(m prequery.QueryResult, ctx *goQueryWalkCtx) {
	if h.handleGoDeclMatch(m, ctx) {
		return
	}
	if h.handleGoCallMatch(m, ctx) {
		return
	}
	if h.handleGoVarMatch(m, ctx) {
		return
	}
	if handleGoTypeRefMatch(m, ctx.state) {
		return
	}
	if handleGoArgReturnValueMatch(m, ctx.state) {
		return
	}
	if handleGoWriteMatch(m, ctx.state) {
		return
	}
	handleGoFieldValueMatch(m, ctx.state)
}

func (h *GoHandler) handleGoDeclMatch(m prequery.QueryResult, ctx *goQueryWalkCtx) bool {
	switch {
	case m.Captures["pkg.name"] != nil:
		// Package name is not emitted as a graph node
	case m.Captures["func.def"] != nil:
		h.emitFunction(m, ctx.em, ctx.src, ctx.paramsByFunc, ctx.paramNamesByFunc, ctx.imports)
	case m.Captures["method.def"] != nil:
		h.emitMethod(m, ctx.em, ctx.src, ctx.paramsByFunc, ctx.paramNamesByFunc, ctx.imports)
	case m.Captures["typedef.def"] != nil:
		node := h.emitTypeDecl(m, ctx.em, ctx.src, ctx.seenTypeName, ctx.imports)
		if parent := m.Captures["typedef.def"].Node.Parent(); node != nil && parent != nil && parent.Type() == "source_file" {
			if ctx.packageTypes == nil {
				ctx.packageTypes = make(map[string]*basetypes.Node)
			}
			ctx.packageTypes[node.Name] = node
		}
	case m.Captures["alias.def"] != nil:
		h.emitTypeAlias(m, ctx.em, ctx.src, ctx.seenTypeName)
	case m.Captures["import.spec"] != nil:
		h.emitImport(m, ctx.em, ctx.imports)
	default:
		return false
	}
	return true
}

func (h *GoHandler) handleGoCallMatch(m prequery.QueryResult, ctx *goQueryWalkCtx) bool {
	switch {
	case m.Captures["call.expr"] != nil:
		h.emitGoPlainCall(m, ctx.em.FilePath, ctx.src, ctx.state)
	case m.Captures["callm.expr"] != nil:
		h.emitGoSelectorCall(m, ctx.em.FilePath, ctx.src, ctx.imports, ctx.wfAlias, ctx.tenv, ctx.state)
	case m.Captures["callwrap.expr"] != nil:
		h.handleGoWrappedCall(m, ctx)
	default:
		return false
	}
	return true
}

// handleGoWrappedCall adapts transparent callable wrappers to the existing call emitters.
func (h *GoHandler) handleGoWrappedCall(m prequery.QueryResult, ctx *goQueryWalkCtx) {
	expr := m.Captures["callwrap.expr"]
	fn := goCallableBase(expr.Node.ChildByFieldName("function"))
	if fn == nil {
		return
	}
	capture := func(node *sitter.Node) *prequery.CapturedNode {
		return &prequery.CapturedNode{Node: node, Text: node.Content(ctx.src)}
	}
	switch fn.Type() {
	case operationSyntaxFunctionLiteral:
		ctx.state.calls = append(ctx.state.calls, goDeferredCall{callNode: expr.Node, line: basetypes.SourceLineFromTreeSitterRow(expr.Node.StartPoint().Row), spawn: isGoroutineSpawn(expr.Node)})
	case "identifier", "type_identifier":
		h.emitGoPlainCall(prequery.QueryResult{Captures: map[string]*prequery.CapturedNode{"call.expr": expr, "call.name": capture(fn)}}, ctx.em.FilePath, ctx.src, ctx.state)
	case "selector_expression", "qualified_type":
		receiver, method := fn.ChildByFieldName("operand"), fn.ChildByFieldName("field")
		if fn.Type() == "qualified_type" {
			receiver, method = fn.ChildByFieldName("package"), fn.ChildByFieldName("name")
		}
		if receiver == nil || method == nil {
			return
		}
		h.emitGoSelectorCall(prequery.QueryResult{Captures: map[string]*prequery.CapturedNode{"callm.expr": expr, "callm.receiver": capture(receiver), "callm.method": capture(method)}}, ctx.em.FilePath, ctx.src, ctx.imports, ctx.wfAlias, ctx.tenv, ctx.state)
	}
}

func (h *GoHandler) handleGoVarMatch(m prequery.QueryResult, ctx *goQueryWalkCtx) bool {
	switch {
	case m.Captures["var.def"] != nil:
		h.emitVar(m, ctx.em, ctx.tenv, ctx.src, ctx.imports)
	case m.Captures["const.def"] != nil:
		h.emitConst(m, ctx.em, ctx.src)
	case m.Captures["svar.def"] != nil:
		h.recordShortVarType(m, ctx.src, ctx.tenv, ctx.imports, ctx.state)
		h.recordGoGRPCStubVar(m, ctx.src, ctx.state.grpcStubVars)
	default:
		return false
	}
	return true
}

func handleGoTypeRefMatch(m prequery.QueryResult, state *goQueryState) bool {
	switch {
	case m.Captures["comp.expr"] != nil:
		state.instantiates = append(state.instantiates, goTypeRef(m, "comp", "expr", "type", basetypes.EdgeInstantiates))
	case m.Captures["compq.expr"] != nil:
		state.instantiates = append(state.instantiates, goQualifiedTypeRef(m, "compq", "expr", "type", basetypes.EdgeInstantiates))
	case m.Captures["ftype.decl"] != nil:
		if fieldDecl := m.Captures["ftype.decl"]; fieldDecl != nil && goFieldDeclarationHasName(fieldDecl.Node) {
			return true
		}
		state.typeRefs = append(state.typeRefs, goTypeRef(m, "ftype", "decl", "name", basetypes.EdgeReferences))
	case m.Captures["ctype.decl"] != nil:
		return true
	case m.Captures["vtype.decl"] != nil:
		return true
	case m.Captures["ptype.decl"] != nil:
		return true
	case m.Captures["assert.decl"] != nil:
		state.typeRefs = append(state.typeRefs, goTypeRef(m, "assert", "decl", "name", basetypes.EdgeReferences))
	case m.Captures["assertq.decl"] != nil:
		state.typeRefs = append(state.typeRefs, goQualifiedTypeRef(m, "assertq", "decl", "name", basetypes.EdgeReferences))
	default:
		return false
	}
	return true
}

func goFieldDeclarationHasName(node interface {
	NamedChildCount() uint32
	NamedChild(int) *sitter.Node
}) bool {
	if node == nil {
		return false
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == "field_identifier" {
			return true
		}
	}
	return false
}

func goTypeRef(m prequery.QueryResult, prefix, capture, nameCap string, kind basetypes.EdgeKind) goDeferredTypeRef {
	name := m.Captures[prefix+"."+nameCap]
	return goDeferredTypeRef{
		typeName: name.Text,
		line:     basetypes.SourceLineFromZeroBased(name.StartLine),
		kind:     kind,
		node:     name.Node,
	}
}

func goQualifiedTypeRef(m prequery.QueryResult, prefix, capture, nameCap string, kind basetypes.EdgeKind) goDeferredTypeRef {
	ref := goTypeRef(m, prefix, capture, nameCap, kind)
	ref.pkg = m.Captures[prefix+".pkg"].Text
	return ref
}

func handleGoArgReturnValueMatch(m prequery.QueryResult, state *goQueryState) bool {
	switch {
	case m.Captures[goValueSelectorCapture] != nil:
		if goSelectorIsRead(m.Captures[goValueSelectorCapture].Node) {
			state.valueSels = append(state.valueSels, goValueSelFromCapture(m, goValueSelectorPrefix, "receiver", "field", basetypes.EdgeReads))
		}
	case m.Captures["identarg.list"] != nil:
		state.valueIdents = append(state.valueIdents, goValueIdent(m, "identarg"))
	case m.Captures["retident.list"] != nil:
		state.valueIdents = append(state.valueIdents, goValueIdent(m, "retident"))
	default:
		return false
	}
	return true
}

func handleGoFieldValueMatch(m prequery.QueryResult, state *goQueryState) bool {
	switch {
	case m.Captures["fieldval.elem"] != nil:
		state.valueIdents = append(state.valueIdents, goValueIdentFromCapture(m, "fieldval", "elem", "value"))
	case m.Captures["fieldstr.elem"] != nil:
		// string literal field value does not generate edges
		return false
	}
	return true
}

// goValueSelFromCapture retains the selector AST anchor for ownership and source coordinates.
func goValueSelFromCapture(m prequery.QueryResult, prefix, receiverCap, fieldCap string, kind basetypes.EdgeKind) goDeferredValueSel {
	receiver := m.Captures[prefix+"."+receiverCap]
	selector := receiver.Node
	if selector != nil && selector.Parent() != nil && selector.Parent().Type() == operationSyntaxSelectorExpression {
		selector = selector.Parent()
	}
	return goDeferredValueSel{
		field:    m.Captures[prefix+"."+fieldCap].Text,
		receiver: receiver.Text,
		line:     basetypes.SourceLineFromZeroBased(receiver.StartLine),
		col:      receiver.StartCol,
		kind:     kind,
		node:     selector,
	}
}

func goValueIdent(m prequery.QueryResult, prefix string) goDeferredValueIdent {
	return goValueIdentFromCapture(m, prefix, "list", "name")
}

func goValueIdentFromCapture(m prequery.QueryResult, prefix, lineCap, nameCap string) goDeferredValueIdent {
	name := m.Captures[prefix+"."+nameCap]
	return goDeferredValueIdent{
		name: name.Text,
		line: basetypes.SourceLineFromZeroBased(name.StartLine),
		node: name.Node,
	}
}

func handleGoWriteMatch(m prequery.QueryResult, state *goQueryState) bool {
	switch {
	case m.Captures["assign.def"] != nil:
		selection := goValueSelFromCapture(m, "assign", "receiver", "field", basetypes.EdgeWrites)
		state.writes = append(state.writes, selection)
		if operator := m.Captures["assign.def"].Node.ChildByFieldName("operator"); operator != nil && operator.Type() != "=" {
			selection.kind = basetypes.EdgeReads
			state.valueSels = append(state.valueSels, selection)
		}
	case m.Captures["incsel.def"] != nil:
		selection := goValueSelFromCapture(m, "incsel", "receiver", "field", basetypes.EdgeWrites)
		state.writes = append(state.writes, selection)
		selection.kind = basetypes.EdgeReads
		state.valueSels = append(state.valueSels, selection)
	case m.Captures["decsel.def"] != nil:
		selection := goValueSelFromCapture(m, "decsel", "receiver", "field", basetypes.EdgeWrites)
		state.writes = append(state.writes, selection)
		selection.kind = basetypes.EdgeReads
		state.valueSels = append(state.valueSels, selection)
	default:
		return false
	}
	return true
}
