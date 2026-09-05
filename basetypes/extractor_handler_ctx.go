package basetypes

import sitter "github.com/winezer0/parser/tsitter"

// HandlerCtx is the shared handler context that aggregates common state across language extractors.
// TODO: it is not used very effectively yet and still needs refinement.
// Each language can access extension data through Get and Set, such as tenv, aliases, or annotationSeen.
type HandlerCtx struct {
	TypeEnv                    map[string]string // Type environment that maps local variables to type names.
	Imports                    map[string]string // Import mapping from alias to import path.
	Seen                       map[string]bool   // Global deduplication set.
	flowBuilder                *FlowFactBuilder  // Mutable single-file flow facts during stage execution.
	funcRangeIndex             *FuncRangeIndex   // Read-only function range index for the current file.
	fileFactIndex              *FileFactIndex    // Unified read-only facts for the current file.
	FullValueFlowCandidates    map[string]bool   // Optional function IDs selected for full flow.
	FullValueFlowMaxCandidates int
	FullValueFlowMaxComplexity int
	FullValueFlowMaxLoopDepth  int
	stageDiagnostics           []StageDiagnostic
	extras                     map[string]any // Language-specific extension data.
}

// BeginStageDiagnostics resets diagnostics collected for one pipeline stage.
func (c *HandlerCtx) BeginStageDiagnostics() {
	if c == nil {
		return
	}
	c.stageDiagnostics = c.stageDiagnostics[:0]
}

// ReportStageDiagnostic records a diagnostic owned by the active pipeline stage.
func (c *HandlerCtx) ReportStageDiagnostic(diagnostic StageDiagnostic) {
	if c == nil || diagnostic.Code == "" {
		return
	}
	c.stageDiagnostics = append(c.stageDiagnostics, diagnostic)
}

// TakeStageDiagnostics returns and clears diagnostics from the active stage.
func (c *HandlerCtx) TakeStageDiagnostics() []StageDiagnostic {
	if c == nil || len(c.stageDiagnostics) == 0 {
		return nil
	}
	diagnostics := append([]StageDiagnostic(nil), c.stageDiagnostics...)
	c.stageDiagnostics = c.stageDiagnostics[:0]
	return diagnostics
}

// SetFileFactIndex attaches the file-scoped read-only fact index.
func (c *HandlerCtx) SetFileFactIndex(index *FileFactIndex) {
	if c == nil {
		return
	}
	c.fileFactIndex = index
}

// GetFileFactIndex returns the file-scoped read-only fact index.
func (c *HandlerCtx) GetFileFactIndex() *FileFactIndex {
	if c == nil {
		return nil
	}
	return c.fileFactIndex
}

// GetSyntaxFacts returns the file-owned syntax facts, building them lazily
// only when a context was created outside the standard extraction pipeline.
func (c *HandlerCtx) GetSyntaxFacts(root *sitter.Node) *SyntaxFacts {
	if c == nil {
		return BuildSyntaxFacts(nil, nil, root)
	}
	if c.fileFactIndex == nil {
		c.fileFactIndex = &FileFactIndex{}
	}
	if c.fileFactIndex.syntax == nil {
		c.fileFactIndex.syntax = BuildSyntaxFacts(nil, nil, root)
	}
	return c.fileFactIndex.syntax
}

// GetFlowFactBuilder returns the mutable flow collector used during stages.
func (c *HandlerCtx) GetFlowFactBuilder() *FlowFactBuilder {
	if c == nil {
		return nil
	}
	return c.flowBuilder
}

// SetFuncRangeIndex attaches the file-scoped read-only function range index.
func (c *HandlerCtx) SetFuncRangeIndex(index *FuncRangeIndex) {
	if c == nil {
		return
	}
	c.funcRangeIndex = index
}

// GetFuncRangeIndex returns the file-scoped read-only function range index.
func (c *HandlerCtx) GetFuncRangeIndex() *FuncRangeIndex {
	if c == nil {
		return nil
	}
	return c.funcRangeIndex
}

// NewHandlerCtx creates a handler context.
func NewHandlerCtx() *HandlerCtx {
	return &HandlerCtx{
		TypeEnv:                 make(map[string]string),
		Imports:                 make(map[string]string),
		Seen:                    make(map[string]bool),
		flowBuilder:             &FlowFactBuilder{},
		FullValueFlowCandidates: make(map[string]bool),
		extras:                  make(map[string]any),
	}
}

// ShouldRunFullValueFlow reports whether a function is selected for full flow.
// An empty candidate set preserves the historical file-wide behavior.
func (c *HandlerCtx) ShouldRunFullValueFlow(ownerID string) bool {
	if c == nil || len(c.FullValueFlowCandidates) == 0 {
		return true
	}
	return c.FullValueFlowCandidates[ownerID]
}

// Get returns language-specific extension data.
func (c *HandlerCtx) Get(key string) any { return c.extras[key] }

// Set stores language-specific extension data.
func (c *HandlerCtx) Set(key string, val any) { c.extras[key] = val }

// GetTyped retrieves a typed value from HandlerCtx safely.
// Usage: hc, ok := GetTyped[rustHandlerContext](ctx, "key")
func GetTyped[T any](ctx *HandlerCtx, key string) (*T, bool) {
	if ctx == nil {
		return nil, false
	}
	v := ctx.Get(key)
	if v == nil {
		return nil, false
	}
	t, ok := v.(*T)
	return t, ok
}
