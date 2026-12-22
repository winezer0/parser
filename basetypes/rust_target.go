package basetypes

// RustCrateTargetState describes whether a source file maps to one Cargo target.
type RustCrateTargetState string

const (
	// RustCrateTargetResolved means the source file belongs to one known target.
	RustCrateTargetResolved RustCrateTargetState = "resolved"
	// RustCrateTargetAmbiguous means multiple Cargo targets can own the source file.
	RustCrateTargetAmbiguous RustCrateTargetState = "ambiguous"
	// RustCrateTargetUnknown means Cargo metadata exists but does not prove an owner.
	RustCrateTargetUnknown RustCrateTargetState = "unknown"
)

// RustCrateTarget identifies one Cargo compilation target and its source root.
type RustCrateTarget struct {
	Identity  string
	CrateName string
	Kind      string
	RootPath  string
}
