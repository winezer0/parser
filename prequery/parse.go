package prequery

import (
	"context"
	"fmt"
	"time"

	"github.com/winezer0/parser/tsitter"
)

const parseTimeout = 5 * time.Second

// ParseFile parses the given source bytes using the specified language and returns
// the resulting syntax tree. The caller must call tree.Close() when done to release resources.
func ParseFile(src []byte, lang *tsitter.Language) (*tsitter.Tree, error) {
	// Get a parser from the pool and set its target language.
	parser, err := getParser(lang)
	if err != nil {
		return nil, fmt.Errorf("tree-sitter set language: %w", err)
	}
	// Only return the parser to the pool when parsing fully succeeds.
	// On failure, cancellation, or timeout, the underlying C parser's canceled_balancing
	// flag cannot be cleared by Reset, and reusing it would cause the next parse to abort.
	// The deferred function ensures the parser is closed if it was not successfully pooled.
	pooled := false
	defer func() {
		if !pooled {
			parser.Close()
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), parseTimeout)
	defer cancel()

	tree, err := parser.ParseCtx(ctx, nil, src)
	if err != nil {
		return nil, fmt.Errorf("tree-sitter parse: %w", err)
	}
	putParser(parser)
	pooled = true
	return tree, nil
}
