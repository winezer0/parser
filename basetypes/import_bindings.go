package basetypes

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// BuildImportBindingFacts combines explicit parser facts with the legacy
// single-edge representation used by languages that have not yet introduced
// an explicit binding emitter. The compatibility adapter only reads Edge
// identity fields; import binding metadata is intentionally not read.
func BuildImportBindingFacts(edges []*Edge, explicit []ImportBindingFact) ([]ImportBindingFact, error) {
	if len(explicit) > 0 {
		return normalizeImportBindingFacts(explicit)
	}
	facts := append([]ImportBindingFact(nil), explicit...)
	for _, edge := range edges {
		if edge == nil || edge.Kind != EdgeImports {
			continue
		}
		path, imported := importBindingTarget(edge)
		if path == "" {
			continue
		}
		local := edge.Alias
		if local == "" {
			local = imported
		}
		if local == "" || local == path {
			local = importPathLeaf(path)
		}
		if local == "" {
			continue
		}
		if imported == "" {
			imported = local
		}
		line, col, kind, source, confidence := importBindingMetadata(edge)
		facts = append(facts, ImportBindingFact{
			ImportPath: path, LocalName: local, ImportedName: imported,
			StartLine: line, StartCol: col, BindingKind: kind,
			ResolutionSource: source, Confidence: confidence,
		})
	}
	return normalizeImportBindingFacts(facts)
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
	seen := make(map[string]ImportBindingFact, len(valid))
	for i := range valid {
		fact := &valid[i]
		location := fmt.Sprintf("%d:%d", fact.StartLine, fact.StartCol)
		ordinal := 0
		for j := 0; j < i; j++ {
			if valid[j].StartLine == fact.StartLine && valid[j].StartCol == fact.StartCol {
				ordinal++
			}
		}
		fact.BindingOrdinal = ordinal
		identity := fact.ImportPath + "\x00" + fact.LocalName + "\x00" + fact.ImportedName + "\x00" + location
		if existing, ok := seen[identity]; ok {
			if existing.BindingKind == fact.BindingKind && existing.ResolutionSource == fact.ResolutionSource && existing.Confidence == fact.Confidence {
				continue
			}
			continue
		}
		seen[identity] = *fact
	}
	// Rebuild the output after identity de-duplication while checking local-name conflicts.
	out := make([]ImportBindingFact, 0, len(seen))
	byLocal := make(map[string]ImportBindingFact)
	for _, fact := range valid {
		identity := fact.ImportPath + "\x00" + fact.LocalName + "\x00" + fact.ImportedName + "\x00" + fmt.Sprintf("%d:%d", fact.StartLine, fact.StartCol)
		canonical, ok := seen[identity]
		if !ok || canonical != fact {
			continue
		}
		localKey := fmt.Sprintf("%d:%d:%s", fact.StartLine, fact.StartCol, fact.LocalName)
		if prior, exists := byLocal[localKey]; exists && (prior.ImportPath != fact.ImportPath || prior.ImportedName != fact.ImportedName) {
			return nil, fmt.Errorf("import binding conflict: local name %q maps to both %s/%s and %s/%s", fact.LocalName, prior.ImportPath, prior.ImportedName, fact.ImportPath, fact.ImportedName)
		}
		byLocal[localKey] = fact
		out = append(out, fact)
		delete(seen, identity)
	}
	return out, nil
}

func importPathLeaf(path string) string {
	path = strings.TrimSuffix(filepath.Base(strings.ReplaceAll(path, ".", "/")), filepath.Ext(path))
	return path
}
