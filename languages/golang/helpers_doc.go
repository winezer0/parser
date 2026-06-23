package golang

import "strings"

const (
	// VisibilityPublic 公开访问
	VisibilityPublic = "public"
	// VisibilityPrivate 私有访问
	VisibilityPrivate = "private"
)

// docCommentLang 文档注释语言类型
type docCommentLang int

const (
	// DocLangSlashSlash // 风格注释
	DocLangSlashSlash docCommentLang = iota
	// DocLangBlockStar /* 风格注释
	DocLangBlockStar
)

// ExtractDocAbove 从源码中提取指定行上方的文档注释
func ExtractDocAbove(src []byte, startRow0 int, lang docCommentLang) string {
	lines := strings.Split(string(src), "\n")
	if startRow0 <= 0 || startRow0 > len(lines) {
		return ""
	}
	var docLines []string
	for i := startRow0 - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			break
		}
		switch lang {
		case DocLangSlashSlash:
			if strings.HasPrefix(line, "//") {
				content := strings.TrimPrefix(line, "//")
				content = strings.TrimSpace(content)
				docLines = append([]string{content}, docLines...)
			} else {
				return ""
			}
		case DocLangBlockStar:
			if strings.HasPrefix(line, "*/") && i == startRow0-1 {
				continue
			}
			if strings.HasSuffix(line, "*/") || strings.Contains(line, "*/") {
				return ""
			}
			if strings.HasPrefix(line, "/*") || strings.HasPrefix(line, "*") {
				content := strings.TrimPrefix(line, "/*")
				content = strings.TrimPrefix(content, "*")
				content = strings.TrimSpace(content)
				docLines = append([]string{content}, docLines...)
			} else {
				return ""
			}
		}
	}
	if len(docLines) == 0 {
		return ""
	}
	doc := strings.Join(docLines, "\n")
	if len(doc) > 500 {
		doc = doc[:500]
	}
	return doc
}

// VisibilityByCase 根据命名约定判断可见性
// Go: 大写开头为公开，小写开头为私有
func VisibilityByCase(name string) string {
	if name == "" {
		return VisibilityPrivate
	}
	first := name[0]
	if first >= 'A' && first <= 'Z' {
		return VisibilityPublic
	}
	return VisibilityPrivate
}

// VisibilityByUnderscore 根据下划线前缀判断可见性
func VisibilityByUnderscore(name string) string {
	if strings.HasPrefix(name, "_") {
		return VisibilityPrivate
	}
	return VisibilityPublic
}
