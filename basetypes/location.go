package basetypes

import "strings"

// IsSyntheticFilePath reports whether path is an encoded or placeholder path.
// Empty paths mean unknown locations and are intentionally not synthetic.
func IsSyntheticFilePath(path string) bool {
	path = strings.TrimSpace(NormalizePhysicalPath(path))
	path = strings.TrimPrefix(path, "./")
	if path == "." || path == "" {
		return path == "."
	}
	return strings.HasPrefix(path, "UNRS::") || strings.Contains(path, "::UNRS::")
}

// HasSourcePath reports whether path identifies a real source file.
func HasSourcePath(path string) bool {
	path = strings.TrimSpace(NormalizePhysicalPath(path))
	return path != "" && !IsSyntheticFilePath(path)
}

// HasSourceLocation reports whether node can be used for source extraction.
func HasSourceLocation(node *Node) bool {
	return node != nil && node.StartLine > 0 && HasSourcePath(node.FilePath)
}

// NormalizeNodeLocation enforces the graph node location invariant in place.
func NormalizeNodeLocation(node *Node) {
	if node == nil {
		return
	}
	node.FilePath = strings.TrimSpace(NormalizePhysicalPath(node.FilePath))
	// Ownership outside the workspace does not invalidate a known physical path.
	// Only external/synthetic endpoints without a source line discard that path.
	externalEndpoint := node.ResolutionState == ResolutionExternal || node.DeclarationOrigin == DeclarationSynthetic || node.CallBoundaryKind != CallBoundaryCode
	if !HasSourcePath(node.FilePath) || (externalEndpoint && node.StartLine <= 0) {
		node.FilePath = ""
		node.StartLine = 0
		node.StartCol = 0
		node.EndLine = 0
		node.EndCol = 0
		return
	}
	if node.StartLine <= 0 {
		node.StartLine = 0
		node.StartCol = 0
		node.EndLine = 0
		node.EndCol = 0
		return
	}
	if node.EndLine > 0 && node.EndLine < node.StartLine {
		node.EndLine = 0
		node.EndCol = 0
	}
}

// NormalizeEdgeLocation enforces the graph edge source-location invariant in place.
func NormalizeEdgeLocation(edge *Edge) {
	if edge == nil {
		return
	}
	edge.SourceFile = strings.TrimSpace(NormalizePhysicalPath(edge.SourceFile))
	if IsSyntheticFilePath(edge.SourceFile) {
		edge.SourceFile = ""
		edge.Line = 0
		return
	}
	if edge.Line < 0 {
		edge.Line = 0
	}
}
