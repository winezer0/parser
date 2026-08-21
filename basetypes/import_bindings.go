package basetypes

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// BuildImportBindingFacts combines explicit parser facts with the legacy
// single-edge representation used by languages that have not yet introduced
// an explicit binding emitter. Explicit facts win when both representations
// describe the same source binding, while missing explicit facts are retained
// from the edge representation.
func BuildImportBindingFacts(edges []*Edge, explicit []ImportBindingFact) ([]ImportBindingFact, error) {
	derived := make([]ImportBindingFact, 0)
	allowSummary := len(explicit) == 0
	memberGroups := make(map[string]struct{})
	for _, edge := range edges {
		if edge == nil || edge.Kind != EdgeImports || isNonBindingImportEdge(edge) {
			continue
		}
		path, imported := importBindingTarget(edge)
		if path == "" {
			continue
		}
		if edge.Alias != "" || imported != path || hasImportBindingMetadata(edge) {
			memberGroups[importBindingGroupKey(edge, path)] = struct{}{}
		}
	}
	for _, edge := range edges {
		if edge == nil || edge.Kind != EdgeImports {
			continue
		}
		if isNonBindingImportEdge(edge) {
			continue
		}
		path, imported := importBindingTarget(edge)
		if path == "" {
			continue
		}
		isSummary := edge.Alias == "" && imported == path && !hasImportBindingMetadata(edge)
		if isSummary && (!allowSummary || hasImportBindingGroup(memberGroups, edge, path)) {
			continue
		}
		local := edge.Alias
		if local == "" {
			local = imported
		}
		if local == "" {
			local = importPathLeaf(path)
		}
		if local == path {
			local = importPathLeaf(path)
		}
		if local == "" {
			continue
		}
		if imported == "" {
			imported = local
		}
		line, col, kind, source, confidence := importBindingMetadata(edge)
		derived = append(derived, ImportBindingFact{
			ImportPath: path, LocalName: local, ImportedName: imported,
			StartLine: line, StartCol: col, BindingKind: kind,
			ResolutionSource: source, Confidence: confidence,
		})
	}
	return normalizeImportBindingFacts(mergeImportBindingFacts(explicit, derived))
}

func importBindingGroupKey(edge *Edge, path string) string {
	return fmt.Sprintf("%s:%d:%s", edge.SourceFile, edge.Line, path)
}

func hasImportBindingGroup(groups map[string]struct{}, edge *Edge, path string) bool {
	_, ok := groups[importBindingGroupKey(edge, path)]
	return ok
}

func hasImportBindingMetadata(edge *Edge) bool {
	if edge == nil || edge.Meta == nil {
		return false
	}
	_, hasPath := edge.Meta[MetaImportPath]
	_, hasName := edge.Meta[MetaImportedName]
	return hasPath || hasName
}

func mergeImportBindingFacts(explicit, derived []ImportBindingFact) []ImportBindingFact {
	if len(explicit) == 0 {
		return derived
	}
	merged := append([]ImportBindingFact(nil), explicit...)
	seen := make(map[string]int, len(explicit))
	for i, fact := range explicit {
		seen[importBindingFactMergeKey(fact)] = i
	}
	for _, fact := range derived {
		key := importBindingFactMergeKey(fact)
		if index, ok := seen[key]; ok {
			if merged[index].StartCol == 0 && fact.StartCol != 0 {
				merged[index].StartCol = fact.StartCol
			}
			continue
		}
		seen[key] = len(merged)
		merged = append(merged, fact)
	}
	return merged
}

func importBindingFactMergeKey(fact ImportBindingFact) string {
	return fmt.Sprintf("%d:%s:%s", fact.StartLine, fact.ImportPath, fact.LocalName)
}

func importBindingTarget(edge *Edge) (string, string) {
	to := ParseToNode(edge.To)
	path, imported := to.PkgName, to.Name
	if edge.Meta != nil {
		if value, ok := edge.Meta[MetaImportPath].(string); ok && value != "" {
			path = value
		}
		if value, ok := edge.Meta[MetaImportedName].(string); ok && value != "" {
			imported = value
		}
	}
	return path, imported
}

func importBindingMetadata(edge *Edge) (line, col int, kind, source, confidence string) {
	line = edge.Line
	kind = ImportBindingKindParser
	source = ImportBindingSourceParserHeuristic
	confidence = ImportBindingConfidenceExact
	if edge.Meta == nil {
		return
	}
	if value, ok := edge.Meta[MetaImportStartCol].(int); ok {
		col = value
	}
	if value, ok := edge.Meta[MetaBindingKind].(string); ok && value != "" {
		kind = value
	}
	if value, ok := edge.Meta[MetaBindingSource].(string); ok && value != "" {
		source = value
	}
	if value, ok := edge.Meta[MetaBindingConfidence].(string); ok && value != "" {
		confidence = value
	}
	return
}

func isNonBindingImportEdge(edge *Edge) bool {
	if edge == nil || edge.Meta == nil {
		return false
	}
	kind, _ := edge.Meta[MetaBindingKind].(string)
	switch kind {
	case ImportBindingKindSideEffect, ImportBindingKindDynamic, ImportBindingKindWildcard, ImportBindingKindReExport:
		return true
	default:
		return false
	}
}

func normalizeImportBindingFacts(facts []ImportBindingFact) ([]ImportBindingFact, error) {
	valid := make([]ImportBindingFact, 0, len(facts))
	for _, fact := range facts {
		fact.ImportPath = strings.TrimSpace(fact.ImportPath)
		fact.LocalName = strings.TrimSpace(fact.LocalName)
		fact.ImportedName = strings.TrimSpace(fact.ImportedName)
		if fact.ImportPath == "" || fact.LocalName == "" || fact.ImportedName == "" {
			return nil, fmt.Errorf("import binding: import path, local name, and imported name are required")
		}
		if fact.BindingKind == "" {
			fact.BindingKind = ImportBindingKindParser
		}
		if fact.ResolutionSource == "" {
			fact.ResolutionSource = ImportBindingSourceParserHeuristic
		}
		if fact.Confidence == "" {
			fact.Confidence = ImportBindingConfidenceExact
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
	out := make([]ImportBindingFact, 0, len(valid))
	byLocal := make(map[string]ImportBindingFact)
	for _, fact := range valid {
		identity := fact.ImportPath + "\x00" + fact.LocalName + "\x00" + fact.ImportedName + "\x00" + fmt.Sprintf("%d:%d", fact.StartLine, fact.StartCol)
		if _, ok := seen[identity]; ok {
			continue
		}
		seen[identity] = struct{}{}
		localKey := fmt.Sprintf("%d:%d:%s", fact.StartLine, fact.StartCol, fact.LocalName)
		if prior, exists := byLocal[localKey]; exists && (prior.ImportPath != fact.ImportPath || prior.ImportedName != fact.ImportedName) {
			return nil, fmt.Errorf("import binding conflict: local name %q maps to both %s/%s and %s/%s", fact.LocalName, prior.ImportPath, prior.ImportedName, fact.ImportPath, fact.ImportedName)
		}
		byLocal[localKey] = fact
		out = append(out, fact)
	}
	ordinals := make(map[string]int)
	for i := range out {
		location := fmt.Sprintf("%d:%d", out[i].StartLine, out[i].StartCol)
		out[i].BindingOrdinal = ordinals[location]
		ordinals[location]++
	}
	return out, nil
}

func importPathLeaf(path string) string {
	path = strings.TrimSuffix(filepath.Base(strings.ReplaceAll(path, ".", "/")), filepath.Ext(path))
	return path
}
