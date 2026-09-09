package basetypes

const (
	CodeUnitKindPackage   = "package"
	CodeUnitKindModule    = "module"
	CodeUnitKindNamespace = "namespace"
	CodeUnitKindCrate     = "crate"
	CodeUnitKindHeader    = "header"
)

// IsCodeUnitKind reports whether kind belongs to the canonical code-unit vocabulary.
func IsCodeUnitKind(kind string) bool {
	switch kind {
	case CodeUnitKindPackage, CodeUnitKindModule, CodeUnitKindNamespace, CodeUnitKindCrate, CodeUnitKindHeader:
		return true
	default:
		return false
	}
}

// CodeUnitHint describes a parser-derived logical import target without claiming resolution.
type CodeUnitHint struct {
	UnitKind    string `json:"unit_kind,omitempty"`
	ModuleID    string `json:"module_id,omitempty"`
	LogicalPath string `json:"logical_path,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
}

// CodeUnitIdentity identifies one language-level package, module, namespace, crate, or header unit.
type CodeUnitIdentity struct {
	UnitID      string      `json:"unit_id"`
	UnitKind    string      `json:"unit_kind"`
	Language    string      `json:"language"`
	Ecosystem   string      `json:"ecosystem,omitempty"`
	ModuleID    string      `json:"module_id,omitempty"`
	LogicalPath string      `json:"logical_path,omitempty"`
	DisplayName string      `json:"display_name,omitempty"`
	PhysicalDir string      `json:"physical_dir,omitempty"`
	WorkspaceID string      `json:"workspace_id,omitempty"`
	RepoPrefix  string      `json:"repo_prefix,omitempty"`
	ProjectID   string      `json:"project_id,omitempty"`
	ScopeID     string      `json:"scope_id,omitempty"`
	ModuleClass ModuleClass `json:"module_class,omitempty"`
}
