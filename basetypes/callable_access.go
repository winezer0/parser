package basetypes

// AccessGrant describes an identity authorized by a boundary.
type AccessGrant struct {
	Identity string            `json:"identity"`
	Origin   AccessGrantOrigin `json:"origin"`
}

// AccessBoundaryFact describes one independently required declaration or container boundary.
type AccessBoundaryFact struct {
	Scope    AccessBoundaryScope  `json:"scope"`
	Root     string               `json:"root,omitempty"`
	Identity string               `json:"identity,omitempty"`
	Grants   []AccessGrant        `json:"grants,omitempty"`
	Origin   AccessBoundaryOrigin `json:"origin"`
}
