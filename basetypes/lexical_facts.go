package basetypes

import "fmt"

const lexicalDeclarationFormat = "%d:%d"

// LexicalPosition is a one-based source position with a UTF-8 byte column; zero denotes unknown.
type LexicalPosition struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

// Identity encodes an exact public source position; unknown positions have no identity.
func (position LexicalPosition) Identity() string {
	if position.Line <= 0 || position.Column <= 0 {
		return ""
	}
	return fmt.Sprintf(lexicalDeclarationFormat, position.Line, position.Column)
}

// LexicalScopeFact describes a half-open file-local scope and its parent.
type LexicalScopeFact struct {
	ID             int             `json:"id"`
	ParentID       int             `json:"parent_id,omitempty"`
	Kind           string          `json:"kind"`
	Start          LexicalPosition `json:"start"`
	End            LexicalPosition `json:"end"`
	LookupParentID *int            `json:"lookup_parent_id,omitempty"`
	Deferred       bool            `json:"deferred,omitempty"`
	Dynamic        bool            `json:"dynamic,omitempty"`
}

// LexicalBindingFact separates name occupancy from initialization and callability.
type LexicalBindingFact struct {
	Name          string           `json:"name"`
	Namespace     string           `json:"namespace,omitempty"`
	ScopeID       int              `json:"scope_id"`
	Kind          string           `json:"kind"`
	Declaration   LexicalPosition  `json:"declaration"`
	VisibleFrom   LexicalPosition  `json:"visible_from"`
	InitializedAt *LexicalPosition `json:"initialized_at,omitempty"`
	CallableAt    *LexicalPosition `json:"callable_at,omitempty"`
	// CallableDeclaration identifies a directly initialized callable value without name-based dispatch.
	CallableDeclaration    *LexicalPosition      `json:"callable_declaration,omitempty"`
	TypeName               string                `json:"type_name,omitempty"`
	FallbackOnUnbound      bool                  `json:"fallback_on_unbound,omitempty"`
	DeferredWrite          bool                  `json:"deferred_write,omitempty"`
	Stable                 bool                  `json:"stable,omitempty"`
	Ordered                bool                  `json:"ordered,omitempty"`
	Implicit               bool                  `json:"implicit,omitempty"`
	AdditionalDeclarations []LexicalPosition     `json:"additional_declarations,omitempty"`
	Events                 []LexicalBindingEvent `json:"events,omitempty"`
}

// LexicalBindingEvent records a direct write, deletion, or conservative control-flow join.
type LexicalBindingEvent struct {
	At                  LexicalPosition `json:"at"`
	WriteTarget         LexicalPosition `json:"write_target,omitzero"`
	State               string          `json:"state"`
	Kind                string          `json:"kind,omitempty"`
	Declaration         LexicalPosition `json:"declaration,omitempty"`
	CallableDeclaration LexicalPosition `json:"callable_declaration,omitempty"`
}

// LexicalRedirectFact changes lookup for a name without declaring a new local slot.
type LexicalRedirectFact struct {
	Name          string `json:"name"`
	Namespace     string `json:"namespace,omitempty"`
	ScopeID       int    `json:"scope_id"`
	TargetScopeID int    `json:"target_scope_id"`
}

// LexicalRegionFact assigns an expression to its actual evaluation scope.
type LexicalRegionFact struct {
	Start   LexicalPosition `json:"start"`
	End     LexicalPosition `json:"end"`
	ScopeID int             `json:"scope_id"`
}

// LexicalNameWriteFact records a possible write outside source-declared slots.
type LexicalNameWriteFact struct {
	Name          string           `json:"name"`
	Namespace     string           `json:"namespace,omitempty"`
	ScopeID       int              `json:"scope_id"`
	At            LexicalPosition  `json:"at"`
	EffectiveFrom *LexicalPosition `json:"effective_from,omitempty"`
	Deferred      bool             `json:"deferred,omitempty"`
	Wildcard      bool             `json:"wildcard,omitempty"`
}

// LexicalSnapshot is the serializable authority for names in one source file.
type LexicalSnapshot struct {
	Version     int                    `json:"version"`
	Complete    bool                   `json:"complete"`
	Scopes      []LexicalScopeFact     `json:"scopes"`
	Bindings    []LexicalBindingFact   `json:"bindings"`
	Redirects   []LexicalRedirectFact  `json:"redirects,omitempty"`
	Regions     []LexicalRegionFact    `json:"regions,omitempty"`
	NameWrites  []LexicalNameWriteFact `json:"name_writes,omitempty"`
	Mode        string                 `json:"mode,omitempty"`
	Diagnostics []string               `json:"diagnostics,omitempty"`
}

const (
	MetaLexicalSnapshot = "lexical_snapshot"
	// MetaGlobalLexicalBoundary records unsupported file facts that affect the whole analysis scope.
	MetaGlobalLexicalBoundary = "global_lexical_boundary"
	MetaLexicalState          = "lexical_state"
	MetaLexicalName           = "lexical_name"
	MetaLexicalDeclaration    = "lexical_declaration" // Exact name-token identity encoded as line:column.
	MetaLexicalNamespace      = "lexical_namespace"
	LexicalVersion            = 10
	LexicalNamespaceValue     = "value"
	LexicalNamespaceType      = "type"
	LexicalNamespaceMethod    = "method"
	LexicalNamespaceMacro     = "macro"
	LexicalNamespaceFunction  = "function"
	LexicalNamespaceConstant  = "constant"
	LexicalNamespaceTag       = "tag"
	LexicalNamespaceLabel     = "label"
	LexicalNamespaceMember    = "member"
	LexicalFile               = "file"
	LexicalPackage            = "package"
	LexicalFunction           = "function"
	LexicalBlock              = "block"
	LexicalControl            = "control"
	LexicalClause             = "clause"
	LexicalClass              = "class"
	LexicalComprehension      = "comprehension"
	LexicalModuleMode         = "module"
	LexicalStrictMode         = "strict"
	LexicalScriptMode         = "script"
	LexicalVariable           = "variable"
	LexicalField              = "field"
	LexicalParameter          = "parameter"
	LexicalImport             = "import"
	LexicalConstant           = "constant"
	LexicalType               = "type"
	LexicalLabel              = "label"
	LexicalUnknown            = "unknown"
	LexicalAbsent             = "absent"
	LexicalBound              = "bound"
	LexicalUninitialized      = "uninitialized"
)

// LexicalLookup is an immutable-by-value result of file-local name lookup.
type LexicalLookup struct {
	// BoundaryKind identifies an unresolved dynamic lookup environment without guessing a declaration.
	BoundaryKind string
	Deferred     bool
	Dynamic      bool
	State        string
	Binding      LexicalBindingFact
}

// LexicalQuery exposes the read-only file index without depending on its implementation.
type LexicalQuery interface {
	Lookup(string, LexicalPosition) LexicalLookup
}

// LexicalNamespaceQuery selects explicit name categories without mixing default slots.
type LexicalNamespaceQuery interface {
	LexicalQuery
	LookupNamespace(string, string, LexicalPosition) LexicalLookup
}
