package detect

import (
	"sort"
	"strings"
)

// NormalizeLanguage 将语言别名转换为 langmeta 使用的规范名称。
func NormalizeLanguage(language string) string {
	normalized := strings.ToLower(strings.TrimSpace(language))
	if canonical, ok := languageAliases[normalized]; ok {
		return canonical
	}
	return normalized
}

// Extensions 返回规范语言对应的扩展名；空语言返回全部已知扩展名。
func Extensions(language string) []string {
	canonical := NormalizeLanguage(language)
	seen := make(map[string]struct{})
	for extension, detectedLanguage := range extToLang {
		if canonical == "" || detectedLanguage == canonical {
			seen[extension] = struct{}{}
		}
	}
	if canonical == "" {
		for _, extensions := range sharedExtensions {
			addExtensions(seen, extensions)
		}
	} else {
		addExtensions(seen, sharedExtensions[canonical])
	}
	result := make([]string, 0, len(seen))
	for extension := range seen {
		result = append(result, extension)
	}
	sort.Strings(result)
	return result
}

// MatchesLanguage 判断检测结果是否匹配允许的语言名称或别名。
func MatchesLanguage(detected string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	canonical := NormalizeLanguage(detected)
	for _, language := range allowed {
		if NormalizeLanguage(language) == canonical {
			return true
		}
	}
	return false
}

func addExtensions(target map[string]struct{}, extensions []string) {
	for _, extension := range extensions {
		target[extension] = struct{}{}
	}
}
