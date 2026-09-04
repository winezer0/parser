package basetypes

// EdgeKey is the logical unique key for a relation edge, used for adjacency
// deduplication. Multiple edges with exactly the same key are merged into a
// single record.
// The line number is part of the key so repeated calls to the same target
// inside one function, such as `foo(); foo();`, remain distinct relations.
// Both endpoints are included in the key; indexing by only one endpoint would
// lose the full topology across multiple callers and call sites.
type EdgeKey struct {
	From      string   // Source node ID of the relation edge
	To        string   // Destination node ID of the relation edge
	Kind      EdgeKind // Relation edge type
	FilePath  string   // File path where the relation appears
	Line      int      // Source code line number of the relation
	SourceCol int      // Zero-based source column of the relation
	ArgCount  string   // Canonical accepted argument range; empty means unknown
	Alias     string   // Canonical import/re-export alias; empty for other edges
}

// EdgeKeyOf extracts the logical unique edge key from an edge instance.
// It uses the source node, destination node, relation kind, file path, and
// line number, accepted argument range, and import/re-export alias for graph
// deduplication and index matching.
func EdgeKeyOf(e *Edge) EdgeKey {
	argCount := ""
	if e != nil && e.ArgCount != nil {
		argCount = e.ArgCount.String()
	}
	return EdgeKey{From: e.From, To: e.To, Kind: e.Kind, FilePath: e.SourceFile, Line: e.Line, SourceCol: e.SourceCol, ArgCount: argCount, Alias: CanonicalEdgeAlias(e)}
}

// CanonicalEdgeAlias returns the identity-bearing alias for import-like edges.
func CanonicalEdgeAlias(e *Edge) string {
	if e == nil {
		return ""
	}
	switch e.Kind {
	case EdgeImports, EdgeReExports:
		return e.Alias
	default:
		return ""
	}
}
