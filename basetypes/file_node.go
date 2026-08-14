package basetypes

// FileNodeSpec describes the inputs used to build a file node.
type FileNodeSpec struct {
	Name      string
	FilePath  string
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
	Language  string
	PkgName   string
}

// PrepareFileNode builds a file node and fills in derived fields.
// The spec parameter provides the base file node fields, and pc is an optional
// read-only parser context. It returns a file node with ID and context fields populated.
func PrepareFileNode(spec FileNodeSpec, pc *ParserContext) *Node {
	spec.FilePath = NormalizePhysicalPath(spec.FilePath)
	spec.Name = NormalizePhysicalPath(spec.Name)
	node := &Node{
		Kind:      KindFile,
		Name:      spec.Name,
		FilePath:  spec.FilePath,
		StartLine: positiveOrDefault(spec.StartLine, 1),
		StartCol:  spec.StartCol,
		EndLine:   spec.EndLine,
		EndCol:    spec.EndCol,
		Language:  spec.Language,
		PkgName:   spec.PkgName,
	}
	ApplyParserContextToNode(node, pc)
	node.ID = ToNodeIDWithContext(ToNode{
		NodeKind:   node.Kind,
		Name:       node.Name,
		FilePath:   node.FilePath,
		StartLine:  node.StartLine,
		StartCol:   node.StartCol,
		Language:   node.Language,
		PkgName:    node.PkgName,
		IsResolved: true,
	}, pc)
	node.UpdateQualName(node.Name, node.Kind)
	return node
}

func positiveOrDefault(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}
