package basetypes

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// encodeToNode encodes a ToNode into the unified format.
func (t ToNode) encodeToNode() string {
	var b canonicalIDWriter
	t.writeCanonicalID(&b)
	return b.builder.String()
}

// writeCanonicalID shares the exact field order and omission rules with canonical validation.
func (t ToNode) writeCanonicalID(b *canonicalIDWriter) {
	if t.IsResolved {
		b.appendString(strings.TrimSuffix(ResolvedNodePrefix, "::"))
	} else {
		b.appendString(strings.TrimSuffix(UnresolvedNodePrefix, "::"))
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
	writeMustField(b, string(t.NodeKind))
	writeMustField(b, t.Name)
	writeMustField(b, filepath)
	writeMustField(b, strconv.Itoa(line))
	writeMustField(b, strconv.Itoa(col))

	if t.QualName != "" {
		writeOptionField(b, QualNameMark, t.QualName)
	}
	if t.PkgName != "" {
		writeOptionField(b, PkgNameMark, t.PkgName)
	}
	if t.SystemLayer != SystemLayerNone {
		writeOptionField(b, SystemLayerMark, string(t.SystemLayer))
	}
	if t.ScopeID != "" {
		writeOptionField(b, ScopeIDMark, t.ScopeID)
	}
	if t.TypeName != "" {
		writeOptionField(b, TypeNameMark, t.TypeName)
	}
	if t.Method != "" {
		writeOptionField(b, MethodMark, t.Method)
	}
	if t.ImportType != "" {
		writeOptionField(b, ImportTypeMark, t.ImportType)
	}
	if t.Language != "" {
		writeOptionField(b, LanguageMark, t.Language)
	}
	if t.Ecosys != "" {
		writeOptionField(b, EcosysMark, t.Ecosys)
	}
	if t.PosIndex > 0 {
		writeOptionField(b, PosIndexMark, strconv.Itoa(t.PosIndex))
	}
	if t.ArgCount != nil {
		writeOptionField(b, ArgCountMark, t.ArgCount.String())
	}
	if t.Alias != "" {
		writeOptionField(b, AliasMark, t.Alias)
	}
	if t.Version != "" {
		writeOptionField(b, VersionMark, t.Version)
	}
}

// ifElse returns the non-empty string, or the fallback value otherwise.
func ifElse(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}

// writeMustField appends one encoded positional field to a ToNode ID.
func writeMustField(b *canonicalIDWriter, value string) {
	b.appendString("::[")
	b.appendString(encodeField(value))
	b.appendByte(']')
}

// writeOptionField appends one encoded named field to a ToNode ID.
func writeOptionField(b *canonicalIDWriter, key, value string) {
	b.appendString("::[")
	b.appendString(key)
	b.appendByte(':')
	b.appendString(encodeField(value))
	b.appendByte(']')
}

var (
	errInvalidToNodeField = errors.New("invalid ToNode field")
	errInvalidToNodeID    = errors.New("invalid ToNode ID")
)

// decodeToNodeID parses a unified ToNode ID and reports malformed fields.
func decodeToNodeID(id string) (ToNode, error) {
	s := id

	isResolved := strings.HasPrefix(s, ResolvedNodePrefix)
	if !isResolved && !strings.HasPrefix(s, UnresolvedNodePrefix) {
		return ToNode{}, errInvalidToNodeID
	}

	body := s[strings.Index(s, "::")+2:]
	parts := bracketFieldIterator{source: body}
	baseFields := [5]string{}
	for i := range baseFields {
		part, ok := parts.next()
		if !ok {
			return ToNode{}, errInvalidToNodeID
		}
		baseFields[i] = part
	}

	tn := ToNode{ID: id, IsResolved: isResolved}
	for i := range baseFields {
		var err error
		baseFields[i], err = decodeField(baseFields[i])
		if err != nil {
			return ToNode{}, err
		}
	}
	tn.NodeKind = NodeKind(baseFields[0])
	tn.Name = baseFields[1]
	tn.FilePath = baseFields[2]
	tn.StartLine, _ = parseInt(baseFields[3])
	tn.StartCol, _ = parseInt(baseFields[4])

	for part, ok := parts.next(); ok; part, ok = parts.next() {
		content, err := decodeField(part)
		if err != nil {
			return ToNode{}, err
		}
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
			return ToNode{}, errInvalidToNodeID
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

	return tn, nil
}

// encodeFiled percent-escapes field content that conflicts with the bracket-aware ID format.
var fieldReplacer = strings.NewReplacer(
	"%", "%25",
	"[", "%5B",
	"]", "%5D",
)

// encodeField percent‑escapes field content that conflicts with the bracket‑aware ID format.
func encodeField(value string) string {
	// Replacer returns the original string when no escaping is needed.
	return fieldReplacer.Replace(value)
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

// decodeField validates a bracketed field and decodes its content.
func decodeField(part string) (string, error) {
	if !isBracketField(part) {
		return "", errInvalidToNodeField
	}
	return url.PathUnescape(extractBracketContent(part))
}

func isBracketField(s string) bool {
	return len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']'
}

// extractBracketContent extracts the content wrapped by [].
// For example, "[function]" -> "function" and "[dep::std::hash::pedersen]" -> "dep::std::hash::pedersen".
func extractBracketContent(part string) string {
	if strings.HasPrefix(part, "[") && strings.HasSuffix(part, "]") {
		return part[1 : len(part)-1]
	}
	return part
}

// bracketFieldIterator scans field boundaries without materializing every part.
type bracketFieldIterator struct {
	source string
	offset int
	done   bool
}

// next returns the next field, including the final empty field, exactly once.
func (fields *bracketFieldIterator) next() (string, bool) {
	if fields.done {
		return "", false
	}
	start := fields.offset
	depth := 0
	for i := start; i < len(fields.source)-1; i++ {
		if fields.source[i] == '[' {
			depth++
		} else if fields.source[i] == ']' {
			if depth > 0 {
				depth--
			}
		} else if fields.source[i] == ':' && fields.source[i+1] == ':' && depth == 0 {
			fields.offset = i + 2
			return fields.source[start:i], true
		}
	}
	fields.done = true
	return fields.source[start:], true
}

// splitBracketAware splits a string on :: while ignoring :: inside [].
func splitBracketAware(s string, n int) []string {
	var parts []string
	fields := bracketFieldIterator{source: s}
	for n <= 0 || len(parts) < n-1 {
		part, ok := fields.next()
		if !ok {
			return parts
		}
		parts = append(parts, part)
		if fields.done {
			return parts
		}
	}
	return append(parts, fields.source[fields.offset:])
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
