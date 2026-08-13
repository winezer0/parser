// Package forest is a generic parsing adapter for long-tail programming languages.
// Built on the go-sitter-forest ecosystem (510+ languages), it wraps into the Gortex standard parser.
// Extraction granularity: only extracts code signatures (functions/methods/types/interfaces/variables/
// constants) and generates file-to-symbol definition edges.
// If the grammar ships a tags.scm rule, it additionally resolves function-call and import-reference
// relationships best-effort.
//
// Mainstream languages (Go, TS, Python, Rust, etc.) use dedicated custom parsers that can produce
// deep associations such as data-flow, ORM, and contracts. This package handles all remaining niche
// and long-tail programming languages.
package forest

import (
	"sync"
	"unsafe"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// GetLanguageFn is the function type that obtains a raw C TSLanguage pointer.
// Every forest-based language module exposes a same-named method: forestpkg.GetLanguage.
type GetLanguageFn func() unsafe.Pointer

// GetQueryFn is the function type that reads a grammar's built-in .scm query script.
// Notes:
//  1. Forest grammar packages typically ship scm rule files such as tags, highlights, locals, and folds.
//  2. Currently only tags.scm (symbol extraction rules) is loaded and used.
//  3. opts: forest-internal preference flags (Nvim-first / native-first, etc.); may be left empty.
//  4. When a grammar has no query script, this function can be nil.
type GetQueryFn func(kind string, opts ...byte) []byte

// Extractor is a generic parser based on the forest ecosystem (one instance per language).
// Usage: construct via New(), then register in the global parser registry — identical usage
// to the built-in parsers.
type Extractor struct {
	language   string
	extensions []string

	getLang  GetLanguageFn
	getQuery GetQueryFn

	once    sync.Once
	initErr error
	lang    *sitter.Language
	tagsQ   *prequery.PreparedQuery // nil when grammar ships no tags.scm
}

// New creates a forest-based generic parser instance.
// Parameter notes:
// getQuery may be nil, meaning the grammar has no scm query script and parsing falls back
// to the generic tree walker.
func New(language string, extensions []string, getLang GetLanguageFn, getQuery GetQueryFn) *Extractor {
	return &Extractor{
		language:   language,
		extensions: extensions,
		getLang:    getLang,
		getQuery:   getQuery,
	}
}

// Language implements the parser interface: returns the language name for this extractor.
func (e *Extractor) Language() string { return e.language }

// Extensions implements the parser interface: returns the file extensions bound to this extractor.
func (e *Extractor) Extensions() []string { return e.extensions }

// init performs lazy one-time initialization:
// 1. Loads the underlying language pointer.
// 2. Pre-compiles the tags.scm query script.
// Fault-tolerance rule:
// Initialization failure caches the error permanently; all subsequent parse requests return
// the cached error immediately, avoiding repeated CGO initialization on every parse
// (a damaged grammar would severely slow down indexing).
func (e *Extractor) init() error {
	e.once.Do(func() {
		ptr := e.getLang()
		if ptr == nil {
			e.initErr = errNilLanguage
			return
		}
		e.lang = sitter.NewLanguage(ptr)

		if e.getQuery != nil {
			pattern := e.getQuery("tags")
			if len(pattern) > 0 {
				q, err := prequery.NewPreparedQuery(string(pattern), e.lang)
				if err == nil {
					e.tagsQ = q
				}
				// Compile failure is non-fatal: drop to walker.
			}
		}
	})
	return e.initErr
}

// Parse the file source using parser context and generate graph nodes and associated edges.
//
// Parameters:
//   - filePath is the path to the file to parse.
//   - src is the file source code.
//   - pc is the read-only parser context, may be nil.
//
// Returns: the single-file extraction result, or a parse error.
func (e *Extractor) Extract(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	if err := e.init(); err != nil {
		return nil, err
	}

	tree, err := prequery.ParseFile(src, e.lang)
	if err != nil {
		return nil, err
	}
	defer tree.Close()

	root := tree.RootNode()

	result := &basetypes.ExtractionResult{}
	fileNode := basetypes.PrepareFileNode(basetypes.FileNodeSpec{
		Name:     filePath,
		FilePath: filePath,
		EndLine:  int(root.EndPoint().Row) + 1,
		Language: e.language,
	}, pc)
	result.AddNode(fileNode)

	em := tsemitter.NewNodeEmitter(root, filePath, fileNode.ID, e.language, result)
	em.Context = pc

	if e.language == "vue" {
		e.extractVueScript(root, src, &em)
	} else if e.tagsQ != nil {
		e.extractByTags(root, src, &em)
	} else {
		e.extractByWalker(root, src, &em)
	}
	e.extractImports(root, src, &em)

	langutils.FillPkgNames(&em)
	return result, nil
}

// extractImports performs a supplementary scan of import declarations in the AST to generate
// EdgeImports and EdgeContains. Independent of extractByTags/extractByWalker, ensuring that
// import relationships are captured regardless of which path is taken.
func (e *Extractor) extractImports(
	root *sitter.Node, src []byte, em *tsemitter.NodeEmitter,
) {
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if classifyKind(e.language, n.Type()) == basetypes.KindImport {
			if importPath := extractImportPathWalker(n, src); importPath != "" {
				emitImportEdgeWalker(em, importPath, n)
			}
			return
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(root)
}

// Compile-time check: ensures Extractor fully implements the basetypes.Extractor interface.
var _ basetypes.Extractor = (*Extractor)(nil)
