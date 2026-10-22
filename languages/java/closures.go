package java

import (
	"sort"

	"github.com/winezer0/parser/basetypes"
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

// walkJavaNodes traverses AST nodes, does not enter children when fn returns false
func walkJavaNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkJavaNodes(node.NamedChild(i), fn)
	}
}

// emitJavaClosureNodes traverses lambda_expression closures in function body, emits KindClosure + EdgeMemberOf
func (h *JavaHandler) emitJavaClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, registry *javaClosureRegistry) {
	result := em.Result
	if body == nil {
		return
	}
	walkJavaNodes(body, func(n *sitter.Node) bool {
		if isJavaFunctionDeclaration(n) {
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
	params := javaFormalParameters(declaration)
	if params == nil {
		return nil
	}
	var declarations []*sitter.Node
	walkJavaNodes(params, func(node *sitter.Node) bool {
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
		name := javaParamName(param, src)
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
	src          []byte
	em           *tsemitter.NodeEmitter
	methods      map[uintptr]string
	closures     map[uintptr]string
	declarations map[uintptr][]*sitter.Node
}

// emitJavaClosureCaptures resolves only lexical references used by each lambda body.
func (h *JavaHandler) emitJavaClosureCaptures(hc *javaHandlerContext, src []byte, em *tsemitter.NodeEmitter) {
	resolver := &javaClosureBindingResolver{
		src: src, em: em, methods: javaMethodASTOwners(em.Root, em.Result),
		closures: hc.closureIDs, declarations: javaLocalDeclarationIndex(em.Root),
	}
	for index := range hc.closureBodies {
		closure := &hc.closureBodies[index]
		closure.captures = make(map[string]javaFlowBinding)
		seen := make(map[string]bool)
		walkJavaNodes(closure.body, func(node *sitter.Node) bool {
			if isJavaFunctionDeclaration(node) || node.Type() == "lambda_expression" {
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

// binding finds the nearest source-order local or callable parameter for a reference.
func (r *javaClosureBindingResolver) binding(reference *sitter.Node, name string) javaResolvedBinding {
	for parent := reference.Parent(); parent != nil; parent = parent.Parent() {
		if binding := r.localBinding(parent, reference, name); binding.ownerID != "" {
			return binding
		}
		if isJavaFunctionDeclaration(parent) || parent.Type() == "lambda_expression" {
			if binding := r.parameterBinding(parent, name); binding.ownerID != "" {
				return binding
			}
			if isJavaFunctionDeclaration(parent) {
				break
			}
		}
	}
	return javaResolvedBinding{}
}

// localBinding resolves direct declarations in an ancestor lexical scope.
func (r *javaClosureBindingResolver) localBinding(scope, reference *sitter.Node, name string) javaResolvedBinding {
	if !javaScopeContainsBinding(scope, reference) {
		return javaResolvedBinding{}
	}
	declarations := r.declarations[scope.Id()]
	for i := len(declarations) - 1; i >= 0; i-- {
		declaration := declarations[i]
		site, typeName, found := javaLexicalDeclaration(declaration, name, reference.StartByte(), r.src)
		if !found {
			continue
		}
		ownerID := javaCallableOwner(declaration, r.methods, r.closures)
		spec := javaLocalBindingSpec{ownerID: ownerID, name: name, line: int(site.StartPoint().Row) + 1, col: basetypes.SourceColumnFromTreeSitterColumn(site.StartPoint().Column), typeName: typeName}
		id := r.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, FilePath: r.em.FilePath, StartLine: spec.line, StartCol: spec.col, IsResolved: true})
		return javaResolvedBinding{javaFlowBinding: javaFlowBinding{id: id, typeName: typeName}, ownerID: ownerID, local: &spec}
	}
	return javaResolvedBinding{}
}

// parameterBinding resolves a parameter on one enclosing method or lambda.
func (r *javaClosureBindingResolver) parameterBinding(callable *sitter.Node, name string) javaResolvedBinding {
	ownerID := javaCallableOwner(callable, r.methods, r.closures)
	for _, param := range javaCallableParameterDeclarations(callable) {
		if javaParamName(param, r.src) != name {
			continue
		}
		id := r.em.ToNodeID(basetypes.ToNode{
			NodeKind: basetypes.KindParam, Name: name, FilePath: r.em.FilePath,
			StartLine: int(param.StartPoint().Row) + 1,
			StartCol:  basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column),
			Language:  basetypes.LanguageJava, IsResolved: true,
		})
		return javaResolvedBinding{javaFlowBinding: javaFlowBinding{id: id, typeName: javaParamTypeName(param, r.src)}, ownerID: ownerID}
	}
	return javaResolvedBinding{}
}
