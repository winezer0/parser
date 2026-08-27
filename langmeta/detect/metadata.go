package detect

import (
	"sort"
	"strings"
)

// NormalizeLanguage converts a language alias to the canonical langmeta name.
func NormalizeLanguage(language string) string {
	normalized := strings.ToLower(strings.TrimSpace(language))
	if canonical, ok := languageAliases[normalized]; ok {
		return canonical
	}
	return normalized
}

// Extensions returns extensions for a canonical language; an empty language returns all known extensions.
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

// MatchesLanguage reports whether a detected language matches an allowed name or alias.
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
