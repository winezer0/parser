package basetypes

import "errors"

// ErrUnresolvedToNode identifies a target that cannot become a persisted node.
var ErrUnresolvedToNode = errors.New("cannot materialize unresolved target")

// CanonicalNodeFromToNode projects a resolved target into the persisted Node identity.
func CanonicalNodeFromToNode(target ToNode) (*Node, error) {
	if !target.IsResolved {
		return nil, ErrUnresolvedToNode
	}
	if target.Name == "" {
		target.Name = target.Method
	}
	node := &Node{
		ID:          target.ID,
		Kind:        target.NodeKind,
		Name:        target.Name,
		QualName:    target.QualName,
		FilePath:    target.FilePath,
		StartLine:   target.StartLine,
		StartCol:    target.StartCol,
		PkgName:     target.PkgName,
		SystemLayer: target.SystemLayer,
		TypeName:    target.TypeName,
		Language:    target.Language,
		Ecosys:      target.Ecosys,
		Version:     target.Version,
		ArgCount:    cloneArityRange(target.ArgCount),
		ScopeID:     target.ScopeID,
		WorkspaceID: target.WorkspaceID,
		RepoPrefix:  target.RepoPrefix,
		ProjectID:   target.ProjectID,
	}
	node.InitNodeID()
	return node, nil
}

// cloneArityRange copies an arity descriptor without retaining caller-owned storage.
func cloneArityRange(value *ArityRange) *ArityRange {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}
