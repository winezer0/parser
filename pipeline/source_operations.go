package pipeline

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

const (
	sourceOperationParseError = "source syntax contains parse errors"
)

// SourceOperationSpans returns bounded syntax operations, never inferred value flow.
func (p *ExtractPipeline) SourceOperationSpans(filePath string, source []byte) ([]basetypes.SourceOperationFact, error) {
	tree, err := p.parseSource(filePath, source)
	if err != nil {
		return nil, err
	}
	defer tree.Close()
	provider, ok := p.handler.(SourceOperationSyntaxProvider)
	if !ok {
		return nil, ErrSourceOperationUnavailable
	}
	syntax := provider.SourceOperationSyntax()
	if owner, ok := p.handler.(SourceCallableSyntaxProvider); ok {
		syntax.Callables = owner.SourceCallableSyntax()
	}
	var bindingSyntax SourceBindingSyntax
	if provider, ok := p.handler.(SourceBindingSyntaxProvider); ok {
		bindingSyntax = provider.SourceBindingSyntax()
	}
	budgetExceeded := false
	var result []basetypes.SourceOperationFact
	err = tree.WithRootNode(func(root *tsitter.Node) error {
		if root.HasError() {
			return fmt.Errorf(sourceOperationParseError)
		}
		facts := basetypes.BuildSyntaxFacts(nil, source, root)
		var namedReturns SourceNamedReturnResolver
		if provider, ok := p.handler.(SourceNamedReturnProvider); ok {
			var err error
			namedReturns, err = provider.SourceNamedReturnResolver(root, source)
			if err != nil {
				return err
			}
		}
		comments, literals := facts.Comments(), operationValueLiterals(facts.Literals(), syntax.Callables)
		for _, node := range facts.All() {
			if (!containsSyntaxKind(syntax.Operations, node.Type()) && !syntaxImplicitReturn(node, bindingSyntax)) || operationContainsScope(node, syntax) {
				continue
			}
			start := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
			end := basetypes.SourceLineFromTreeSitterRow(node.EndPoint().Row)
			if end-start > 32 || node.EndByte()-node.StartByte() > 8000 {
				budgetExceeded = true
				continue
			}
			fact := basetypes.SourceOperationFact{SyntaxFact: operationSyntaxFact(node, source), Expressions: operationOccurrences(node, source, literals, comments), Owner: operationOwner(node, source, syntax), BindingsAvailable: len(bindingSyntax.Calls) > 0}
			operationBindings(node, source, bindingSyntax, &fact, comments)
			if namedReturns != nil && containsSyntaxKind(bindingSyntax.Returns, node.Type()) {
				fact.NamedReturns = namedReturns(node)
			}
			result = append(result, fact)
		}
		return nil
	})
	if err == nil && budgetExceeded {
		err = ErrSourceOperationBudget
	}
	return result, err
}

// operationValueLiterals excludes callable bodies from opaque value literals.
func operationValueLiterals(literals []basetypes.SyntaxFact, callables []string) []basetypes.SyntaxFact {
	result := make([]basetypes.SyntaxFact, 0, len(literals))
	for _, literal := range literals {
		if !containsSyntaxKind(callables, literal.Type) {
			result = append(result, literal)
		}
	}
	return result
}

// operationOwner retains the nearest grammar-declared callable without copying its source.
func operationOwner(node *tsitter.Node, source []byte, syntax SourceOperationSyntax) basetypes.SyntaxFact {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if containsSyntaxKind(syntax.Callables, parent.Type()) {
			owner := operationSyntaxFact(parent, source)
			owner.Text = ""
			return owner
		}
	}
	return basetypes.SyntaxFact{}
}

// operationSyntaxFact preserves exact node bytes and half-open source coordinates.
func operationSyntaxFact(node *tsitter.Node, source []byte) basetypes.SyntaxFact {
	return basetypes.SyntaxFact{Type: node.Type(), Text: node.Content(source), StartByte: node.StartByte(), EndByte: node.EndByte(), StartLine: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), EndLine: basetypes.SourceLineFromTreeSitterRow(node.EndPoint().Row), StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column)}
}

// operationOccurrences excludes comments and literal interiors using existing syntax facts.
// A complete literal remains selectable; its contents cannot impersonate executable syntax.
func operationOccurrences(operation *tsitter.Node, source []byte, literals, comments []basetypes.SyntaxFact) []basetypes.SyntaxFact {
	opaque := operationOpaqueFacts(operation, literals)
	comments = operationOpaqueFacts(operation, comments)
	var result []basetypes.SyntaxFact
	seen := make(map[[2]uint32]bool)
	var visit func(*tsitter.Node)
	visit = func(node *tsitter.Node) {
		if occurrenceIsOpaque(node, opaque, comments) {
			return
		}
		key := [2]uint32{node.StartByte(), node.EndByte()}
		if !seen[key] && key[1] > key[0] {
			result = append(result, operationSyntaxFact(node, source))
			seen[key] = true
		}
		for index := uint32(0); index < node.NamedChildCount(); index++ {
			visit(node.NamedChild(int(index)))
		}
	}
	visit(operation)
	return result
}

// operationOpaqueFacts limits opaque checks to overlapping ranges without copying them per AST node.
func operationOpaqueFacts(operation *tsitter.Node, facts []basetypes.SyntaxFact) []basetypes.SyntaxFact {
	var result []basetypes.SyntaxFact
	for _, fact := range facts {
		if fact.StartByte < operation.EndByte() && fact.EndByte > operation.StartByte() {
			result = append(result, fact)
		}
	}
	return result
}

// occurrenceIsOpaque rejects comments and strict descendants of opaque literal ranges.
func occurrenceIsOpaque(node *tsitter.Node, opaque, comments []basetypes.SyntaxFact) bool {
	for _, fact := range comments {
		if node.StartByte() >= fact.StartByte && node.EndByte() <= fact.EndByte {
			return true
		}
	}
	for _, fact := range opaque {
		if node.StartByte() >= fact.StartByte && node.EndByte() <= fact.EndByte && (node.StartByte() != fact.StartByte || node.EndByte() != fact.EndByte) {
			return true
		}
	}
	return false
}

// operationContainsScope prevents whole functions or compound bodies from becoming expression proofs.
func operationContainsScope(node *tsitter.Node, syntax SourceOperationSyntax) bool {
	for index := uint32(0); index < node.NamedChildCount(); index++ {
		child := node.NamedChild(int(index))
		kind := child.Type()
		if containsSyntaxKind(syntax.Scopes, kind) || operationContainsScope(child, syntax) {
			return true
		}
	}
	return false
}
