package basetypes

import "encoding/json"

type Node struct {
	// ID is the global unique primary key, encoded as NODE::[kind]::[name]::[file]::[line]::[col]...
	// It includes the node kind, so the ID changes if the node is reclassified.
	// ID is the internal locator used by the indexer. Across repositories, uniqueness is preserved
	// by adding a pkgName prefix when needed.
	ID       string   `json:"id"`
	Kind     NodeKind `json:"kind"`
	Name     string   `json:"name"`
	QualName string   `json:"qual_name,omitempty"` // Fully qualified name, for example dir/pkg.Type.Name or dir/pkg.Name.
	FilePath string   `json:"file_path"`
	// StartLine is one-based; zero means the source position is unknown.
	StartLine int `json:"start_line"`
	StartCol  int `json:"start_col,omitempty"` // One-based UTF-8 byte column; zero means unknown.
	// EndLine is one-based and inclusive; zero means the source position is unknown.
	EndLine  int    `json:"end_line,omitempty"`
	EndCol   int    `json:"end_col,omitempty"` // One-based UTF-8 byte column; zero means unknown.
	Language string `json:"language"`
	Ecosys   string `json:"ecosys,omitempty"`  // Framework or ecosystem marker, such as express, nestjs, gin, or pubsub.
	Version  string `json:"version,omitempty"` // Module or package version used in canonical module identity.
	// ModuleClass identifies where the declaration belongs.
	ModuleClass ModuleClass `json:"module_class,omitempty"`
	// ResolutionState is set only for placeholder or external nodes.
	ResolutionState ResolutionState `json:"resolution_state,omitempty"`
	// DeclarationOrigin identifies whether the node comes from source, inline,
	// generated, or synthetic declarations.
	DeclarationOrigin DeclarationOrigin `json:"declaration_origin,omitempty"`
	// CallBoundaryKind identifies external service nodes without treating them as modules.
	CallBoundaryKind CallBoundaryKind `json:"call_boundary_kind,omitempty"`

	// ArgCount records the parameter count of a callable definition node.
	// A pointer is used instead of int because a node with zero parameters and a node with
	// an unknown parameter count are semantically different.
	// nil means the parameter count was not recorded; non-nil, including 0, means it was confirmed.
	// This distinction is important for call-edge arity matching.
	ArgCount *ArityRange    `json:"arg_count,omitempty"`
	Meta     map[string]any `json:"meta,omitempty"`

	// PkgName is the code-level package name that owns the node.
	// For Go: the package declaration name.
	// For Java: the package declaration path.
	// For TypeScript: package.json name plus the module path.
	// It is filled automatically by the language extractor through NodeEmitter.
	PkgName string `json:"pkg_name,omitempty"`
	// UnitID is the stable identity of the language-level code unit that owns the node.
	UnitID string `json:"unit_id,omitempty"`
	// UnitKind classifies the owning unit, for example package, module, namespace, crate, or header.
	UnitKind string `json:"unit_kind,omitempty"`
	// SystemLayer identifies whether the node is a language builtin, standard
	// library symbol, common third-party package, or an ordinary project symbol.
	SystemLayer SystemLayer `json:"system_layer,omitempty"`

	// TypeName is the owning type name. It is only meaningful for member-like nodes:
	//   KindMethod     -> owning class, interface, or trait
	//   KindField      -> owning struct or class
	//   KindEnumMember -> owning enum
	// It is empty for top-level functions, types, variables, and similar nodes.
	// Language extractors set it when creating method or field nodes.
	TypeName string `json:"type_name,omitempty"`

	// RepoPrefix is the canonical repository identity used to isolate nodes across repositories.
	// The indexer sets it through applyPkgName as idx.pkgName, for example "repoA" or "github.com/org/repo".
	// Tests set it through prefixNodesEdges. Scope injection must populate it before
	// a node enters a scoped graph.
	// It must be unique within a workspace to prevent collisions between repositories.
	RepoPrefix string `json:"repo_prefix,omitempty"`

	// WorkspaceID is the first-level graph isolation key representing an organization,
	// team, or product-line boundary.
	// Nodes from different WorkspaceIDs must never be matched semantically.
	// This includes contracts, calls, and references.
	// By default it is derived from the repository directory name during IndexCtx,
	// but configuration can override it. An empty value means the node is not assigned to any workspace.
	WorkspaceID string `json:"workspace_id,omitempty"`

	// ProjectID is the second-level graph isolation key representing a logical project
	// or module boundary within a workspace.
	// Contract matching inside a workspace only happens within the same ProjectID by default.
	// It is inferred by walking upward from the file path to find project config files
	// such as go.mod, package.json, Cargo.toml, pyproject.toml, or composer.json.
	// Configuration can also override it explicitly.
	ProjectID        string            `json:"project_id,omitempty"`
	ScopeID          string            `json:"scope_id,omitempty"`
	AccessScopes     []AccessScopeFact `json:"access_scopes,omitempty"`
	AccessScopeState AccessScopeState  `json:"access_scope_state,omitempty"`
}

// IsCandidateNode reports whether a node is a non-authoritative resolver candidate.
func IsCandidateNode(node *Node) bool {
	if node == nil || node.Meta == nil {
		return false
	}
	candidate, _ := node.Meta[MetaCandidate].(bool)
	return candidate
}

// UnmarshalJSON restores missing access state as unknown instead of inferring unrestricted access.
func (t *Node) UnmarshalJSON(data []byte) error {
	type nodeAlias Node
	var decoded nodeAlias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*t = Node(decoded)
	if t.AccessScopeState == "" {
		t.AccessScopeState = AccessScopeStateUnknown
	}
	return nil
}
