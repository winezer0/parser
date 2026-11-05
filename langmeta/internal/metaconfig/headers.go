package metaconfig

import (
	"fmt"
	"path"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

const invalidHeaderBinding = "%s has an invalid or duplicate catalog header binding"

// HeaderSpec maps one exact public header to its catalog package and namespace.
type HeaderSpec struct {
	Path      string `yaml:"path"`
	Package   string `yaml:"package"`
	Namespace string `yaml:"namespace"`
}

// HeaderBindings validates finite C/C++ header identities without guessing namespace spellings.
func (catalog SymbolCatalog) HeaderBindings(language string) ([]HeaderSpec, error) {
	seen := map[string]bool{}
	result := make([]HeaderSpec, 0, len(catalog.Headers))
	for _, header := range catalog.Headers {
		if language != basetypes.LanguageC && language != basetypes.LanguageCpp || header.Path == "" || header.Path == "." || header.Path != strings.TrimSpace(header.Path) || path.Clean(header.Path) != header.Path || path.IsAbs(header.Path) || strings.ContainsAny(header.Path, "\\:") || strings.HasPrefix(header.Path, "../") || strings.TrimSpace(header.Package) == "" || header.Package != strings.TrimSpace(header.Package) || strings.TrimSpace(header.Namespace) == "" || header.Namespace != strings.TrimSpace(header.Namespace) || seen[header.Path] {
			return nil, fmt.Errorf(invalidHeaderBinding, language)
		}
		seen[header.Path] = true
		result = append(result, header)
	}
	return result, nil
}
