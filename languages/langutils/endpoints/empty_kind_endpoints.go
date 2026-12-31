package endpoints

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/tsemitter"
)

// NormalizeEmptyKindEndpoints assigns explicit callable facts to provisional call slots.
func NormalizeEmptyKindEndpoints(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	for _, edge := range em.Result.Edges {
		if edge == nil {
			continue
		}
		if source, changed := normalizeEmptyKindEndpoint(em.Result.EdgeSourceIdentity(edge), edge, em, true); changed {
			updateNormalizedCallee(edge, edge.From, source.ID)
			edge.SetSourceID(source.ID)
			em.Result.AttachUnresolvedSource(edge)
		}
		if target, changed := normalizeEmptyKindEndpoint(em.Result.EdgeTargetIdentity(edge), edge, em, false); changed {
			updateNormalizedCallee(edge, edge.To, target.ID)
			edge.SetTarget(target)
		}
	}
}

// updateNormalizedCallee keeps explicit invocation metadata aligned with a rewritten endpoint.
func updateNormalizedCallee(edge *basetypes.Edge, previous, next string) {
	if edge.Meta[basetypes.MetaCalleeTarget] == previous {
		edge.Meta[basetypes.MetaCalleeTarget] = next
	}
}

// normalizeEmptyKindEndpoint updates only callable-shaped provisional symbols.
func normalizeEmptyKindEndpoint(tn basetypes.ToNode, edge *basetypes.Edge, em *tsemitter.NodeEmitter, fromSide bool) (basetypes.ToNode, bool) {
	if tn.ID == "" || tn.NodeKind != "" && tn.Name != "" {
		return basetypes.ToNode{}, false
	}
	_, nativeErr := basetypes.ParseNativeID(tn.ID)
	if tn.NodeKind != "" && tn.Name == "" && tn.Method != "" {
		tn.Name = tn.Method
	} else if tn.NodeKind == "" && tn.Name != "" && shouldNormalizeCallableSlot(edge, fromSide) {
		callable := UnresolvedCallable(tn.Name, symbolReceiverType(edge), em.Language)
		if nativeErr == nil {
			tn.NodeKind, tn.Name, tn.TypeName, tn.Method = callable.NodeKind, callable.Name, callable.TypeName, callable.Method
		} else {
			tn = callable
		}
	} else {
		return basetypes.ToNode{}, false
	}
	tn.IsResolved = false
	if nativeErr == nil {
		tn.ID = tn.NativeNodeID()
	}
	id := em.ToNodeID(tn)
	prepared := em.Result.EndpointIdentity(id)
	return prepared, prepared.ID != ""
}

func shouldNormalizeCallableSlot(edge *basetypes.Edge, fromSide bool) bool {
	if edge == nil {
		return false
	}
	switch edge.Kind {
	case basetypes.EdgeCalls:
		return !fromSide
	case basetypes.EdgeArgOf:
		return !fromSide
	case basetypes.EdgeReturnsTo, basetypes.EdgeValueFlow:
		return fromSide
	}
	return false
}

// UnresolvedCallable records the available symbol facts before assigning an endpoint ID.
func UnresolvedCallable(name, receiverType, lang string) basetypes.ToNode {
	if name == "" {
		return basetypes.ToNode{}
	}
	receiver, method, ok := callsutils.SplitReceiverCallName(name)
	if !ok {
		return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: lang}
	}
	receiver = nonEmptyString(receiverType, receiver)
	return basetypes.ToNode{
		NodeKind: basetypes.KindMethod,
		Name:     method,
		TypeName: normalizeCallableReceiver(receiver),
		Method:   method,
		Language: lang,
	}
}
