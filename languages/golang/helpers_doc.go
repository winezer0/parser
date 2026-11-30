package golang

import (
	"strings"

	"github.com/winezer0/parser/languages/langutils/docs"
)

const goDocMaxBytes = 500

const (
	// VisibilityPublic Public access
	VisibilityPublic = "public"
	// VisibilityPrivate private access
	VisibilityPrivate = "private"
)

// docCommentLang document comment language type
type docCommentLang int

const (
	// DocLangSlashSlash // Style comments
	DocLangSlashSlash docCommentLang = iota
	// DocLangBlockStar /* style comments
	DocLangBlockStar
)

// ExtractDocAbove extracts the documentation comments above the specified line from the source code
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
	return docs.UTF8Prefix(strings.Join(docLines, "\n"), goDocMaxBytes)
}

// VisibilityByCase determines visibility based on naming convention
// Go: starting with uppercase means public, starting with lowercase means private.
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

// VisibilityByUnderscore determines visibility based on the underscore prefix
func VisibilityByUnderscore(name string) string {
	if strings.HasPrefix(name, "_") {
		return VisibilityPrivate
	}
	return VisibilityPublic
}
