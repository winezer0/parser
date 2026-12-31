package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langreferences "github.com/winezer0/parser/languages/langutils/references"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *JSHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	temp := &jsFunctionShape{ArgCount: jsCallableArgCount(def.Node, src)}
	h.emitJSFunctionShape(def.Node, src, temp)
	stampJSDeclarationMeta(def.Node, src, temp, false, name)
	nodeAuto18 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto18)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto18.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto18.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
}

func (h *JSHandler) emitArrow(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) string {
	name := m.Captures["arrow.name"].Text
	def := m.Captures["arrow.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}
	temp := &jsFunctionShape{ArgCount: jsCallableArgCount(def.Node, src)}
	h.emitJSFunctionShape(def.Node, src, temp)
	stampJSDeclarationMeta(def.Node, src, temp, false, name)
	nodeAuto30 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto30)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto30.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto30.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	return name
}

func (h *JSHandler) emitClass(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) string {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	nodeAuto38 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto38)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto38.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto38.ID
	if def.Node != nil {
		// Preserve the explicit superclass named by the class heritage clause.
		for i := 0; i < int(def.Node.NamedChildCount()); i++ {
			child := def.Node.NamedChild(i)
			if child == nil || child.Type() != "class_heritage" {
				continue
			}
			for j := 0; j < int(child.NamedChildCount()); j++ {
				sub := child.NamedChild(j)
				if sub == nil {
					continue
				}
				text := sub.Content(src)
				if text == "extends" || text == "" || text == "," {
					continue
				}
				if idx := strings.LastIndex(text, "."); idx >= 0 {
					text = text[idx+1:]
				}
				toNode := basetypes.ToNode{Name: text, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindType, IsResolved: false}
				em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeExtends, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
			}
		}
	}
	return id
}

func (h *JSHandler) emitArrowField(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["objfn.name"].Text
	def := m.Captures["objfn.def"]
	temp := &jsFunctionShape{ArgCount: jsCallableArgCount(def.Node, src)}
	h.emitJSFunctionShape(def.Node, src, temp)
	stampJSDeclarationMeta(def.Node, src, temp, true, name)
	nodeAuto71 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto71)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto71.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto71.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
}

func (h *JSHandler) emitMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) string {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	className := findEnclosingJSContainer(def.Node, src)
	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}
	temp := &jsFunctionShape{ArgCount: jsCallableArgCount(def.Node, src)}
	if className != "" {
		if temp.Meta == nil {
			temp.Meta = map[string]any{}
		}
		temp.Meta[basetypes.MetaReceiver] = className
	}
	h.emitJSFunctionShape(def.Node, src, temp)
	stampJSDeclarationMeta(def.Node, src, temp, true, name)
	methodID := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: className, Meta: temp.Meta, ArgCount: temp.ArgCount}))
	h.emitJSFunctionShapeSubGraph(methodID, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	if className != "" {
		// Where is the level
		if ownerID := em.FindNodeID(basetypes.KindType, className); ownerID != "" {
			edge := em.Edge(tsemitter.EdgeSpec{From: methodID, To: em.Result.EndpointIdentity(ownerID), Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)})
			em.Result.AddEdge(edge)
		}
	}
	return name
}

func (h *JSHandler) emitClassArrowField(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["classarrow.name"].Text
	def := m.Captures["classarrow.def"]
	className := findEnclosingJSContainer(def.Node, src)
	if className == "" {
		return
	}
	temp := &jsFunctionShape{ArgCount: jsCallableArgCount(def.Node, src), Meta: map[string]any{basetypes.MetaReceiver: className}}
	h.emitJSFunctionShape(def.Node, src, temp)
	stampJSDeclarationMeta(def.Node, src, temp, true, name)
	methodID := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: className, Meta: temp.Meta, ArgCount: temp.ArgCount}))
	h.emitJSFunctionShapeSubGraph(methodID, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	// Where is the level
	if ownerID := em.FindNodeID(basetypes.KindType, className); ownerID != "" {
		edge := em.Edge(tsemitter.EdgeSpec{From: methodID, To: em.Result.EndpointIdentity(ownerID), Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)})
		em.Result.AddEdge(edge)
	}
}

func (h *JSHandler) emitAnonymousArrow(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	def := m.Captures["anon_arrow.def"]
	if def == nil {
		return
	}
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       "<anonymous>",
			NodeKind:   basetypes.KindFunction,
			StartLine:  basetypes.SourceLineFromZeroBased(def.StartLine),
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	if !em.TryAddID(id) {
		return
	}
	temp := &jsFunctionShape{ArgCount: jsCallableArgCount(def.Node, src)}
	h.emitJSFunctionShape(def.Node, src, temp)
	nodeAuto141 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: "<anonymous>", StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto141)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto141.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	funcID := nodeAuto141.ID
	h.emitJSFunctionShapeSubGraph(funcID, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
}

func (h *JSHandler) emitAnonymousArrowPair(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	key := m.Captures["anon_arrow_pair.key"]
	def := m.Captures["anon_arrow_pair.def"]
	if key == nil || def == nil {
		return
	}
	if !em.TryAdd(em.DupeKey(key.Text)) {
		return
	}
	temp := &jsFunctionShape{ArgCount: jsCallableArgCount(def.Node, src)}
	h.emitJSFunctionShape(def.Node, src, temp)
	nodeAuto156 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: key.Text, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto156)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto156.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto156.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
}

func (h *JSHandler) emitObjectMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["objmethod.name"].Text
	def := m.Captures["objmethod.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	temp := &jsFunctionShape{ArgCount: jsCallableArgCount(def.Node, src)}
	h.emitJSFunctionShape(def.Node, src, temp)
	nodeAuto168 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto168)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto168.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto168.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
}

// walkClassBodyForFields emits declared class fields.
func (h *JSHandler) walkClassBodyForFields(bodyNode *sitter.Node, src []byte, classID string, className string, em *tsemitter.NodeEmitter) {
	if bodyNode == nil {
		return
	}
	for i := 0; i < int(bodyNode.NamedChildCount()); i++ {
		child := bodyNode.NamedChild(i)
		if child != nil && child.Type() == "field_definition" {
			h.emitFieldDefinition(child, src, classID, className, em)
		}
	}
}

// emitFieldDefinition emits a field and its class membership edge.
func (h *JSHandler) emitFieldDefinition(node *sitter.Node, src []byte, classID string, className string, em *tsemitter.NodeEmitter) {
	if node == nil {
		return
	}
	propNode := node.ChildByFieldName("property")
	if propNode == nil || propNode.Content(src) == "" {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className}
	for _, token := range strings.Fields(string(src[node.StartByte():propNode.StartByte()])) {
		if token == "static" {
			meta[basetypes.MetaIsStatic] = true
			break
		}
	}
	if fieldType := jsConstructorName(node.ChildByFieldName("value"), src); fieldType != "" {
		meta[basetypes.MetaFieldType] = fieldType
	}
	fieldNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindField, Name: propNode.Content(src), TypeName: className,
		StartLine: int(propNode.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(propNode.StartPoint().Column),
		EndLine: int(propNode.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(propNode.EndPoint().Column),
		Language: basetypes.LanguageJavaScript, Meta: meta,
	})
	em.Result.AddNode(fieldNode)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: fieldNode.ID, To: basetypes.ToNode{ID: classID, IsResolved: true},
		Kind: basetypes.EdgeMemberOf, Line: fieldNode.StartLine,
	}))
}

// emitJSXRenderEdges emits JSX component render edges.
func (h *JSHandler) emitJSXRenderEdges(parentID string, body *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if body == nil || parentID == "" {
		return
	}
	seen := make(map[string]int)
	langreferences.WalkNodes(body, func(n *sitter.Node) {
		if n == nil {
			return
		}
		switch n.Type() {
		case "jsx_element":
			opening := n.NamedChild(0)
			if opening != nil && opening.Type() == "jsx_opening_element" {
				if name := jsxElementName(opening, src); name != "" {
					if _, dup := seen[name]; !dup {
						seen[name] = int(n.StartPoint().Row) + 1
					}
				}
			}
		case "jsx_self_closing_element":
			if name := jsxElementName(n, src); name != "" {
				if _, dup := seen[name]; !dup {
					seen[name] = int(n.StartPoint().Row) + 1
				}
			}
		}
	})
	for name, line := range seen {
		if !isJSXComponentName(name) {
			continue
		}
		toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindType, IsResolved: false}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: parentID, To: toNode, Kind: basetypes.EdgeRendersChild, Line: line,
			Origin: basetypes.OriginASTInferred, Meta: map[string]any{basetypes.MetaChildName: name},
		}))
	}
}

// jsxElementName returns the component name from a JSX opening tag.
func jsxElementName(node *sitter.Node, src []byte) string {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	switch nameNode.Type() {
	case "identifier":
		return nameNode.Content(src)
	case "member_expression", "jsx_namespace_name":
		return strings.TrimSpace(nameNode.Content(src))
	}
	return ""
}

// isJSXComponentName excludes intrinsic lowercase JSX elements.
func isJSXComponentName(name string) bool {
	if name == "" {
		return false
	}
	if strings.Contains(name, ".") {
		return true
	}
	first := name[0]
	return first >= 'A' && first <= 'Z'
}
