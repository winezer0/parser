package basetypes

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
