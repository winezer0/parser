package imports

import (
	"fmt"
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// UniqueImportBindingForLocalName returns the only binding for a file-local
// import name. Conflicting bindings remain unresolved instead of selecting an
// input-order-dependent target.
func UniqueImportBindingForLocalName(facts []basetypes.ImportBindingFact, localName string) (basetypes.ImportBindingFact, bool) {
	localName = strings.TrimSpace(localName)
	if localName == "" {
		return basetypes.ImportBindingFact{}, false
	}
	var found basetypes.ImportBindingFact
	for _, binding := range facts {
		if binding.LocalName != localName {
			continue
		}
		if found.LocalName != "" && (found.ImportPath != binding.ImportPath || found.ImportedName != binding.ImportedName || found.DeclaredPackageName != binding.DeclaredPackageName) {
			return basetypes.ImportBindingFact{}, false
		}
		found = binding
	}
	return found, found.LocalName != ""
}

// NormalizeImportBindingFacts validates and assigns deterministic ordinals to parser-owned facts.
// Import binding facts must be emitted by the language extractor; edge metadata is not a fallback source.
func NormalizeImportBindingFacts(filePath string, facts []basetypes.ImportBindingFact) ([]basetypes.ImportBindingFact, error) {
	if len(facts) > 0 && strings.TrimSpace(filePath) == "" {
		return nil, fmt.Errorf("import binding: file path is required for site identity")
	}
	valid := make([]basetypes.ImportBindingFact, 0, len(facts))
	for _, fact := range facts {
		fact.RawImportPath = strings.TrimSpace(fact.RawImportPath)
		fact.ImportPath = strings.TrimSpace(fact.ImportPath)
		fact.LocalName = strings.TrimSpace(fact.LocalName)
		fact.ImportedName = strings.TrimSpace(fact.ImportedName)
		fact.ExportedName = strings.TrimSpace(fact.ExportedName)
		fact.DeclaredPackageName = strings.TrimSpace(fact.DeclaredPackageName)
		if !basetypes.IsImportBindingKind(fact.BindingKind) {
			return nil, fmt.Errorf("import binding: unsupported binding kind %q", fact.BindingKind)
		}
		if fact.BindingKind != basetypes.ImportBindingKindDynamic && fact.ImportPath == "" {
			return nil, fmt.Errorf("import binding: import path is required for %s", fact.BindingKind)
		}
		if fact.BindingKind != basetypes.ImportBindingKindDynamic && fact.RawImportPath == "" {
			return nil, fmt.Errorf("import binding: raw import path is required for %s", fact.BindingKind)
		}
		if fact.BindingKind != basetypes.ImportBindingKindDynamic && !basetypes.IsCodeUnitKind(fact.UnitHint.UnitKind) {
			return nil, fmt.Errorf("import binding: valid unit hint kind is required for %s", fact.BindingKind)
		}
		if fact.BindingKind == basetypes.ImportBindingKindDynamic && fact.ImportPath == "" && fact.RawImportPath == "" {
			return nil, fmt.Errorf("import binding: dynamic import requires raw import path")
		}
		if importBindingFactRequiresLocalName(fact.BindingKind) && fact.LocalName == "" {
			return nil, fmt.Errorf("import binding: local name is required for %s", fact.BindingKind)
		}
		if fact.ResolutionSource == "" {
			fact.ResolutionSource = basetypes.ImportBindingSourceParserHeuristic
		}
		if fact.Origin == "" {
			fact.Origin = basetypes.OriginASTResolved
		}
		if strings.TrimSpace(fact.ImportSiteID) == "" {
			fact.ImportSiteID = basetypes.BuildImportSiteID(fact.ResolutionSource, filePath, fact.StartLine, fact.StartCol)
		}
		valid = append(valid, fact)
	}
	sort.SliceStable(valid, func(i, j int) bool {
		left, right := valid[i], valid[j]
		if left.StartLine != right.StartLine {
			return left.StartLine < right.StartLine
		}
		if left.StartCol != right.StartCol {
			return left.StartCol < right.StartCol
		}
		if left.LocalName != right.LocalName {
			return left.LocalName < right.LocalName
		}
		if left.ImportPath != right.ImportPath {
			return left.ImportPath < right.ImportPath
		}
		return left.ImportedName < right.ImportedName
	})
	seen := make(map[string]struct{}, len(valid))
	result := make([]basetypes.ImportBindingFact, 0, len(valid))
	byLocal := make(map[string]basetypes.ImportBindingFact)
	for _, fact := range valid {
		identity := fact.ImportSiteID + "\x00" + fact.RawImportPath + "\x00" + fact.ImportPath + "\x00" + fact.LocalName + "\x00" + fact.ImportedName + "\x00" + fact.ExportedName + "\x00" + fact.DeclaredPackageName
		if _, ok := seen[identity]; ok {
			continue
		}
		seen[identity] = struct{}{}
		localKey := fmt.Sprintf("%d:%d:%s", fact.StartLine, fact.StartCol, fact.LocalName)
		if fact.LocalName == "" {
			result = append(result, fact)
			continue
		}
		if prior, exists := byLocal[localKey]; exists && (prior.ImportPath != fact.ImportPath || prior.ImportedName != fact.ImportedName || prior.DeclaredPackageName != fact.DeclaredPackageName) {
			return nil, fmt.Errorf("import binding conflict: local name %q maps to both %s/%s and %s/%s", fact.LocalName, prior.ImportPath, prior.ImportedName, fact.ImportPath, fact.ImportedName)
		}
		byLocal[localKey] = fact
		result = append(result, fact)
	}
	ordinals := make(map[string]int)
	for i := range result {
		location := fmt.Sprintf("%d:%d", result[i].StartLine, result[i].StartCol)
		result[i].BindingOrdinal = ordinals[location]
		ordinals[location]++
	}
	return result, nil
}

func importBindingFactRequiresLocalName(kind string) bool {
	switch kind {
	case basetypes.ImportBindingKindPackage, basetypes.ImportBindingKindDefault, basetypes.ImportBindingKindNamed,
		basetypes.ImportBindingKindNamespace, basetypes.ImportBindingKindStaticMember:
		return true
	default:
		return false
	}
}
