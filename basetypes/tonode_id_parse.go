package basetypes

import "strings"

// ParseToNode 从字符串解析 ToNode（统一格式）
// 解析规则：
//   - 空字符串 → 空 ToNode
//   - NODE:: / UNRS:: 开头 → 统一格式解析
//   - 其余 → 空 ToNode（非统一格式，已不再产生）
func ParseToNode(to string) ToNode {
	s := to
	if s == "" {
		return ToNode{}
	}

	if strings.HasPrefix(s, ResolvedNodePrefix) || strings.HasPrefix(s, UnifiedUnresolvedMarker) {
		tn := ParseUnifiedNodeID(to)
		if tn.Name != "" || tn.NodeKind != "" || tn.FilePath != "" {
			return tn
		}
	}
	return ToNode{}
}

// ParseUnifiedNodeID 从统一格式解析 ToNode
// 先尝试解析为统一格式，失败返回空 ToNode（调用方可回退到旧格式解析）
func ParseUnifiedNodeID(id string) ToNode {
	s := id

	isResolved := strings.HasPrefix(s, ResolvedNodePrefix)
	if !isResolved && !strings.HasPrefix(s, UnifiedUnresolvedMarker) {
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
	tn.StartLine = intValOrZero(extractBracketContent(parts[3]))
	tn.StartCol = intValOrZero(extractBracketContent(parts[4]))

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
		case "QualName":
			tn.QualName = valStr
		case "Package":
			tn.Package = valStr
		case "TypeName":
			tn.TypeName = valStr
		case "Method":
			tn.Method = valStr
		case "OwnerID":
			tn.OwnerID = valStr
		case "Service":
			tn.Service = valStr
		case "ImportType":
			tn.ImportType = valStr
		case "ImportPath":
			tn.ImportPath = valStr
		case "Language":
			tn.Language = valStr
		case "RepoPrefix":
			tn.RepoPrefix = valStr
		case "PosIndex":
			tn.PosIndex = intValOrZero(valStr)
		case "ScopeStart":
			tn.ScopeStart = intValOrZero(valStr)
		case "ArgCount":
			if n := intValOrZero(valStr); valStr != "" {
				tn.ArgCount = &n
			}
		case "Alias":
			tn.Alias = valStr
		}
	}

	return tn
}

// extractBracketContent 提取 [] 包裹的内容
// 例如："[function]" -> "function", "[dep::std::hash::pedersen]" -> "dep::std::hash::pedersen"
func extractBracketContent(part string) string {
	if strings.HasPrefix(part, "[") && strings.HasSuffix(part, "]") {
		return part[1 : len(part)-1]
	}
	return part
}

// splitBracketAware 按 :: 分割字符串，但忽略 [] 内的 ::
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

// intValOrZero 解析括号内容为 int，失败返回 0
func intValOrZero(s string) int {
	n, _ := parseInt(s)
	return n
}

// parseInt 解析字符串为 int
func parseInt(s string) (int, bool) {
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}
