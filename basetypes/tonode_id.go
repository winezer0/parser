package basetypes

import (
	"fmt"
	"strings"
)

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
	if t.IsResolved && t.ID != "" && isCanonicalID(t.ID) {
		return t.ID
	}
	return t.InitID()
}

// isCanonicalID strictly validates whether an ID uses the unified format.
func isCanonicalID(id string) bool {
	if !strings.HasPrefix(id, ResolvedNodePrefix) && !strings.HasPrefix(id, UnresolvedNodePrefix) {
		return false
	}

	segments := splitBracketAware(id, 0)
	if len(segments) < 6 {
		return false
	}

	resolvedPrefix := strings.TrimSuffix(ResolvedNodePrefix, "::")
	unresolvedPrefix := strings.TrimSuffix(UnresolvedNodePrefix, "::")
	if segments[0] != resolvedPrefix && segments[0] != unresolvedPrefix {
		return false
	}

	for i := 1; i <= 5; i++ {
		if !isBracketField(segments[i]) {
			return false
		}
	}
	if !isBaseIDField(segments[1], false) || !isBaseIDField(segments[2], false) || !isBaseIDField(segments[3], false) {
		return false
	}
	if !isBaseIDField(segments[4], true) || !isBaseIDField(segments[5], true) {
		return false
	}

	for i := 6; i < len(segments); i++ {
		if !bracketKeyValue(segments[i]) || !isAllowedIdentityKey(bracketKeyValueName(segments[i])) {
			return false
		}
	}
	return true
}

func isAllowedIdentityKey(key string) bool {
	switch key {
	case QualNameMark, PkgNameMark, ScopeIDMark, TypeNameMark, MethodMark,
		ImportTypeMark, LanguageMark, EcosysMark, PosIndexMark, ArgCountMark,
		AliasMark, VersionMark, SystemLayerMark:
		return true
	default:
		return false
	}
}

func bracketKeyValueName(s string) string {
	inner := s[1 : len(s)-1]
	idx := strings.IndexByte(inner, ':')
	if idx < 0 {
		return ""
	}
	return inner[:idx]
}

func isBracketField(s string) bool {
	return len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']'
}

func isBaseIDField(s string, mustBeInt bool) bool {
	if !isBracketField(s) {
		return false
	}
	content := extractBracketContent(s)
	if mustBeInt {
		_, ok := parseInt(content)
		return ok
	}
	return !strings.Contains(content, "[") && !strings.Contains(content, "]")
}

// bracketKeyValue checks whether a string uses the [Key:Value] format.
func bracketKeyValue(s string) bool {
	if len(s) < 5 || s[0] != '[' || s[len(s)-1] != ']' {
		return false
	}
	inner := s[1 : len(s)-1]
	return strings.Contains(inner, ":")
}

// InitID initializes a ToNode as a unified-format ID.
func (t ToNode) InitID() string {
	t.ID = t.encodeToNode()
	return t.ID
}

// encodeToNode encodes a ToNode into the unified format.
func (t ToNode) encodeToNode() string {
	var b strings.Builder
	if t.IsResolved {
		b.WriteString(ResolvedNodePrefix)
	} else {
		b.WriteString(UnresolvedNodePrefix)
	}

	line := t.StartLine
	col := t.StartCol
	if !t.IsResolved {
		if line == 0 {
			line = -1
		}
		if col == 0 {
			col = -1
		}
	}
	filepath := ifElse(t.FilePath, "")
	fmt.Fprintf(&b, "[%v]::[%s]::[%s]::[%d]::[%d]", t.NodeKind, t.Name, filepath, line, col)

	if t.QualName != "" {
		fmt.Fprintf(&b, "::[%s:%s]", QualNameMark, t.QualName)
	}
	if t.PkgName != "" {
		fmt.Fprintf(&b, "::[%s:%s]", PkgNameMark, t.PkgName)
	}
	if t.SystemLayer != SystemLayerNone {
		fmt.Fprintf(&b, "::[%s:%s]", SystemLayerMark, t.SystemLayer)
	}
	if t.ScopeID != "" {
		fmt.Fprintf(&b, "::[%s:%s]", ScopeIDMark, t.ScopeID)
	}
	if t.TypeName != "" {
		fmt.Fprintf(&b, "::[%s:%s]", TypeNameMark, t.TypeName)
	}
	if t.Method != "" {
		fmt.Fprintf(&b, "::[%s:%s]", MethodMark, t.Method)
	}
	if t.ImportType != "" {
		fmt.Fprintf(&b, "::[%s:%s]", ImportTypeMark, t.ImportType)
	}
	if t.Language != "" {
		fmt.Fprintf(&b, "::[%s:%s]", LanguageMark, t.Language)
	}
	if t.Ecosys != "" {
		fmt.Fprintf(&b, "::[%s:%s]", EcosysMark, t.Ecosys)
	}
	if t.PosIndex > 0 {
		fmt.Fprintf(&b, "::[%s:%d]", PosIndexMark, t.PosIndex)
	}
	if t.ArgCount != nil {
		fmt.Fprintf(&b, "::[%s:%s]", ArgCountMark, t.ArgCount.String())
	}
	if t.Alias != "" {
		fmt.Fprintf(&b, "::[%s:%s]", AliasMark, t.Alias)
	}
	if t.Version != "" {
		fmt.Fprintf(&b, "::[%s:%s]", VersionMark, t.Version)
	}

	return b.String()
}

// ifElse returns the non-empty string, or the fallback value otherwise.
func ifElse(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}

// ParseToNode parses a ToNode from a string in unified format.
// Parsing rules:
//   - Empty string -> empty ToNode
//   - Starts with NODE:: or UNRS:: -> parse as unified format
//   - Anything else -> empty ToNode because non-unified formats are no longer produced
func ParseToNode(to string) ToNode {
	s := to
	if s == "" {
		return ToNode{}
	}

	if strings.HasPrefix(s, ResolvedNodePrefix) || strings.HasPrefix(s, UnresolvedNodePrefix) {
		tn := ParseUnifiedNodeID(to)
		if tn.Name != "" || tn.NodeKind != "" || tn.FilePath != "" {
			return tn
		}
	}
	return ToNode{}
}

// ParseUnifiedNodeID parses a ToNode from the unified format.
// It first attempts unified-format parsing and returns an empty ToNode on failure.
func ParseUnifiedNodeID(id string) ToNode {
	s := id

	isResolved := strings.HasPrefix(s, ResolvedNodePrefix)
	if !isResolved && !strings.HasPrefix(s, UnresolvedNodePrefix) {
		return ToNode{}
	}

	body := s[strings.Index(s, "::")+2:]
	parts := splitBracketAware(body, 0)
	if len(parts) < 5 {
		return ToNode{}
	}

	tn := ToNode{ID: id, IsResolved: isResolved}

	tn.NodeKind = NodeKind(extractBracketContent(parts[0]))
	tn.Name = extractBracketContent(parts[1])
	tn.FilePath = extractBracketContent(parts[2])
	tn.StartLine, _ = parseInt(extractBracketContent(parts[3]))
	tn.StartCol, _ = parseInt(extractBracketContent(parts[4]))

	for i := 5; i < len(parts); i++ {
		content := extractBracketContent(parts[i])
		if content == "" {
			continue
		}
		idx := strings.IndexByte(content, ':')
		if idx < 0 {
			continue
		}
		key := content[:idx]
		valStr := content[idx+1:]
		if !isAllowedIdentityKey(key) {
			return ToNode{}
		}

		switch key {
		case QualNameMark:
			tn.QualName = valStr
		case PkgNameMark:
			tn.PkgName = valStr
		case SystemLayerMark:
			tn.SystemLayer = SystemLayer(valStr)
		case ScopeIDMark:
			tn.ScopeID = valStr
		case TypeNameMark:
			tn.TypeName = valStr
		case MethodMark:
			tn.Method = valStr
		case ImportTypeMark:
			tn.ImportType = valStr
		case LanguageMark:
			tn.Language = valStr
		case EcosysMark:
			tn.Ecosys = valStr
		case PosIndexMark:
			if n, ok := parseInt(valStr); ok {
				tn.PosIndex = n
			}
		case ArgCountMark:
			if arity, err := ParseArityRange(valStr); err == nil {
				tn.ArgCount = &arity
			}
		case AliasMark:
			tn.Alias = valStr
		case VersionMark:
			tn.Version = valStr
		}
	}

	return tn
}

// extractBracketContent extracts the content wrapped by [].
// For example, "[function]" -> "function" and "[dep::std::hash::pedersen]" -> "dep::std::hash::pedersen".
func extractBracketContent(part string) string {
	if strings.HasPrefix(part, "[") && strings.HasSuffix(part, "]") {
		return part[1 : len(part)-1]
	}
	return part
}

// splitBracketAware splits a string on :: while ignoring :: inside [].
func splitBracketAware(s string, n int) []string {
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(s)-1 && (n <= 0 || len(parts) < n-1); i++ {
		if s[i] == '[' {
			depth++
		} else if s[i] == ']' {
			if depth > 0 {
				depth--
			}
		} else if s[i] == ':' && s[i+1] == ':' && depth == 0 {
			parts = append(parts, s[start:i])
			i++
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

// parseInt parses a string into an int and supports negative values.
// It returns (value, success).
func parseInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	negative := false
	idx := 0
	if s[0] == '-' {
		negative = true
		idx = 1
		if len(s) == 1 {
			return 0, false
		}
	}
	var n int
	for ; idx < len(s); idx++ {
		c := s[idx]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	if negative {
		n = -n
	}
	return n, true
}

// RescopeToNodeID rebuilds a canonical ToNode ID with a new scope while
// preserving every extension encoded in the original ID, including Method,
// ImportType, Alias, and Version. Non-canonical IDs return an empty string.
func RescopeToNodeID(id, scopeID string) string {
	toNode := ParseToNode(id)
	if toNode.ID == "" {
		return ""
	}
	toNode.ID = ""
	toNode.ScopeID = scopeID
	return toNode.InitID()
}

// ToNodeFromID restores a ToNode only from the current canonical ID format.
// Non-canonical IDs are rejected instead of being carried through as opaque
// legacy identities.
func ToNodeFromID(id string) ToNode {
	if id == "" {
		return ToNode{}
	}
	if isCanonicalID(id) {
		return ParseUnifiedNodeID(id)
	}
	return ToNode{}
}
