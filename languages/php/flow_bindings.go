package php

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

// phpUnderlyingCall preserves the actual call occurrence through parentheses.
func phpUnderlyingCall(node *tsitter.Node) *tsitter.Node {
	for node != nil {
		switch node.Type() {
		case "parenthesized_expression":
			node = node.NamedChild(0)
		case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression", phpObjectCreationExpression:
			return node
		default:
			return nil
		}
	}
	return nil
}

// materializeVariables projects source variable declarations before the P0 graph index is frozen.
func (context *phpExpressionContext) materializeVariables(em *tsemitter.NodeEmitter, closures map[string]*tsitter.Node) {
	seen := map[basetypes.LexicalPosition]bool{}
	for _, fact := range context.result.LexicalSnapshot.Bindings {
		if fact.Kind != basetypes.LexicalVariable || fact.Implicit || seen[fact.Declaration] {
			continue
		}
		seen[fact.Declaration] = true
		site := context.sites[fact.Declaration]
		if site == nil {
			continue
		}
		owner := phpAccessOwnerAt(site, context.result, closures)
		fileScope := owner == "" || context.result.EndpointIdentity(owner).NodeKind == basetypes.KindFile
		kind := basetypes.KindLocal
		if fileScope {
			kind = basetypes.KindVariable
		}
		meta := map[string]any{}
		phpStampDeclaration(meta, fact.Declaration)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: kind, Name: strings.TrimPrefix(fact.Name, "$"), StartLine: fact.Declaration.Line, StartCol: fact.Declaration.Column, EndLine: fact.Declaration.Line, EndCol: fact.Declaration.Column + len(fact.Name), Meta: meta})
		context.result.AddNode(node)
		phpAddVariableOwnership(em, node.ID, owner, site)
	}
}

// phpAddVariableOwnership records callable-local ownership, or file definition
// for top-level variables whose lexical scope is the file itself.
func phpAddVariableOwnership(em *tsemitter.NodeEmitter, nodeID, ownerID string, site *tsitter.Node) {
	owner := em.Result.EndpointIdentity(ownerID)
	if ownerID == "" || owner.NodeKind == basetypes.KindFile {
		fileID := em.FileID
		if owner.NodeKind == basetypes.KindFile {
			fileID = ownerID
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fileID, To: em.Result.EndpointIdentity(nodeID), Kind: basetypes.EdgeDefines, SourceNode: site}))
		return
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: nodeID, To: owner, Kind: basetypes.EdgeMemberOf, SourceNode: site}))
}

// bindingAt selects a slot at a read or immediately after an assignment has completed.
func (w *phpFlowWalker) bindingAt(node *tsitter.Node, write bool) basetypes.LexicalLookup {
	if node == nil || w.expressions == nil || w.em.Result.LexicalIndex == nil {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	at := phpPosition(node)
	if write && node.Parent() != nil {
		end := node.Parent().EndPoint()
		at = basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(end.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(end.Column)}
	}
	return w.em.Result.LexicalIndex.Lookup(node.Content(w.src), at)
}

// bindingKey uses a declaration identity for value propagation without choosing declarations by name.
func (w *phpFlowWalker) bindingKey(node *tsitter.Node, write bool) string {
	lookup := w.bindingAt(node, write)
	if lookup.State != basetypes.LexicalBound && lookup.State != basetypes.LexicalUninitialized {
		return ""
	}
	if lookup.Binding.Declaration.Line == 0 {
		return ""
	}
	return fmt.Sprintf("%d:%d", lookup.Binding.Declaration.Line, lookup.Binding.Declaration.Column)
}

// selectedSources returns current propagated values or the exact selected declaration node.
func (w *phpFlowWalker) selectedSources(node *tsitter.Node) []string {
	key := w.bindingKey(node, false)
	if key == "" {
		return w.phpDynamicRead(node)
	}
	if sources := w.scope.bindings[key]; len(sources) > 0 {
		return append([]string(nil), sources...)
	}
	lookup := w.bindingAt(node, false)
	if target := w.expressions.graphDeclaration(lookup.Binding); target != "" {
		return []string{target}
	}
	return nil
}

// phpWriteVersion separates sequential writes while retaining actual lexical slot selection.
func (w *phpFlowWalker) phpWriteVersion(site *tsitter.Node, name string) string {
	line := basetypes.SourceLineFromTreeSitterRow(site.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(site.StartPoint().Column)
	node := w.em.Node(tsemitter.NodeSpec{Kind: basetypes.KindLocal, Name: name, OwnedByCurrentModule: true,
		StartLine: line, StartCol: column, EndLine: line, EndCol: column + len(site.Content(w.src))})
	w.em.Result.AddNode(node)
	phpAddVariableOwnership(w.em, node.ID, w.ownerID, site)
	return node.ID
}
