package basetypes

import "strings"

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

		switch key {
		case QualNameMark:
			tn.QualName = valStr
		case PkgNameMark:
			tn.PkgName = valStr
		case RepoPrefixMark:
			tn.RepoPrefix = valStr
		case WorkspaceIDMark:
			tn.WorkspaceID = valStr
		case ProjectIDMark:
			tn.ProjectID = valStr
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
