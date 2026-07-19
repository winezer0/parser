package langutils

import "github.com/winezer0/parser/basetypes"

type valueBinding struct {
	id        string
	name      string
	startLine int
}

// ResolveFileValueReferenceEndpoints 将当前文件内确定的值引用端点解析为真实绑定节点。
// 参数：em 为当前文件发射器；返回值为空，直接原地更新读写/数据流相关边端点。
func ResolveFileValueReferenceEndpoints(em *basetypes.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	bindings := collectValueBindings(em)
	for _, edge := range em.Result.Edges {
		if edge == nil {
			continue
		}
		resolveValueReferenceEdge(edge, bindings)
	}
}

func resolveValueReferenceEdge(edge *basetypes.Edge, bindings []valueBinding) {
	switch edge.Kind {
	case basetypes.EdgeReads, basetypes.EdgeSends, basetypes.EdgeRecvs:
		edge.To = resolveValueReferenceEndpoint(edge.To, edge.Line, bindings, valueReferenceToKinds())
	case basetypes.EdgeValueFlow:
		edge.From = resolveValueReferenceEndpoint(edge.From, edge.Line, bindings, valueReferenceFromKinds())
	case basetypes.EdgeArgOf:
		edge.From = resolveValueReferenceEndpoint(edge.From, edge.Line, bindings, valueReferenceFromKinds())
	}
}

func collectValueBindings(em *basetypes.NodeEmitter) []valueBinding {
	var bindings []valueBinding
	for _, node := range em.Result.Nodes {
		if !isValueBindingNode(node, em.FilePath) {
			continue
		}
		bindings = append(bindings, valueBinding{
			id:        node.ID,
			name:      node.Name,
			startLine: node.StartLine,
		})
	}
	return bindings
}

func isValueBindingNode(node *basetypes.Node, filePath string) bool {
	if node == nil || node.ID == "" || node.Name == "" || node.FilePath != filePath {
		return false
	}
	switch node.Kind {
	case basetypes.KindLocal, basetypes.KindParam, basetypes.KindVariable:
		return true
	}
	return false
}

func resolveValueReferenceEndpoint(id string, line int, bindings []valueBinding, kinds map[basetypes.NodeKind]bool) string {
	if id == "" || !basetypes.IsUnresolvedTarget(id) {
		return id
	}
	tn := basetypes.ParseToNode(id)
	if tn.Name == "" || !kinds[tn.NodeKind] {
		return id
	}
	if next := nearestValueBinding(tn.Name, line, bindings); next != "" {
		return next
	}
	return id
}

func valueReferenceToKinds() map[basetypes.NodeKind]bool {
	return map[basetypes.NodeKind]bool{
		basetypes.KindType:     true,
		basetypes.KindVariable: true,
	}
}

func valueReferenceFromKinds() map[basetypes.NodeKind]bool {
	return map[basetypes.NodeKind]bool{
		basetypes.KindFunction: true,
		basetypes.KindType:     true,
		basetypes.KindVariable: true,
	}
}

func nearestValueBinding(name string, line int, bindings []valueBinding) string {
	var best valueBinding
	for _, binding := range bindings {
		if binding.name != name || binding.startLine > line {
			continue
		}
		if best.id == "" || binding.startLine > best.startLine {
			best = binding
		}
	}
	return best.id
}
