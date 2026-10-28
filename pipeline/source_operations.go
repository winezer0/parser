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
func (p *ExtractPipeline) SourceOperationSpans(filePath string, source []byte) ([]basetypes.SyntaxFact, error) {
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
	budgetExceeded := false
	var result []basetypes.SyntaxFact
	err = tree.WithRootNode(func(root *tsitter.Node) error {
		if root.HasError() {
			return fmt.Errorf(sourceOperationParseError)
		}
		facts := basetypes.BuildSyntaxFacts(nil, source, root)
		for _, node := range facts.All() {
			if !containsSyntaxKind(syntax.Operations, node.Type()) || operationContainsScope(node, syntax) {
				continue
			}
			start := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
			end := basetypes.SourceLineFromTreeSitterRow(node.EndPoint().Row)
			if end-start > 32 || node.EndByte()-node.StartByte() > 8000 {
				budgetExceeded = true
				continue
			}
			result = append(result, basetypes.SyntaxFact{Type: node.Type(), Text: node.Content(source), StartByte: node.StartByte(), EndByte: node.EndByte(), StartLine: start, EndLine: end, StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column)})
		}
		return nil
	})
	if err == nil && budgetExceeded {
		err = ErrSourceOperationBudget
	}
	return result, err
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
