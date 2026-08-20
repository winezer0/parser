package basetypes

import (
	"fmt"
	"strings"
)

const (
	QualNameMark     = "QualName"
	PkgNameMark      = "PkgName"
	ScopeIDMark      = "ScopeID"
	TypeNameMark     = "TypeName"
	MethodMark       = "Method"
	ImportTypeMark   = "ImportType"
	LanguageMark     = "Language"
	EcosysMark       = "Ecosys"
	PosIndexMark     = "PosIndex"
	ArgCountMark     = "ArgCount"
	AliasMark        = "Alias"
	VersionMark      = "Version"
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
		AliasMark, VersionMark:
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
