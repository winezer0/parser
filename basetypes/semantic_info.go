package basetypes

// NodeSemanticInfo todo NodeSemanticInfo EdgeSemanticInfo 没有使用 需要分析原理和用途
type NodeSemanticInfo struct {
	Receiver   string
	ReturnType string
	FieldType  string
	Alias      string
	Path       string
	ImplTrait  string
	ScopePkg   string
	Params     []string
	IsStatic   bool
}

type EdgeSemanticInfo struct {
	ReceiverType   string
	IsStaticAccess bool
	ReturnUsage    string
	CalleeTarget   string
	ReturnPosition int
	IsSpeculative  bool
}

func (n *Node) SemanticInfo() NodeSemanticInfo {
	if n == nil || n.Meta == nil {
		return NodeSemanticInfo{}
	}
	info := NodeSemanticInfo{}
	if receiver, ok := n.Meta[MetaReceiver].(string); ok {
		info.Receiver = receiver
	}
	if returnType, ok := n.Meta[MetaReturnType].(string); ok {
		info.ReturnType = returnType
	}
	if fieldType, ok := n.Meta[MetaFieldType].(string); ok {
		info.FieldType = fieldType
	}
	if alias, ok := n.Meta[MetaAlias].(string); ok {
		info.Alias = alias
	}
	if path, ok := n.Meta[MetaPath].(string); ok {
		info.Path = path
	}
	if implTrait, ok := n.Meta[MetaImplTrait].(string); ok {
		info.ImplTrait = implTrait
	}
	if scopePkg, ok := n.Meta[MetaScopePkg].(string); ok {
		info.ScopePkg = scopePkg
	}
	if params, ok := n.Meta[MetaParams].([]string); ok {
		info.Params = append([]string(nil), params...)
	}
	if isStatic, ok := n.Meta[MetaIsStatic].(bool); ok {
		info.IsStatic = isStatic
	}
	return info
}

func (e *Edge) SemanticInfo() EdgeSemanticInfo {
	if e == nil || e.Meta == nil {
		return EdgeSemanticInfo{}
	}
	info := EdgeSemanticInfo{}
	if receiverType, ok := e.Meta[MetaReceiverType].(string); ok {
		info.ReceiverType = receiverType
	}
	if isStaticAccess, ok := e.Meta[MetaIsStaticAccess].(bool); ok {
		info.IsStaticAccess = isStaticAccess
	}
	if returnUsage, ok := e.Meta[MetaReturnUsage].(string); ok {
		info.ReturnUsage = returnUsage
	}
	if calleeTarget, ok := e.Meta[MetaCalleeTarget].(string); ok {
		info.CalleeTarget = calleeTarget
	}
	if returnPosition, ok := e.Meta[MetaReturnPosition].(int); ok {
		info.ReturnPosition = returnPosition
	}
	info.IsSpeculative = e.IsSpeculative()
	return info
}
