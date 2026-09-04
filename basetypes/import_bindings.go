package basetypes

import (
	"fmt"
	"sort"
	"strings"
)

// UniqueImportBindingForLocalName returns the only binding for a file-local
// import name. Conflicting bindings remain unresolved instead of selecting an
// input-order-dependent target.
func UniqueImportBindingForLocalName(facts []ImportBindingFact, localName string) (ImportBindingFact, bool) {
	localName = strings.TrimSpace(localName)
	if localName == "" {
		return ImportBindingFact{}, false
	}
	var found ImportBindingFact
	for _, binding := range facts {
		if binding.LocalName != localName {
			continue
		}
		if found.LocalName != "" && (found.ImportPath != binding.ImportPath || found.ImportedName != binding.ImportedName || found.DeclaredPackageName != binding.DeclaredPackageName) {
			return ImportBindingFact{}, false
		}
		found = binding
	}
	return found, found.LocalName != ""
}

// NormalizeImportBindingFacts validates and assigns deterministic ordinals to parser-owned facts.
// Import binding facts must be emitted by the language extractor; edge metadata is not a fallback source.
func NormalizeImportBindingFacts(facts []ImportBindingFact) ([]ImportBindingFact, error) {
	valid := make([]ImportBindingFact, 0, len(facts))
	for _, fact := range facts {
		fact.ImportPath = strings.TrimSpace(fact.ImportPath)
		fact.LocalName = strings.TrimSpace(fact.LocalName)
		fact.ImportedName = strings.TrimSpace(fact.ImportedName)
		fact.DeclaredPackageName = strings.TrimSpace(fact.DeclaredPackageName)
		if fact.ImportPath == "" || fact.LocalName == "" {
			return nil, fmt.Errorf("import binding: import path and local name are required")
		}
		if !IsImportBindingKind(fact.BindingKind) {
			return nil, fmt.Errorf("import binding: unsupported binding kind %q", fact.BindingKind)
		}
		if fact.ResolutionSource == "" {
			fact.ResolutionSource = ImportBindingSourceParserHeuristic
		}
		if fact.Origin == "" {
			fact.Origin = OriginASTResolved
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
	result := make([]ImportBindingFact, 0, len(valid))
	byLocal := make(map[string]ImportBindingFact)
	for _, fact := range valid {
		identity := fact.ImportPath + "\x00" + fact.LocalName + "\x00" + fact.ImportedName + "\x00" + fact.DeclaredPackageName + "\x00" + fmt.Sprintf("%d:%d", fact.StartLine, fact.StartCol)
		if _, ok := seen[identity]; ok {
			continue
		}
		seen[identity] = struct{}{}
		localKey := fmt.Sprintf("%d:%d:%s", fact.StartLine, fact.StartCol, fact.LocalName)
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
