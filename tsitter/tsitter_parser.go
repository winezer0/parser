package tsitter

import (
	"context"
	"errors"
	"fmt"
	"sync"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Parser is a wrapper around the native *ts.Parser, extended with a context-aware
// cancellation-capable ParseCtx method that leverages the new API's progress callback
// mechanism to respond to context termination signals.
type Parser struct {
	mu    sync.Mutex
	inner *ts.Parser
}

// NewParser creates a brand-new parser instance. The caller must call Close to release
// resources when done.
func NewParser() *Parser { return &Parser{inner: ts.NewParser()} }

// Close releases the underlying C resources held by the parser.
func (p *Parser) Close() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.inner != nil {
		p.inner.Close()
		p.inner = nil
	}
}

// SetLanguage binds the parser to the specified grammar.
func (p *Parser) SetLanguage(lang *Language) error {
	if p == nil {
		return errors.New("tree-sitter: parser is closed")
	}
	if lang == nil {
		return errors.New("tree-sitter: language is nil")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.inner == nil {
		return errors.New("tree-sitter: parser is closed")
	}
	return p.inner.SetLanguage(lang)
}

// Reset clears the parser's internal cached state: emitted syntax trees, old tree references,
// parse stack, temporary tokens, etc. A successfully parsing parser can thus be reused on
// another document. This method does **not** clear the bound language.
//
// Important:
// If parsing was actively cancelled, do NOT call Reset to reuse the parser. The underlying
// ts_parser_reset does not clear the C parser's internal canceled_balancing flag, which causes
// a permanent parser error: the next parse will trigger an internal assertion and abort.
// Parsers whose parsing was cancelled or abnormally interrupted must be destroyed via Close;
// resetting them for reuse is forbidden.
// Reference implementation: parser.ParseFile
func (p *Parser) Reset() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.inner != nil {
		p.inner.Reset()
	}
}

// ParseCtx parses source code with context support, enabling timeout, cancellation, and
// other termination controls. Returns the generated syntax tree instance; the caller must
// call Close to release resources. Implementation: polls the context state via a progress
// callback to decide whether to abort. Note: parse interruption cannot be precise to a single
// byte; callback timing is determined by Tree-sitter's internal scheduling.
func (p *Parser) ParseCtx(ctx context.Context, old *Tree, src []byte) (*Tree, error) {
	if p == nil {
		return nil, errors.New("tree-sitter: parser is closed")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.inner == nil {
		return nil, errors.New("tree-sitter: parser is closed")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var oldTree *ts.Tree
	if old != nil {
		old.mu.RLock()
		defer old.mu.RUnlock()
		if old.inner != nil {
			oldTree = old.inner
		}
	}
	cancelled := false
	opts := &ts.ParseOptions{
		ProgressCallback: func(_ ts.ParseState) bool {
			if ctx.Err() != nil {
				cancelled = true
				return true // true aborts the parse
			}
			return false
		},
	}
	tree := p.inner.ParseWithOptions(func(offset int, _ ts.Point) []byte {
		if offset >= len(src) {
			return nil
		}
		return src[offset:]
	}, oldTree, opts)
	if tree == nil {
		if cancelled {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return nil, errors.New("tree-sitter: parse cancelled")
		}
		return nil, fmt.Errorf("tree-sitter: parse returned nil")
	}
	return &Tree{inner: tree}, nil
}
