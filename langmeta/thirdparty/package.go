// Package thirdparty provides common-package classification for third-party
// dependencies.
package thirdparty

import (
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"sync"

	"github.com/winezer0/parser/langmeta/internal/matcher"

	"github.com/winezer0/parser/contenthash"
)

var packageRules = map[string]matcher.RuleSet{}

// PackageRulesVersion identifies the embedded common-package rule set.
const PackageRulesVersion = 3

var (
	packageRulesFingerprintOnce sync.Once
	packageRulesFingerprint     string
)

// IsCommonPackage reports whether packagePath is a known common third-party package.
func IsCommonPackage(language, packagePath string) bool {
	language = strings.TrimSpace(language)
	packagePath = strings.TrimSpace(packagePath)
	if language == "" || packagePath == "" {
		return false
	}
	rules, ok := packageRules[language]
	return ok && rules.Match(packagePath)
}

// PackageRulesFingerprint returns the stable identity of package classification rules.
func PackageRulesFingerprint() string {
	packageRulesFingerprintOnce.Do(func() {
		languages := make([]string, 0, len(packageRules))
		for language := range packageRules {
			languages = append(languages, language)
		}
		sort.Strings(languages)

		entries := make([]packageRulesFingerprintEntry, 0, len(languages))
		for _, language := range languages {
			rules := packageRules[language]
			normalization := rules.Normalization
			if normalization == "" {
				normalization = matcher.NormalizeIdentity
			}
			separators := rules.Separators
			if separators == "" {
				separators = matcher.DefaultSeparators
			}
			patterns := append([]matcher.PackageRule(nil), rules.Rules...)
			sort.Slice(patterns, func(i, j int) bool {
				if patterns[i].Pattern != patterns[j].Pattern {
					return patterns[i].Pattern < patterns[j].Pattern
				}
				return patterns[i].Mode < patterns[j].Mode
			})
			entries = append(entries, packageRulesFingerprintEntry{Language: language, Normalization: normalization, Separators: separators, Rules: patterns})
		}
		payload, err := json.Marshal(entries)
		if err != nil {
			packageRulesFingerprint = "unavailable"
			return
		}
		digest := contenthash.Sum256(payload)
		packageRulesFingerprint = hex.EncodeToString(digest[:])
	})
	return packageRulesFingerprint
}

type packageRulesFingerprintEntry struct {
	Language      string                `json:"language"`
	Normalization matcher.Normalization `json:"normalization"`
	Separators    string                `json:"separators"`
	Rules         []matcher.PackageRule `json:"rules"`
}
