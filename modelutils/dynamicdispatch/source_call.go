package dynamicdispatch

import "github.com/winezer0/parser/basetypes"

// SourceCallEvidence carries adapter-proven identity for a call or its lookup receiver.
type SourceCallEvidence struct {
	TargetID         string
	SourceFile       string
	ReceiverType     string
	ReceiverEvidence string
	Method           string
}

// PreferSourceCall prevents reflection heuristics from replacing stronger source-call evidence.
func PreferSourceCall(result *basetypes.ExtractionResult, evidence SourceCallEvidence) bool {
	if result == nil || evidence.SourceFile == "" {
		return false
	}
	if evidence.TargetID != "" {
		return sourceCallable(result.NodeByID(evidence.TargetID), evidence.SourceFile)
	}
	if evidence.ReceiverType == "" || evidence.Method == "" ||
		(evidence.ReceiverEvidence != basetypes.ReceiverEvidenceTyped && evidence.ReceiverEvidence != basetypes.ReceiverEvidenceExplicit) {
		return false
	}
	var candidates []*basetypes.Node
	if result.FileFactIndex != nil {
		candidates = result.FileFactIndex.FunctionsNamed(evidence.Method)
	} else {
		candidates = result.Nodes
	}
	for _, node := range candidates {
		if sourceCallable(node, evidence.SourceFile) && node.Kind == basetypes.KindMethod &&
			node.Name == evidence.Method && node.TypeName == evidence.ReceiverType {
			return true
		}
	}
	return false
}

// sourceCallable admits located source declarations while excluding generated catalog endpoints.
func sourceCallable(node *basetypes.Node, file string) bool {
	return node != nil && node.FilePath == file && node.StartLine > 0 &&
		(node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindClosure) && node.Meta[basetypes.MetaSynthetic] != true
}

// CallableValueMatches compares exact initializer identity independently of variable spelling.
func CallableValueMatches(binding basetypes.LexicalBindingFact, candidate *basetypes.Node) bool {
	position := binding.CallableDeclaration
	if candidate == nil || position == nil || position.Line <= 0 || position.Column <= 0 || (!binding.Stable && binding.CallableAt == nil) {
		return false
	}
	return callableValueMatchesAt(*position, position.Identity(), candidate)
}

// callableValueMatchesAt reuses an initializer identity throughout one selection.
func callableValueMatchesAt(position basetypes.LexicalPosition, identity string, candidate *basetypes.Node) bool {
	if candidate == nil {
		return false
	}
	if candidate.Kind == basetypes.KindClosure {
		return candidate.StartLine == position.Line && candidate.StartCol == position.Column
	}
	return candidate.Kind == basetypes.KindFunction && candidate.Meta[basetypes.MetaLexicalDeclaration] == identity
}

// SourceCallableValue selects a unique same-extraction callable from authoritative initializer evidence.
func SourceCallableValue(result *basetypes.ExtractionResult, binding basetypes.LexicalBindingFact) *basetypes.Node {
	position := binding.CallableDeclaration
	if result == nil || position == nil || position.Line <= 0 || position.Column <= 0 || (!binding.Stable && binding.CallableAt == nil) {
		return nil
	}
	identity := position.Identity()
	var selected *basetypes.Node
	for _, candidate := range result.Nodes {
		if !callableValueMatchesAt(*position, identity, candidate) {
			continue
		}
		if selected != nil && selected.ID != candidate.ID {
			return nil
		}
		selected = candidate
	}
	return selected
}
