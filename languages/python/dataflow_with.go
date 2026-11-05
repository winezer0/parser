package python

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// handleWithPattern binds the unknown __enter__ result without equating it to the manager.
func (w *pyFlowWalker) handleWithPattern(pattern *sitter.Node) {
	alias := pattern.ChildByFieldName("alias")
	value := pattern.NamedChild(0)
	if alias == nil || value == nil || value.Equal(alias) {
		return
	}
	w.walk(value)
	line := int(alias.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(alias.StartPoint().Column)
	sources := w.flowSources(value)
	if pyUnderlyingCallExpression(value) != nil {
		manager := w.ensureLocalNode(fmt.Sprintf("<with-manager:%d:%d>", line, col), line, col)
		w.recordPyCallResult(value, manager, line)
		sources = []string{manager}
	}
	w.bindWithTargets(alias, sources)
}

// bindWithTargets conservatively shares the unknown entered value across destructured names.
func (w *pyFlowWalker) bindWithTargets(alias *sitter.Node, sources []string) {
	if alias.Type() != "identifier" {
		if alias.Type() == "attribute" || alias.Type() == "subscript" {
			if access, ok := w.attributeLocation(alias); ok {
				line := int(alias.StartPoint().Row) + 1
				col := basetypes.SourceColumnFromTreeSitterColumn(alias.StartPoint().Column)
				entered := w.ensureLocalNode(fmt.Sprintf("<with-entered:%d:%d>", line, col), line, col)
				w.emitWithCandidates(sources, entered, line, col)
				if w.mode == pyFlowFull {
					w.locationValues().Write(access, []string{entered}, true)
				}
			}
			if w.mode == pyFlowBase || w.facts == nil || !w.facts.Collected {
				w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueDefinitionMissing,
					FilePath: w.filePath, Symbol: w.ownerID, NodeID: w.ownerID, Line: int(alias.StartPoint().Row) + 1,
					Column: basetypes.SourceColumnFromTreeSitterColumn(alias.StartPoint().Column), Count: 1})
			}
			return
		}
		for i := 0; i < int(alias.NamedChildCount()); i++ {
			w.bindWithTargets(alias.NamedChild(i), sources)
		}
		return
	}
	name := strings.TrimSpace(alias.Content(w.src))
	if name == "" {
		return
	}
	line := int(alias.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(alias.StartPoint().Column)
	var target string
	if ids := w.scope.bindings[name]; w.controlDepth > 0 && len(ids) > 0 {
		target = ids[0]
	} else {
		target = w.ensureLocalNode(name, line, col)
	}
	w.emitWithCandidates(sources, target, line, col)
	if w.mode == pyFlowBase || w.facts == nil || !w.facts.Collected {
		targetNode := basetypes.ToNodeFromID(target)
		targetNode.ID = ""
		targetNode.Language = basetypes.LanguagePython
		canonical := w.em.ToNodeID(targetNode)
		w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueDefinitionMissing,
			FilePath: w.filePath, Symbol: name, NodeID: canonical, Line: line, Column: col, Count: 1})
	}
	w.scope.bindings[name] = []string{target}
}

// emitWithCandidates preserves uncertainty independently of the manager's own call model.
func (w *pyFlowWalker) emitWithCandidates(sources []string, target string, line, col int) {
	for _, source := range sources {
		fact := basetypes.AssignmentFact{Source: source, Target: target, Line: line, SourceCol: col,
			Meta: map[string]any{basetypes.MetaCandidate: true, basetypes.MetaValueProof: basetypes.ValueProofCandidate}}
		if w.mode == pyFlowBase && w.facts != nil {
			w.facts.AddAssignment(fact)
		} else if w.mode == pyFlowFull && (w.facts == nil || !w.facts.Collected) {
			emitPyFactValueFlow(fact, w.em)
		}
	}
}
