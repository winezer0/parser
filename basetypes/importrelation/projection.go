// Package importrelation projects authoritative import bindings into query-only relations.
package importrelation

import (
	"sort"
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// Kind identifies a query-only import relation.
type Kind string

const (
	// KindImport represents one ordinary import site and path.
	KindImport Kind = "imports"
	// KindReExport represents one re-exported symbol binding.
	KindReExport Kind = "re_exports"
	// BindingKindOrdinary identifies an ordinary site-level projection.
	BindingKindOrdinary = "ordinary"
)

// Binding is the storage-neutral input required to project an import relation.
type Binding struct {
	WorkspaceID, RepoPrefix, ProjectID, ScopeID  string
	FilePath, Language, ImportSiteID, ImportPath string
	LocalName, ImportedName, ExportedName        string
	TargetUnitID                                 string
	CandidateUnitIDs                             []string
	BindingKind                                  string
	StartLine, StartCol                          int
	ResolutionState                              basetypes.ResolutionState
}

// Relation is a deterministic query-only view of one import site or re-export binding.
type Relation struct {
	Kind                                         Kind
	WorkspaceID, RepoPrefix, ProjectID, ScopeID  string
	FilePath, Language, ImportSiteID, ImportPath string
	LocalName, ImportedName, ExportedName        string
	TargetUnitID                                 string
	CandidateUnitIDs                             []string
	BindingKind                                  string
	StartLine, StartCol                          int
	ResolutionState                              basetypes.ResolutionState
}

// Project groups ordinary imports by site while preserving re-export symbol identity.
func Project(bindings []Binding) []Relation {
	groups := make(map[string][]Binding)
	for _, binding := range bindings {
		binding.FilePath = canonicalPath(binding.FilePath)
		groups[bindingIdentity(binding)] = append(groups[bindingIdentity(binding)], binding)
	}
	result := make([]Relation, 0, len(groups))
	for _, group := range groups {
		result = append(result, projectGroup(group))
	}
	sort.Slice(result, func(i, j int) bool { return relationKey(result[i]) < relationKey(result[j]) })
	return result
}

func projectGroup(group []Binding) Relation {
	sort.Slice(group, func(i, j int) bool { return bindingSortKey(group[i]) < bindingSortKey(group[j]) })
	first := group[0]
	relation := Relation{
		Kind: KindImport, WorkspaceID: first.WorkspaceID, RepoPrefix: first.RepoPrefix,
		ProjectID: first.ProjectID, ScopeID: first.ScopeID, FilePath: first.FilePath,
		Language: first.Language, ImportSiteID: first.ImportSiteID, ImportPath: first.ImportPath,
		BindingKind: BindingKindOrdinary, StartLine: first.StartLine, StartCol: first.StartCol,
	}
	if first.BindingKind == basetypes.ImportBindingKindReExport {
		relation.Kind = KindReExport
		relation.BindingKind = basetypes.ImportBindingKindReExport
		relation.LocalName = first.LocalName
		relation.ImportedName = first.ImportedName
		relation.ExportedName = first.ExportedName
	}
	aggregateGroup(&relation, group)
	return relation
}

func aggregateGroup(relation *Relation, group []Binding) {
	targets := make(map[string]struct{})
	candidates := make(map[string]struct{})
	allHaveTarget := true
	allExternal := true
	worstRank := 0
	for _, binding := range group {
		if binding.TargetUnitID == "" {
			allHaveTarget = false
		} else {
			targets[binding.TargetUnitID] = struct{}{}
		}
		for _, candidate := range binding.CandidateUnitIDs {
			if candidate != "" {
				candidates[candidate] = struct{}{}
			}
		}
		if binding.ResolutionState != basetypes.ResolutionExternal {
			allExternal = false
		}
		if rank := resolutionRank(binding.ResolutionState); rank > worstRank {
			worstRank = rank
		}
		selectStableLocation(relation, binding)
	}
	for target := range targets {
		if len(targets) > 1 {
			candidates[target] = struct{}{}
		}
	}
	if allHaveTarget && len(targets) == 1 {
		for target := range targets {
			relation.TargetUnitID = target
		}
	}
	relation.CandidateUnitIDs = sortedSet(candidates)
	relation.ResolutionState = aggregateResolution(worstRank, allExternal, allHaveTarget, len(targets))
}

func aggregateResolution(worstRank int, allExternal, allHaveTarget bool, targetCount int) basetypes.ResolutionState {
	if targetCount > 1 || worstRank == 3 {
		return basetypes.ResolutionAmbiguous
	}
	if worstRank == 2 {
		return basetypes.ResolutionUnresolved
	}
	if allExternal {
		return basetypes.ResolutionExternal
	}
	if !allHaveTarget || targetCount != 1 {
		return basetypes.ResolutionUnresolved
	}
	return basetypes.ResolutionResolved
}

func resolutionRank(state basetypes.ResolutionState) int {
	switch state {
	case basetypes.ResolutionAmbiguous:
		return 3
	case basetypes.ResolutionResolved, basetypes.ResolutionExternal:
		return 1
	default:
		return 2
	}
}

func selectStableLocation(relation *Relation, binding Binding) {
	if relation.StartLine == 0 || binding.StartLine > 0 && binding.StartLine < relation.StartLine {
		relation.StartLine, relation.StartCol = binding.StartLine, binding.StartCol
	} else if binding.StartLine == relation.StartLine && binding.StartCol < relation.StartCol {
		relation.StartCol = binding.StartCol
	}
}

func bindingIdentity(binding Binding) string {
	parts := []string{binding.WorkspaceID, binding.RepoPrefix, binding.ProjectID, binding.ScopeID,
		binding.FilePath, binding.Language, binding.ImportSiteID, binding.ImportPath}
	if binding.BindingKind == basetypes.ImportBindingKindReExport {
		parts = append(parts, binding.ImportedName, binding.ExportedName)
	}
	return strings.Join(parts, "\x00")
}

func relationKey(relation Relation) string {
	return strings.Join([]string{relation.WorkspaceID, relation.RepoPrefix, relation.ProjectID, relation.ScopeID,
		relation.FilePath, relation.Language, relation.ImportSiteID, string(relation.Kind), relation.ImportedName, relation.ExportedName}, "\x00")
}

func bindingSortKey(binding Binding) string {
	candidates := append([]string(nil), binding.CandidateUnitIDs...)
	sort.Strings(candidates)
	return strings.Join([]string{binding.Language, binding.LocalName, binding.ImportedName, binding.ExportedName,
		binding.TargetUnitID, strings.Join(candidates, "\x01"), strconv.Itoa(int(binding.ResolutionState))}, "\x00")
}

func canonicalPath(path string) string { return strings.ReplaceAll(strings.TrimSpace(path), "\\", "/") }

func sortedSet(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
