package basetypes

// HandlerCtx is the shared handler context that aggregates common state across language extractors.
// TODO: it is not used very effectively yet and still needs refinement.
// Each language can access extension data through Get and Set, such as tenv, aliases, or annotationSeen.
type HandlerCtx struct {
	TypeEnv                    map[string]string // Type environment that maps local variables to type names.
	Imports                    map[string]string // Import mapping from alias to import path.
	Seen                       map[string]bool   // Global deduplication set.
	Facts                      *FlowFactCache    // Reusable single-file flow facts.
	funcRangeIndex             *FuncRangeIndex   // Read-only function range index for the current file.
	fileFactIndex              *FileFactIndex    // Unified read-only facts for the current file.
	FullValueFlowCandidates    map[string]bool   // Optional function IDs selected for full flow.
	FullValueFlowMaxCandidates int
	FullValueFlowMaxComplexity int
	FullValueFlowMaxLoopDepth  int
	extras                     map[string]any // Language-specific extension data.
}

// SetFileFactIndex attaches the file-scoped read-only fact view.
func (c *HandlerCtx) SetFileFactIndex(index *FileFactIndex) {
	if c == nil {
		return
	}
	c.fileFactIndex = index
}

// GetFileFactIndex returns the file-scoped read-only fact view.
func (c *HandlerCtx) GetFileFactIndex() *FileFactIndex {
	if c == nil {
		return nil
	}
	return c.fileFactIndex
}

// SetFileAnalysisIndex attaches the legacy structural index through the fact view.
func (c *HandlerCtx) SetFileAnalysisIndex(index *FileAnalysisIndex) {
	if c == nil {
		return
	}
	if index == nil {
		c.fileFactIndex = nil
		return
	}
	c.fileFactIndex = &FileFactIndex{Analysis: index}
}

// GetFileAnalysisIndex returns the legacy structural index from the fact view.
func (c *HandlerCtx) GetFileAnalysisIndex() *FileAnalysisIndex {
	if c == nil || c.fileFactIndex == nil {
		return nil
	}
	return c.fileFactIndex.Analysis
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
		Facts:                   &FlowFactCache{},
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
