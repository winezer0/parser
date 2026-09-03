package basetypes

// ToNode describes the target node of an edge in a unified form for both resolved and unresolved targets.
// It stores the complete target node information used by edges and supports both resolved and unresolved states.
// Do not automatically modify the ToNode, Edge, or Node structs. Their field names are kept as a minimal general-purpose design.
type ToNode struct {
	// === Core identity fields ===
	ID         string `json:"id"`          // Node ID. Uses the real node ID when resolved and a virtual ID when unresolved.
	IsResolved bool   `json:"is_resolved"` // Whether the target has been resolved.

	// === Basic naming fields ===
	Name     string `json:"name,omitempty"`      // Symbol name.
	QualName string `json:"qual_name,omitempty"` // Qualified name, such as pkg.Type.Method.

	// === File path and source position ===
	FilePath  string `json:"file_path,omitempty"`  // File path where the node is defined. Corresponds to Node.FilePath.
	StartLine int    `json:"start_line,omitempty"` // Starting line number. Corresponds to Node.StartLine.
	StartCol  int    `json:"start_col,omitempty"`  // Starting column number. Corresponds to Node.StartCol.

	// === Shared fields for types, methods, and fields ===
	ImportType  string      `json:"import_type,omitempty"` // Import kind, such as package/file/class/module/function/constant/variable.
	PkgName     string      `json:"pkg_name,omitempty"`    // Imported package name or full import path.
	SystemLayer SystemLayer `json:"system_layer,omitempty"`
	RepoPrefix  string      `json:"repo_prefix,omitempty"`
	WorkspaceID string      `json:"workspace_id,omitempty"`
	ProjectID   string      `json:"project_id,omitempty"` // Logical project path within the repository.
	ScopeID     string      `json:"scope_id,omitempty"`
	TypeName    string      `json:"typename,omitempty"` // Owning type name, such as a class, method owner, field owner, or GRPC service.
	Method      string      `json:"method,omitempty"`   // Method name, including ordinary methods and GRPC methods.
	Alias       string      `json:"alias,omitempty"`    // Local alias at the binding level.

	// === Argument count ===
	ArgCount *ArityRange `json:"arg_count,omitempty"` // Argument count or accepted parameter range.

	// === Positional index, such as parameter position ===
	PosIndex int `json:"pos_index,omitempty"` // Positional index, such as the parameter position of a param node.

	// === Target entity classification, aligned with Node.Kind ===
	NodeKind NodeKind `json:"node_kind,omitempty"` // Target symbol kind.

	// === Language and ecosystem identifiers ===
	Language string `json:"language,omitempty"` // Programming language, such as go, python, or java.
	Ecosys   string `json:"ecosys,omitempty"`   // Framework or ecosystem identifier, such as express, nestjs, gin, or pubsub.

	// === Version field for modules or packages ===
	Version string `json:"version,omitempty"` // Module or package version, such as v1.0.0 or 1.17.0.
}

// SymbolName returns the callable symbol represented by the target. Method is
// preferred because it is the ToNode-only representation used by method-call
// targets; Name remains the fallback for ordinary functions and nodes.
func (t ToNode) SymbolName() string {
	if t.Method != "" {
		return t.Method
	}
	return t.Name
}
