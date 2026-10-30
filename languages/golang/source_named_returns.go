package golang

import (
	"github.com/winezer0/parser/basetypes"
	golexical "github.com/winezer0/parser/languages/golang/lexical"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const (
	namedReturnResultField = "result"
	namedReturnParameter   = "parameter_declaration"
	namedReturnComment     = "comment"
)

// SourceNamedReturnResolver reuses Go lexical facts to reject shadowed named result declarations.
func (*GoHandler) SourceNamedReturnResolver(root *tsitter.Node, source []byte) (pipeline.SourceNamedReturnResolver, error) {
	imports := make(map[string]string)
	emitter := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: root, Language: basetypes.LanguageGo, Result: &basetypes.ExtractionResult{}})
	collectGoImportAliases(root, source, emitter, imports)
	index, err := lexical.New(golexical.Build(source, imports))
	if err != nil {
		return nil, err
	}
	return func(node *tsitter.Node) []basetypes.SourceNamedReturnSyntaxFact {
		return goNamedReturnSlots(node, source, index)
	}, nil
}

// goNamedReturnSlots resolves only bare returns owned by the nearest callable.
func goNamedReturnSlots(node *tsitter.Node, source []byte, index basetypes.LexicalQuery) []basetypes.SourceNamedReturnSyntaxFact {
	if !goBareReturn(node) {
		return nil
	}
	owner := goNamedReturnOwner(node)
	if owner == nil {
		return nil
	}
	results := owner.ChildByFieldName(namedReturnResultField)
	if results == nil {
		return nil
	}
	var slots []basetypes.SourceNamedReturnSyntaxFact
	position := 0
	for child := uint32(0); child < results.NamedChildCount(); child++ {
		declaration := results.NamedChild(int(child))
		if declaration.Type() != namedReturnParameter {
			continue
		}
		names := goNamedReturnNames(declaration)
		if len(names) == 0 {
			return nil
		}
		for _, name := range names {
			if name.Content(source) != operationSyntaxBlankIdentifier {
				slots = append(slots, basetypes.SourceNamedReturnSyntaxFact{Declaration: goNamedReturnFact(name, source), ReturnPosition: position})
			}
			position++
		}
	}
	if !goNamedReturnsVisible(slots, node, index) {
		return nil
	}
	return slots
}

// goBareReturn ignores comments without accepting explicit return expressions.
func goBareReturn(node *tsitter.Node) bool {
	if node == nil || node.Type() != operationSyntaxReturnStatement {
		return false
	}
	for child := uint32(0); child < node.NamedChildCount(); child++ {
		if node.NamedChild(int(child)).Type() != namedReturnComment {
			return false
		}
	}
	return true
}

// goNamedReturnOwner never crosses a nested function boundary.
func goNamedReturnOwner(node *tsitter.Node) *tsitter.Node {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case operationSyntaxFunctionDeclaration, operationSyntaxMethodDeclaration, operationSyntaxFunctionLiteral:
			return parent
		}
	}
	return nil
}

// goNamedReturnNames selects repeated name fields without mistaking type identifiers for results.
func goNamedReturnNames(declaration *tsitter.Node) []*tsitter.Node {
	var names []*tsitter.Node
	for child := uint32(0); child < declaration.ChildCount(); child++ {
		if declaration.FieldNameForChild(int(child)) == operationSyntaxNameField {
			names = append(names, declaration.Child(int(child)))
		}
	}
	return names
}

// goNamedReturnFact preserves original declaration coordinates instead of inventing a return-site expression.
func goNamedReturnFact(node *tsitter.Node, source []byte) basetypes.SyntaxFact {
	return basetypes.SyntaxFact{Type: node.Type(), Text: node.Content(source), StartByte: node.StartByte(), EndByte: node.EndByte(), StartLine: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), EndLine: basetypes.SourceLineFromTreeSitterRow(node.EndPoint().Row), EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column)}
}

// goNamedReturnsVisible requires every nonblank result to retain its declaration identity at the return.
func goNamedReturnsVisible(slots []basetypes.SourceNamedReturnSyntaxFact, node *tsitter.Node, index basetypes.LexicalQuery) bool {
	at := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
	for _, slot := range slots {
		declaration := slot.Declaration
		binding := index.Lookup(declaration.Text, at)
		if binding.State != basetypes.LexicalBound || binding.Binding.Declaration.Line != declaration.StartLine || binding.Binding.Declaration.Column != declaration.StartCol {
			return false
		}
	}
	return true
}
