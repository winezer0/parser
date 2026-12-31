package basetypes

const (
	QualNameMark    = "QualName"
	PkgNameMark     = "PkgName"
	ScopeIDMark     = "ScopeID"
	TypeNameMark    = "TypeName"
	MethodMark      = "Method"
	ImportTypeMark  = "ImportType"
	LanguageMark    = "Language"
	EcosysMark      = "Ecosys"
	PosIndexMark    = "PosIndex"
	ArgCountMark    = "ArgCount"
	AliasMark       = "Alias"
	VersionMark     = "Version"
	SystemLayerMark = "SystemLayer"
)

// ToNodeID encodes a ToNode into the unified format.
func (t ToNode) ToNodeID() string {
	if t.ID != "" {
		if t.IsResolved && isCanonicalID(t.ID) {
			return t.ID
		}
		if _, err := ParseNativeID(t.ID); err == nil {
			if t.IsResolved && t.NodeKind == "" && t.Name == "" && t.QualName == "" && t.Method == "" {
				return t.ID
			}
			if t.NativeNodeID() == t.ID {
				return t.ID
			}
		}
	}
	return t.InitToNodeID()
}

// InitToNodeID initializes a ToNode as a unified-format ID.
func (t ToNode) InitToNodeID() string {
	t.ID = t.encodeToNode()
	return t.ID
}

// UnresolvedSymbolKey returns a location-independent key for unresolved target aggregation.
func UnresolvedSymbolKey(target ToNode) string {
	target.ID = ""
	target.IsResolved = false
	target.FilePath = ""
	target.StartLine = 0
	target.StartCol = 0
	return target.InitToNodeID()
}

// RescopeToNodeID rebuilds a canonical ToNode ID with a new scope while
// preserving every extension encoded in the original ID, including Method,
// ImportType, Alias, and Version. Non-canonical IDs return an empty string.
func RescopeToNodeID(id, scopeID string) string {
	toNode := ToNodeFromID(id)
	if toNode.ID == "" {
		return ""
	}
	toNode.ID = ""
	toNode.ScopeID = scopeID
	return toNode.InitToNodeID()
}

// isCanonicalID verifies canonical form with the shared encoding rules.
func isCanonicalID(id string) bool {
	_, err := decodeCanonicalToNodeID(id)
	return err == nil
}

// ToNodeFromID parses a ToNode from a string in unified format.
// Parsing rules:
//   - Empty string -> empty ToNode
//   - Starts with NODE:: or UNRS:: -> parse as unified format
//   - Anything else -> empty ToNode because non-unified formats are no longer produced
func ToNodeFromID(id string) ToNode {
	node, err := decodeCanonicalToNodeID(id)
	if err != nil {
		return ToNode{}
	}
	return node
}

// decodeCanonicalToNodeID parses a unified ToNode ID and reports malformed fields.
func decodeCanonicalToNodeID(id string) (ToNode, error) {
	node, err := decodeToNodeID(id)
	if err != nil || !node.matchesCanonicalID(id) {
		return ToNode{}, errInvalidToNodeID
	}
	return node, nil
}
