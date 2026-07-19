package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
)

func (h *JSHandler) emitFunction(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	temp := &basetypes.Node{ArgCount: jsCallableArgCount(def.Node)}
	h.emitJSFunctionShape(def.Node, src, temp)
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", temp.Meta, temp.ArgCount))
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

func (h *JSHandler) emitArrow(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) string {
	name := m.Captures["arrow.name"].Text
	def := m.Captures["arrow.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}
	temp := &basetypes.Node{ArgCount: jsCallableArgCount(def.Node)}
	h.emitJSFunctionShape(def.Node, src, temp)
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", temp.Meta, temp.ArgCount))
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	return name
}

func (h *JSHandler) emitClass(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) string {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", nil, nil))
	if def.Node != nil {
		// 检测 extends 父类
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
				em.Result.AddEdge(em.PrepareEdgeObj(basetypes.MakeEdge(id, toNode, basetypes.EdgeExtends, em.FilePath, def.StartLine+1)))
			}
		}
	}
	return id
}

func (h *JSHandler) emitArrowField(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["objfn.name"].Text
	def := m.Captures["objfn.def"]
	temp := &basetypes.Node{ArgCount: jsCallableArgCount(def.Node)}
	h.emitJSFunctionShape(def.Node, src, temp)
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", temp.Meta, temp.ArgCount))
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

func (h *JSHandler) emitMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) string {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	className := findEnclosingJSContainer(def.Node, src)
	if !em.TryAdd(em.DupeKey(name)) {
		return ""
	}
	temp := &basetypes.Node{ArgCount: jsCallableArgCount(def.Node)}
	if className != "" {
		if temp.Meta == nil {
			temp.Meta = map[string]any{}
		}
		temp.Meta[basetypes.MetaReceiver] = className
	}
	h.emitJSFunctionShape(def.Node, src, temp)
	methodID := em.Result.AddPreparedNode(em.NewNode(basetypes.KindMethod, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, className, temp.Meta, temp.ArgCount))
	h.emitJSFunctionShapeSubGraph(methodID, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	if className != "" {
		// 联合查找类型节点（优先已发射节点，回退未解析目标）
		if owner := findJSClassOwnerID(em, em.Root, className, src); owner.ID != "" {
			edge := basetypes.MakeEdge(methodID, owner, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
			em.Result.AddEdge(em.PrepareEdgeObj(edge))
		}
	}
	return name
}

func (h *JSHandler) emitClassArrowField(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["classarrow.name"].Text
	def := m.Captures["classarrow.def"]
	className := findEnclosingJSContainer(def.Node, src)
	if className == "" {
		return
	}
	temp := &basetypes.Node{ArgCount: jsCallableArgCount(def.Node), Meta: map[string]any{basetypes.MetaReceiver: className}}
	h.emitJSFunctionShape(def.Node, src, temp)
	methodID := em.Result.AddPreparedNode(em.NewNode(basetypes.KindMethod, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, className, temp.Meta, temp.ArgCount))
	h.emitJSFunctionShapeSubGraph(methodID, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	// 联合查找类型节点（优先已发射节点，回退未解析目标）
	if owner := findJSClassOwnerID(em, em.Root, className, src); owner.ID != "" {
		edge := basetypes.MakeEdge(methodID, owner, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
}

func (h *JSHandler) emitAnonymousArrow(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	def := m.Captures["anon_arrow.def"]
	if def == nil {
		return
	}
	id := em.ToNodeID(basetypes.ToNode{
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
	temp := &basetypes.Node{ArgCount: jsCallableArgCount(def.Node)}
	h.emitJSFunctionShape(def.Node, src, temp)
	funcID := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindFunction, "<anonymous>", def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", temp.Meta, temp.ArgCount))
	h.emitJSFunctionShapeSubGraph(funcID, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

func (h *JSHandler) emitAnonymousArrowPair(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	key := m.Captures["anon_arrow_pair.key"]
	def := m.Captures["anon_arrow_pair.def"]
	if key == nil || def == nil {
		return
	}
	if !em.TryAdd(em.DupeKey(key.Text)) {
		return
	}
	temp := &basetypes.Node{ArgCount: jsCallableArgCount(def.Node)}
	h.emitJSFunctionShape(def.Node, src, temp)
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindFunction, key.Text, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", temp.Meta, temp.ArgCount))
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

func (h *JSHandler) emitObjectMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["objmethod.name"].Text
	def := m.Captures["objmethod.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	temp := &basetypes.Node{ArgCount: jsCallableArgCount(def.Node)}
	h.emitJSFunctionShape(def.Node, src, temp)
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", temp.Meta, temp.ArgCount))
	h.emitJSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}
