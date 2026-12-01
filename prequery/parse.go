package prequery

import (
	"context"
	"fmt"
	"time"

	"github.com/winezer0/parser/tsitter"
)

const (
	parseTimeout         = 5 * time.Second
	parseTimeoutByteStep = 4 << 20
	maxParseTimeout      = 30 * time.Second
	parseLanguageError   = "tree-sitter set language: %w"
	parseTreeError       = "tree-sitter parse: %w"
)

// ParseFile parses the given source bytes using the specified language and returns
// the resulting syntax tree. The caller must call tree.Close() when done to release resources.
// The syntax budget scales with input bytes and remains bounded for large generated files.
func ParseFile(src []byte, lang *tsitter.Language) (*tsitter.Tree, error) {
	return parseFile(src, lang, parseFileTimeout(len(src)))
}

// parseFileTimeout preserves the small-file budget without overflow on very large inputs.
func parseFileTimeout(sourceBytes int) time.Duration {
	if sourceBytes <= 0 {
		return parseTimeout
	}
	steps := 1 + (sourceBytes-1)/parseTimeoutByteStep
	if steps >= int(maxParseTimeout/parseTimeout) {
		return maxParseTimeout
	}
	return time.Duration(steps) * parseTimeout
}

// parseFile owns one bounded parse and never pools a failed native parser.
func parseFile(src []byte, lang *tsitter.Language, timeout time.Duration) (*tsitter.Tree, error) {
	// Get a parser from the pool and set its target language.
	parser, err := getParser(lang)
	if err != nil {
		return nil, fmt.Errorf(parseLanguageError, err)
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

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	tree, err := parser.ParseCtx(ctx, nil, src)
	if err != nil {
		return nil, fmt.Errorf(parseTreeError, err)
	}
	putParser(parser)
	pooled = true
	return tree, nil
}
