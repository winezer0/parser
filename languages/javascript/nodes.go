package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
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
	nodeAuto18 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto18)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto18.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto18.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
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
	nodeAuto30 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto30)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto30.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto30.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
	return name
}

func (h *JSHandler) emitClass(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) string {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	nodeAuto38 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto38)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto38.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto38.ID
	if def.Node != nil {
		// Gui€Xian?extends Chop quilt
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
				em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeExtends, Line: def.StartLine + 1}))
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
	nodeAuto71 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto71)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto71.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto71.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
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
	methodID := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: temp.Meta, ArgCount: temp.ArgCount}))
	h.emitJSFunctionShapeSubGraph(methodID, def.Node, src, em, def.StartLine+1)
	if className != "" {
		// Where is the level
		if owner := findJSClassOwnerID(em, em.Root, className, src); owner.ID != "" {
			edge := em.Edge(tsemitter.EdgeSpec{From: methodID, To: owner, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1})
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
	methodID := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: temp.Meta, ArgCount: temp.ArgCount}))
	h.emitJSFunctionShapeSubGraph(methodID, def.Node, src, em, def.StartLine+1)
	// Where is the level
	if owner := findJSClassOwnerID(em, em.Root, className, src); owner.ID != "" {
		edge := em.Edge(tsemitter.EdgeSpec{From: methodID, To: owner, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1})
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
			StartLine:  def.StartLine + 1,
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
	nodeAuto141 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: "<anonymous>", StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto141)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto141.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	funcID := nodeAuto141.ID
	h.emitJSFunctionShapeSubGraph(funcID, def.Node, src, em, def.StartLine+1)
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
	nodeAuto156 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: key.Text, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto156)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto156.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto156.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
}

func (h *JSHandler) emitObjectMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["objmethod.name"].Text
	def := m.Captures["objmethod.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	temp := &jsFunctionShape{ArgCount: jsCallableArgCount(def.Node, src)}
	h.emitJSFunctionShape(def.Node, src, temp)
	nodeAuto168 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: temp.Meta, ArgCount: temp.ArgCount})
	em.Result.AddNode(nodeAuto168)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto168.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto168.ID
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
}
