package basetypes

// AccessGrant describes an identity authorized by a boundary.
type AccessGrant struct {
	Identity string            `json:"identity"`
	Origin   AccessGrantOrigin `json:"origin"`
}

// AccessScopeFact describes one independently required declaration or container boundary.
type AccessScopeFact struct {
	Scope    AccessScopeKind   `json:"scope"`
	Root     string            `json:"root,omitempty"`
	Identity string            `json:"identity,omitempty"`
	Grants   []AccessGrant     `json:"grants,omitempty"`
	Origin   AccessScopeOrigin `json:"origin"`
}
