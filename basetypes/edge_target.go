package basetypes

import (
	"fmt"
	"strings"
)

// SetTarget updates the endpoint identity and its unresolved facts together.
func (e *Edge) SetTarget(target ToNode) {
	e.To = target.ToNodeID()
	e.UnresolvedTarget = nil
	if !target.IsResolved {
		target.ID = e.To
		e.UnresolvedTarget = target.Clone()
	}
}

// SetTargetID changes to an existing endpoint and discards facts belonging to the prior endpoint.
func (e *Edge) SetTargetID(id string) {
	if e.To != id {
		e.UnresolvedTarget = nil
	}
	e.To = id
}

// RescopeTarget rebuilds a scoped endpoint from its target facts.
func (e *Edge) RescopeTarget(scopeID string) {
	target, unresolved := e.UnresolvedTargetInfo()
	if !unresolved {
		target = ToNodeFromID(e.To)
	}
	if target.ID == "" || target.ScopeID == scopeID {
		return
	}
	_, nativeErr := ParseNativeID(target.ID)
	target.ID = ""
	target.ScopeID = scopeID
	if unresolved && nativeErr == nil {
		target.ID = target.NativeNodeID()
		e.To = target.ID
		e.UnresolvedTarget = target.Clone()
		return
	}
	e.SetTarget(target)
}

// HasUnresolvedTarget reports whether the endpoint represents a virtual target.
func (e *Edge) HasUnresolvedTarget() bool {
	_, unresolved := e.UnresolvedTargetInfo()
	return unresolved
}

// TargetIdentity returns structured unresolved facts or decodes an existing legacy endpoint.
func (e *Edge) TargetIdentity() ToNode {
	if target, unresolved := e.UnresolvedTargetInfo(); unresolved {
		return target
	}
	return ToNodeFromID(e.To)
}

// UnresolvedTargetInfo returns the endpoint facts, borrowing the arity descriptor.
// Older producers may still provide only a canonical encoded target.
func (e *Edge) UnresolvedTargetInfo() (ToNode, bool) {
	if e == nil {
		return ToNode{}, false
	}
	if target := e.UnresolvedTarget; target != nil && target.ID == e.To {
		return *target, !target.IsResolved
	}
	if !strings.HasPrefix(e.To, UnresolvedNodePrefix) {
		return ToNode{}, false
	}
	target := ToNodeFromID(e.To)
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
