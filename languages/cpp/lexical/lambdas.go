package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

type captureInput struct {
	token, value *tsitter.Node
	selected     basetypes.LexicalLookup
	implicit     bool
}

// lambda evaluates captures in the parent environment and the body in its own delayed environment.
func (b *builder) lambda(node *tsitter.Node, parent int) {
	captures := b.lambdaCaptures(node)
	own := b.scope(node, parent, basetypes.LexicalFunction)
	b.Snapshot.Scopes[own-1].Deferred = true
	outer := parent
	for outer != 1 && b.Snapshot.Scopes[outer-1].Kind != basetypes.LexicalClass && b.Snapshot.Scopes[outer-1].Kind != basetypes.LexicalPackage {
		outer = b.Snapshot.Scopes[outer-1].ParentID
	}
	b.Snapshot.Scopes[own-1].LookupParentID = &outer
	if syntax := node.ChildByFieldName("captures"); syntax != nil {
		b.Snapshot.Regions = append(b.Snapshot.Regions, basetypes.LexicalRegionFact{Start: Position(syntax), End: endPosition(syntax), ScopeID: parent})
	}
	for _, capture := range captures {
		b.capture(capture, own)
	}
	b.parameters(DeclarationParameters(node.ChildByFieldName("declarator")), own)
	b.children(node.ChildByFieldName("body"), own)
}

// lambdaCaptures derives source capture evidence exclusively through the shared parent lookup.
func (b *builder) lambdaCaptures(node *tsitter.Node) []captureInput {
	syntax := node.ChildByFieldName("captures")
	if syntax == nil {
		return nil
	}
	result := []captureInput{}
	for i := 0; i < int(syntax.NamedChildCount()); i++ {
		entry := syntax.NamedChild(i)
		token, value := entry, entry
		if entry.Type() == "lambda_capture_initializer" {
			token, value = entry.ChildByFieldName("left"), entry.ChildByFieldName("right")
		}
		if token == nil || token.Type() != "identifier" {
			continue
		}
		selected := basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
		if value != nil && value.Type() == "identifier" {
			selected = b.lookup(b.text(value), "", value)
		}
		result = append(result, captureInput{token: token, value: value, selected: selected})
	}
	text := strings.TrimSpace(strings.TrimPrefix(b.text(syntax), "["))
	if strings.HasPrefix(text, "=") || strings.HasPrefix(text, "&,") || text == "&]" {
		result = b.defaultCaptures(node.ChildByFieldName("body"), result)
	}
	return result
}

// defaultCaptures records only outer value slots; local body declarations will shadow these normal ordered facts.
func (b *builder) defaultCaptures(node *tsitter.Node, result []captureInput) []captureInput {
	if node == nil {
		return result
	}
	if node.Type() == "lambda_expression" {
		for _, capture := range b.lambdaCaptures(node) {
			if capture.value == nil || capture.value.Type() != "identifier" {
				continue
			}
			capture.token, capture.implicit = capture.value, true
			result = append(result, capture)
		}
		return result
	}
	if node.Type() == "identifier" {
		selected := b.lookup(b.text(node), "", node)
		if selected.Binding.Kind == basetypes.LexicalVariable || selected.Binding.Kind == basetypes.LexicalParameter {
			result = append(result, captureInput{token: node, value: node, selected: selected, implicit: true})
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		result = b.defaultCaptures(node.NamedChild(i), result)
	}
	return result
}

// capture preserves an explicit capture declaration or the selected outer slot for a default capture.
func (b *builder) capture(input captureInput, scope int) {
	fact := b.fact(declarationInput{owner: input.token, declarator: input.token, name: input.token, scope: scope, kind: basetypes.LexicalVariable})
	fact.VisibleFrom = b.Snapshot.Scopes[scope-1].Start
	fact.TypeName = input.selected.Binding.TypeName
	if input.implicit {
		fact.Declaration = input.selected.Binding.Declaration
		fact.Kind = input.selected.Binding.Kind
	}
	if input.selected.State == basetypes.LexicalBound {
		at := fact.VisibleFrom
		fact.InitializedAt = &at
	}
	if input.value != nil && input.value.Type() == "lambda_expression" {
		at := Position(input.value)
		fact.CallableDeclaration = &at
	}
	for _, previous := range b.Snapshot.Bindings {
		if previous.ScopeID == scope && previous.Name == fact.Name && previous.Namespace == "" {
			return
		}
	}
	b.add(fact)
}
