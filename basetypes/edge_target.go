package basetypes

import (
	"fmt"
	"strings"
)

// UnresolvedSourceInfo reads a provisional source identity without decoding a compact ID.
func (e *Edge) UnresolvedSourceInfo() (ToNode, bool) {
	if e == nil {
		return ToNode{}, false
	}
	return unresolvedSourceInfo(e.From, e.UnresolvedSource)
}

// unresolvedSourceInfo validates attached source facts before using them for resolution.
func unresolvedSourceInfo(id string, endpoint *ToNode) (ToNode, bool) {
	target, ok := unresolvedEndpointInfo(id, endpoint)
	if ok && endpoint != nil && endpoint.ID == id && target.NativeNodeID() != id {
		return ToNode{}, false
	}
	return target, ok
}

// RescopeVirtualSource updates a prepared compact source and matching call metadata.
func (e *Edge) RescopeVirtualSource(scopeID string) {
	if e.UnresolvedSource == nil {
		return
	}
	source, ok := e.UnresolvedSourceInfo()
	if !ok || source.ScopeID == scopeID {
		return
	}
	oldID := e.From
	source.ScopeID = scopeID
	source.ID = source.NativeNodeID()
	e.From, e.UnresolvedSource = source.ID, source.Clone()
	if e.Meta[MetaCalleeTarget] == oldID {
		e.Meta[MetaCalleeTarget] = source.ID
	}
}

// SetSourceID changes to an existing source and detaches the former source facts.
func (e *Edge) SetSourceID(id string) {
	if e.From != id {
		e.UnresolvedSource = nil
	}
	e.From = id
}

// SetTarget updates the endpoint identity and any facts needed before persistence.
func (e *Edge) SetTarget(target ToNode) {
	e.To = target.ToNodeID()
	e.UnresolvedTarget = nil
	e.SyntheticTarget = nil
	if !target.IsResolved {
		target.ID = e.To
		e.UnresolvedTarget = target.Clone()
	} else if shouldMaterializeTarget(e.Kind, target) {
		if _, err := ParseNativeID(e.To); err == nil {
			target.ID = e.To
			e.SyntheticTarget = target.Clone()
		}
	}
}

// SetTargetID changes to an existing endpoint and discards facts belonging to the prior endpoint.
func (e *Edge) SetTargetID(id string) {
	if e.To != id {
		e.UnresolvedTarget = nil
		e.SyntheticTarget = nil
	}
	e.To = id
}

// RescopeTarget rebuilds a scoped endpoint from its target facts.
func (e *Edge) RescopeTarget(scopeID string) {
	target := e.TargetIdentity()
	if target.ID == "" || target.ScopeID == scopeID {
		return
	}
	_, nativeErr := ParseNativeID(target.ID)
	target.ID = ""
	target.ScopeID = scopeID
	if nativeErr == nil {
		target.ID = target.NativeNodeID()
	} else {
		target.ID = target.InitToNodeID()
	}
	e.SetTarget(target)
}

// HasUnresolvedTarget reports whether the endpoint represents a virtual target.
func (e *Edge) HasUnresolvedTarget() bool {
	_, unresolved := e.UnresolvedTargetInfo()
	return unresolved
}

// TargetIdentity reads structured endpoint facts and supports legacy edges without those facts.
func (e *Edge) TargetIdentity() ToNode {
	if e == nil {
		return ToNode{}
	}
	if target := e.SyntheticTarget; target != nil {
		if e.ValidateSyntheticTarget() == nil {
			return *target
		}
		return ToNode{}
	}
	if target, unresolved := e.UnresolvedTargetInfo(); unresolved {
		return target
	}
	return ToNodeFromID(e.To)
}

// ValidateSyntheticTarget rejects mismatched or unapproved declarations at materialization.
func (e *Edge) ValidateSyntheticTarget() error {
	target := e.SyntheticTarget
	if target == nil {
		return nil
	}
	if target.ID == e.To && shouldMaterializeTarget(e.Kind, *target) && target.NativeNodeID() == e.To {
		return nil
	}
	return fmt.Errorf("synthetic target facts disagree with endpoint %q", e.To)
}

// UnresolvedTargetInfo returns the endpoint facts, borrowing the arity descriptor.
// Older producers may still provide only a canonical encoded target.
func (e *Edge) UnresolvedTargetInfo() (ToNode, bool) {
	if e == nil {
		return ToNode{}, false
	}
	return unresolvedEndpointInfo(e.To, e.UnresolvedTarget)
}

// unresolvedEndpointInfo reads attached virtual facts, with legacy decoding for old producers.
func unresolvedEndpointInfo(id string, endpoint *ToNode) (ToNode, bool) {
	if endpoint != nil && endpoint.ID == id {
		return *endpoint, !endpoint.IsResolved
	}
	if !strings.HasPrefix(id, UnresolvedNodePrefix) {
		return ToNode{}, false
	}
	target := ToNodeFromID(id)
	return target, target.ID != "" && !target.IsResolved
}

// ValidateUnresolvedTarget verifies explicitly attached facts against their endpoint identity.
func (e *Edge) ValidateUnresolvedTarget() error {
	target := e.UnresolvedTarget
	if target == nil {
		return nil
	}
	if target.ID == "" || target.ID != e.To || target.IsResolved {
		return fmt.Errorf("unresolved target facts disagree with endpoint %q", e.To)
	}
	if _, err := ParseNativeID(e.To); err == nil {
		if target.NativeNodeID() == e.To {
			return nil
		}
	} else if target.InitToNodeID() == e.To {
		return nil
	}
	return fmt.Errorf("unresolved target fields disagree with endpoint identity %q", e.To)
}

// Clone detaches target identity from the producing edge or query result.
func (t *ToNode) Clone() *ToNode {
	if t == nil {
		return nil
	}
	copy := *t
	copy.ArgCount = cloneArityRange(t.ArgCount)
	if copy.ArgCount != nil && copy.ArgCount.Max != nil {
		maximum := *copy.ArgCount.Max
		copy.ArgCount.Max = &maximum
	}
	return &copy
}
