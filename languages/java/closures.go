package java

import (
	"sort"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type javaClosureBody struct {
	id          string
	declaration *sitter.Node
	body        *sitter.Node
	outerID     string
	captures    map[string]javaFlowBinding
}

type javaClosureRegistry struct {
	ids    map[uintptr]string
	bodies []javaClosureBody
}

// newJavaClosureRegistry stores AST identity and callable bodies for later stages.
func newJavaClosureRegistry() *javaClosureRegistry {
	return &javaClosureRegistry{ids: make(map[uintptr]string)}
}

// orderedBodies returns closure bodies in deterministic source order.
func (r *javaClosureRegistry) orderedBodies() []javaClosureBody {
	sort.Slice(r.bodies, func(i, j int) bool {
		return r.bodies[i].declaration.StartByte() < r.bodies[j].declaration.StartByte()
	})
	return r.bodies
}

// emitJavaClosureNodes traverses lambda_expression closures in function body, emits KindClosure + EdgeMemberOf
func (h *JavaHandler) emitJavaClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, registry *javaClosureRegistry) {
	result := em.Result
	if body == nil {
		return
	}
	javasyntax.Walk(body, func(n *sitter.Node) bool {
		if javasyntax.IsFunctionDeclaration(n) {
			return false
		}
		if n.Type() != "lambda_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		closureName := langnaming.MakeClosureName(startLine)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindClosure, Name: closureName, TypeName: basetypes.ShortModuleName(ownerID),
			StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
			EndLine: int(n.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(n.EndPoint().Column),
			Language: basetypes.LanguageJava, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		context := javaLambdaTypeContext(n, src, em.Result)
		if context.Target != nil {
			stampJavaTypeContext(node.Meta, basetypes.MetaJavaLambdaContext, context)
		}
		closureID := node.ID
		result.AddNode(node)
		h.emitJavaClosureParams(closureID, n, src, em)
		registry.ids[n.Id()] = closureID
		lambdaBody := n.ChildByFieldName("body")
		if lambdaBody != nil {
			registry.bodies = append(registry.bodies, javaClosureBody{id: closureID, declaration: n, body: lambdaBody, outerID: ownerID})
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: closureID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		h.emitJavaClosureNodes(closureID, lambdaBody, src, em, registry)
		return false
	})
}

// javaCallableParameterDeclarations returns method and lambda parameters in source order.
func javaCallableParameterDeclarations(declaration *sitter.Node) []*sitter.Node {
	if declaration == nil {
		return nil
	}
	params := javasyntax.FormalParameters(declaration)
	if params == nil {
		return nil
	}
	var declarations []*sitter.Node
	javasyntax.Walk(params, func(node *sitter.Node) bool {
		switch node.Type() {
		case "formal_parameter", "spread_parameter", "identifier":
			declarations = append(declarations, node)
			return false
		default:
			return true
		}
	})
	return declarations
}

// emitJavaClosureParams materializes lambda parameters before candidate selection.
func (h *JavaHandler) emitJavaClosureParams(ownerID string, declaration *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	for index, param := range javaCallableParameterDeclarations(declaration) {
		name := javasyntax.ParameterName(param, src)
		if name == "" || name == "_" {
			continue
		}
		meta := map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(index)}
		if typeName := javaParamTypeName(param, src); typeName != "" {
			meta[basetypes.MetaType] = typeName
		}
		line := int(param.StartPoint().Row) + 1
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindParam, Name: name, StartLine: line,
			StartCol: basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column),
			EndLine:  int(param.EndPoint().Row) + 1,
			EndCol:   basetypes.SourceColumnFromTreeSitterColumn(param.EndPoint().Column),
			Language: basetypes.LanguageJava, Meta: meta,
		})
		em.Result.AddNode(node)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeParamOf, SourceNode: param, Origin: basetypes.OriginASTResolved,
		}))
	}
}

type javaResolvedBinding struct {
	javaFlowBinding
	ownerID string
	local   *javaLocalBindingSpec
}

type javaClosureBindingResolver struct {
	src      []byte
	em       *tsemitter.NodeEmitter
	methods  map[uintptr]string
	closures map[uintptr]string
}

// emitJavaClosureCaptures resolves only lexical references used by each lambda body.
func (h *JavaHandler) emitJavaClosureCaptures(hc *javaHandlerContext, src []byte, em *tsemitter.NodeEmitter) {
	resolver := &javaClosureBindingResolver{
		src: src, em: em, methods: javaMethodASTOwners(em.Root, em.Result),
		closures: hc.closureIDs,
	}
	for index := range hc.closureBodies {
		closure := &hc.closureBodies[index]
		closure.captures = make(map[string]javaFlowBinding)
		seen := make(map[string]bool)
		javasyntax.Walk(closure.body, func(node *sitter.Node) bool {
			if javasyntax.IsFunctionDeclaration(node) || node.Type() == "lambda_expression" {
				return false
			}
			name := javaClosureReferenceName(node, src)
			if name == "" {
				return true
			}
			binding := resolver.binding(node, name)
			if binding.ownerID == "" || binding.ownerID == closure.id || seen[binding.id] {
				return true
			}
			if binding.local != nil {
				javaEmitLocalNode(em, *binding.local)
			}
			seen[binding.id] = true
			closure.captures[name] = binding.javaFlowBinding
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: closure.id, To: basetypes.ToNode{ID: binding.id, IsResolved: true},
				Kind: basetypes.EdgeCaptures, SourceNode: node, Origin: basetypes.OriginASTResolved,
			}))
			return true
		})
	}
}

// javaClosureReferenceName excludes declaration, method, and selector names.
func javaClosureReferenceName(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "identifier" {
		return ""
	}
	parent := node.Parent()
	if parent == nil {
		return ""
	}
	switch parent.Type() {
	case "variable_declarator", "formal_parameter", "catch_formal_parameter", "resource", "method_invocation", "class_declaration":
		if name := parent.ChildByFieldName("name"); name != nil && name.Equal(node) {
			return ""
		}
	case "field_access":
		if field := parent.ChildByFieldName("field"); field != nil && field.Equal(node) {
			return ""
		}
	}
	return node.Content(src)
}

// binding maps only the exact declaration chosen by the shared lexical query.
func (r *javaClosureBindingResolver) binding(reference *sitter.Node, name string) javaResolvedBinding {
	selected := javaLexicalLookup(r.em.Result, reference, name, basetypes.LexicalNamespaceValue)
	if selected.State != basetypes.LexicalBound {
		return javaResolvedBinding{}
	}
	if selected.Binding.Kind != basetypes.LexicalVariable && selected.Binding.Kind != basetypes.LexicalParameter {
		return javaResolvedBinding{}
	}
	return javaSelectedBinding(r.em, reference, selected.Binding)
}
