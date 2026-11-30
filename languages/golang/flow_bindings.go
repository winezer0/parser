package golang

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	goStorageKeyFormat  = "%d@%s"
	goBindingIdentifier = "identifier"
)

type goAssignmentSource struct {
	values               []string
	object               goObjectBinding
	hasObject, candidate bool
}

// clone snapshots declaration-owned value alternatives without sharing mutable slices.
func (scope *goFlowScope) clone() *goFlowScope {
	copy := newGoFlowScope()
	for storage, values := range scope.bindings {
		copy.bindings[storage] = append([]string(nil), values...)
	}
	return copy
}

// assignmentSources evaluates every RHS before mutating any LHS binding.
func (w *goFlowWalker) assignmentSources(nodes []*sitter.Node) []goAssignmentSource {
	sources := make([]goAssignmentSource, len(nodes))
	for i, node := range nodes {
		sources[i].values = w.flowSources(node)
		sources[i].object, sources[i].hasObject = w.objectBinding(node)
		sources[i].candidate = w.unboundIndexedAccess(node) || w.hasAlternativeValues(node)
	}
	return sources
}

// goBindingKey separates declaration identity from each reaching value version.
func goBindingKey(binding basetypes.LexicalBindingFact) string {
	return fmt.Sprintf(goStorageKeyFormat, binding.ScopeID, binding.Declaration.Identity())
}

// goLexicalPositionAt adapts an actual syntax occurrence to the shared lexical contract.
func goLexicalPositionAt(node *sitter.Node) basetypes.LexicalPosition {
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
}

// goVarSpecNames preserves every directly declared token in a grouped var spec.
func goVarSpecNames(spec *sitter.Node) []*sitter.Node {
	var names []*sitter.Node
	for i := 0; i < int(spec.NamedChildCount()); i++ {
		child := spec.NamedChild(i)
		if child.Type() == goBindingIdentifier || child.Type() == basetypes.GoNilLiteral {
			names = append(names, child)
		}
	}
	return names
}

// hasAlternativeValues distinguishes joined storage versions from multiple deterministic expression inputs.
func (w *goFlowWalker) hasAlternativeValues(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	if node.Type() == operationSyntaxParenthesizedValue {
		return w.hasAlternativeValues(node.NamedChild(0))
	}
	return node.Type() == goBindingIdentifier && len(w.identifierValues(node)) > 1
}

// goDeclaredBinding finds only a real source declaration, never a same-name assignment.
func goDeclaredBinding(em *tsemitter.NodeEmitter, at basetypes.LexicalPosition) (basetypes.LexicalBindingFact, bool) {
	if em != nil && em.Result != nil && em.Result.LexicalSnapshot != nil {
		for _, binding := range em.Result.LexicalSnapshot.Bindings {
			if binding.Declaration == at {
				return binding, true
			}
		}
	}
	return basetypes.LexicalBindingFact{}, false
}

// storageKeyAt selects a declaration token or the storage visible at an assignment occurrence.
func (w *goFlowWalker) storageKeyAt(name string, at basetypes.LexicalPosition) string {
	if binding, ok := goDeclaredBinding(w.em, at); ok && binding.Name == name {
		return goBindingKey(binding)
	}
	if w.em == nil || w.em.Result == nil {
		return name
	}
	if index := w.em.Result.LexicalIndex; index != nil {
		if binding := index.Lookup(name, at).Binding; binding.Name != "" {
			return goBindingKey(binding)
		}
	}
	return name
}

// identifierValues selects reaching versions of the actual lexical storage.
func (w *goFlowWalker) identifierValues(node *sitter.Node) []string {
	name := node.Content(w.src)
	if w.em == nil || w.em.Result == nil {
		return w.scope.bindings[name]
	}
	index := w.em.Result.LexicalIndex
	if index == nil || w.em.Result.LexicalSnapshot == nil || !w.em.Result.LexicalSnapshot.Complete {
		return w.scope.bindings[name]
	}
	selected := index.Lookup(name, goLexicalPositionAt(node))
	if selected.Dynamic || !basetypes.HasLexicalStorageBinding(selected) {
		return nil
	}
	if values, ok := w.scope.bindings[goBindingKey(selected.Binding)]; ok {
		return values
	}
	if declared := goFlowDeclarationNode(w.em, selected.Binding); declared != nil {
		return []string{declared.ID}
	}
	return nil
}

// seedParameterBindings registers existing canonical parameters under declaration identity.
func (w *goFlowWalker) seedParameterBindings(params map[string][]string) {
	for name, ids := range params {
		if name == "" || name == "_" || len(ids) == 0 {
			continue
		}
		key := name
		if node := w.em.Result.NodeByID(ids[0]); node != nil {
			key = w.storageKeyAt(name, basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol})
		}
		w.scope.bindings[key] = append([]string(nil), ids...)
	}
}

// goFlowDeclarationNode matches source identity while preferring materialized local storage over structural duplicates.
func goFlowDeclarationNode(em *tsemitter.NodeEmitter, binding basetypes.LexicalBindingFact) *basetypes.Node {
	var selected *basetypes.Node
	for _, node := range em.Result.Nodes {
		if node.FilePath != em.FilePath || node.Name != binding.Name || !lexical.ContainsDeclaration(node, []basetypes.LexicalPosition{binding.Declaration}) {
			continue
		}
		if node.Kind != basetypes.KindLocal && node.Kind != basetypes.KindParam && node.Kind != basetypes.KindVariable && node.Kind != basetypes.KindConstant {
			continue
		}
		if selected == nil || node.Kind == basetypes.KindLocal {
			selected = node
		}
	}
	return selected
}
