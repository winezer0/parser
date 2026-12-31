package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoFunctionShape emit function signature structured edge
func (h *GoHandler) emitGoFunctionShape(ownerID string, declNode *sitter.Node, paramsCap, resultCap *prequery.CapturedNode, src []byte, em *tsemitter.NodeEmitter, line int, imports map[string]string) {
	h.emitGoReceiverParameter(ownerID, declNode, src, em)
	if paramsCap != nil && paramsCap.Node != nil {
		h.emitGoParamNodes(ownerID, paramsCap.Node, src, em, line, imports)
	}
	h.emitGoReturnEdges(ownerID, resultCap, src, em, line, imports)
	h.emitGoGenericParamNodes(ownerID, declNode, src, em, line)
}

// emitGoParamNodes emit parameter nodes
func (h *GoHandler) emitGoParamNodes(ownerID string, paramList *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int, imports map[string]string) {
	if paramList == nil {
		return
	}
	ctx := &goParamEmitCtx{ownerID: ownerID, src: src, em: em, ownerLine: line, imports: imports}
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		decl := paramList.NamedChild(i)
		if decl == nil {
			continue
		}
		if t := decl.Type(); t != "parameter_declaration" && t != "variadic_parameter_declaration" {
			continue
		}
		h.emitSingleParam(ctx, decl)
	}
}

type goParamEmitCtx struct {
	ownerID   string
	src       []byte
	em        *tsemitter.NodeEmitter
	ownerLine int
	nextPos   int
	imports   map[string]string
	receiver  bool
}

// emitSingleParam emits a single parameter node
func (h *GoHandler) emitSingleParam(ctx *goParamEmitCtx, decl *sitter.Node) {
	typeNode := decl.ChildByFieldName("type")
	for j := 0; j < int(decl.NamedChildCount()); j++ {
		c := decl.NamedChild(j)
		if c == nil || c == typeNode {
			continue
		}
		if c.Type() != "identifier" {
			continue
		}
		name := c.Content(ctx.src)
		if name == "" {
			continue
		}
		position := ctx.nextPos
		ctx.nextPos++
		if name == "_" {
			continue
		}
		line := int(c.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(c.StartPoint().Column)
		meta := map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(position)}
		if ctx.receiver {
			meta[basetypes.MetaPosition] = 0
			meta[basetypes.MetaParameterKind] = basetypes.ParameterReceiver
		}
		if decl.Type() == operationSyntaxVariadicParameter {
			meta[basetypes.MetaVariadic] = true
		}
		if typeNode != nil {
			if declaredType := strings.TrimSpace(typeNode.Content(ctx.src)); declaredType != "" {
				meta[basetypes.MetaDeclaredType] = declaredType
			}
		}
		node := ctx.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindParam, Name: name,
			FilePath: ctx.em.FilePath, StartLine: line, StartCol: col,
			EndLine: line, EndCol: basetypes.SourceColumnFromTreeSitterColumn(c.EndPoint().Column),
			Language: basetypes.LanguageGo, Meta: meta,
		})
		ctx.em.Result.AddNode(node)
		ctx.em.Result.AddEdge(ctx.em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: ctx.em.Result.EndpointIdentity(ctx.ownerID), Kind: basetypes.EdgeParamOf,
			SourceFile: ctx.em.FilePath, Line: ctx.ownerLine,
		}))
		h.emitParamTypeEdge(node.ID, typeNode, ctx.src, ctx.em, line, ctx.imports)
	}
}

// emitParamTypeEdge binds a parameter to its named type and keeps pointer syntax as metadata.
func (h *GoHandler) emitParamTypeEdge(paramID string, typeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int, imports map[string]string) {
	h.emitGoDeclaredTypeEdge(paramID, basetypes.EdgeTypedAs, typeNode, goDeclaredTypeContext{
		src: src, imports: imports, filePath: em.FilePath, em: em,
	}, line, nil)
}

// goNamedParamType unwraps pointer syntax and returns a named parameter type.
func goNamedParamType(typeNode *sitter.Node) (*sitter.Node, int) {
	pointerDepth := 0
	container := false
	for typeNode != nil {
		if typeNode.Type() != "pointer_type" && typeNode.Type() != "slice_type" && typeNode.Type() != "array_type" && typeNode.Type() != "channel_type" {
			break
		}
		if typeNode.NamedChildCount() == 0 {
			return nil, pointerDepth
		}
		if typeNode.Type() == "pointer_type" {
			pointerDepth++
		} else {
			container = true
		}
		typeNode = typeNode.NamedChild(int(typeNode.NamedChildCount()) - 1)
	}
	if typeNode == nil {
		return nil, pointerDepth
	}
	switch typeNode.Type() {
	case "qualified_type":
		return typeNode, pointerDepth
	case "type_identifier", "generic_type":
		if !container {
			return typeNode, pointerDepth
		}
		return nil, pointerDepth
	default:
		return nil, pointerDepth
	}
}

func paramTypeLookupFile(alias, filePath string) string {
	if alias != "" {
		return ""
	}
	return filePath
}

func (h *GoHandler) emitGoReturnEdges(ownerID string, resultCap *prequery.CapturedNode, src []byte, em *tsemitter.NodeEmitter, line int, imports map[string]string) {
	if resultCap == nil || resultCap.Node == nil {
		return
	}
	ctx := goDeclaredTypeContext{src: src, imports: imports, filePath: em.FilePath, em: em}
	for _, slot := range goReturnTypeSlots(resultCap.Node) {
		position := slot.position
		h.emitGoDeclaredTypeEdge(ownerID, basetypes.EdgeReturns, slot.typeNode, ctx, line, &position)
	}
}

type goReturnTypeSlot struct {
	typeNode *sitter.Node
	position int
}

func goReturnTypeSlots(resultNode *sitter.Node) []goReturnTypeSlot {
	if resultNode == nil {
		return nil
	}
	if resultNode.Type() != "parameter_list" {
		return []goReturnTypeSlot{{typeNode: resultNode}}
	}
	slots := make([]goReturnTypeSlot, 0, resultNode.NamedChildCount())
	for i := 0; i < int(resultNode.NamedChildCount()); i++ {
		declaration := resultNode.NamedChild(i)
		if declaration == nil {
			continue
		}
		typeNode := declaration.ChildByFieldName("type")
		if typeNode == nil {
			typeNode = declaration
		}
		count := goReturnDeclarationArity(declaration, typeNode)
		for j := 0; j < count; j++ {
			slots = append(slots, goReturnTypeSlot{typeNode: typeNode, position: len(slots)})
		}
	}
	return slots
}

func goReturnDeclarationArity(declaration, typeNode *sitter.Node) int {
	if declaration == typeNode {
		return 1
	}
	count := 0
	for i := 0; i < int(declaration.NamedChildCount()); i++ {
		child := declaration.NamedChild(i)
		if child != nil && child != typeNode && child.Type() == "identifier" {
			count++
		}
	}
	if count == 0 {
		return 1
	}
	return count
}

func splitGoQualifiedType(raw string) (string, string) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "*")
	s = strings.TrimPrefix(s, "[]")
	if idx := strings.IndexByte(s, '['); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}
