package pipeline

import (
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
)

// parseSource applies the handler's grammar routing and offset-preserving normalization once.
func (p *ExtractPipeline) parseSource(filePath string, source []byte) (*tsitter.Tree, error) {
	grammar := p.handler.Grammar()
	if router, ok := p.handler.(GrammarRouter); ok {
		grammar = router.GrammarFor(filePath)
	}
	tree, err := prequery.ParseFile(source, grammar)
	if err == nil && tree != nil {
		if normalizer, ok := p.handler.(SyntaxNormalizer); ok {
			if normalized := normalizer.NormalizeSyntax(tree.RootNode(), source); normalized != nil {
				tree.Close()
				tree, err = prequery.ParseFile(normalized, grammar)
			}
		}
	}
	return tree, err
}
