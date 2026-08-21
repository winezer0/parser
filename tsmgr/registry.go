package tsmgr

import (
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
	detect "github.com/winezer0/parser/langmeta/detect"
	"github.com/winezer0/parser/pipeline"
)

// Registry is a registration manager that maintains mappings between programming languages,
// file extensions, exact file names, and code extractors.
type Registry struct {
	extractors map[string]basetypes.Extractor // language name -> corresponding extractor
	extMap     map[string]string              // file extension (with leading dot) -> language name
	nameMap    map[string]string              // exact file name (e.g. Makefile, Dockerfile) -> language name
	options    *pipeline.ExtractOptions
}

// NewRegistry creates an empty Registry instance.
func NewRegistry() *Registry {
	return &Registry{
		extractors: make(map[string]basetypes.Extractor),
		extMap:     make(map[string]string),
		nameMap:    make(map[string]string),
	}
}

// Register registers an extractor and associates it with its file matching rules.
// Iterates over the extractor's configured extensions: entries starting with a dot are treated
// as file extensions; the rest are treated as exact file names (e.g. Makefile, CMakeLists.txt).
// Each is mapped accordingly.
func (r *Registry) Register(e basetypes.Extractor) {
	if r == nil || e == nil {
		return
	}
	if r.options != nil {
		e = pipeline.ApplyExtractOptions(e, *r.options)
	}
	lang := strings.ToLower(strings.TrimSpace(e.Language()))
	if lang == "" {
		return
	}
	if previous, exists := r.extractors[lang]; exists && !sameExtractor(previous, e) {
		if closer, ok := previous.(io.Closer); ok {
			_ = closer.Close()
		}
	}
	r.extractors[lang] = e
	for _, s := range e.Extensions() {
		s = strings.ToLower(strings.TrimSpace(s))
		if s == "" {
			continue
		}
		if strings.HasPrefix(s, ".") {
			r.extMap[s] = lang
		} else {
			r.nameMap[s] = lang
		}
	}
}

// sameExtractor reports whether two pointer-backed extractors refer to the same instance.
// Interface values are deliberately not compared directly because custom extractors may be
// backed by non-comparable concrete types.
func sameExtractor(a, b basetypes.Extractor) bool {
	av, bv := reflect.ValueOf(a), reflect.ValueOf(b)
	if !av.IsValid() || !bv.IsValid() || av.Type() != bv.Type() || av.Kind() != reflect.Ptr {
		return false
	}
	return av.Pointer() == bv.Pointer()
}

// Close releases resources owned by all registered extractors.
// Call Close only after all extraction using this registry has completed.
// Repeated calls are safe because the built-in handlers close idempotently.
func (r *Registry) Close() error {
	if r == nil {
		return nil
	}
	var firstErr error
	for lang, extractor := range r.extractors {
		closer, ok := extractor.(io.Closer)
		if !ok {
			continue
		}
		if err := closer.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("close extractor %q: %w", lang, err)
		}
	}
	return firstErr
}

// GetByLanguage looks up the extractor for a given language name.
func (r *Registry) GetByLanguage(lang string) (basetypes.Extractor, bool) {
	if r == nil {
		return nil, false
	}
	e, ok := r.extractors[strings.ToLower(strings.TrimSpace(lang))]
	return e, ok
}

// GetByExtension looks up the extractor for a given file extension.
// Automatically prepends a leading dot if the caller passes an extension without one.
func (r *Registry) GetByExtension(ext string) (basetypes.Extractor, bool) {
	if r == nil {
		return nil, false
	}
	ext = strings.ToLower(strings.TrimSpace(ext))
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	lang, ok := r.extMap[ext]
	if !ok {
		return nil, false
	}
	return r.extractors[lang], true
}

// DetectLanguage determines the programming language from the file path name only.
// Matches solely by extension / exact file name rules without reading file content;
// equivalent to calling DetectLanguageContent with nil content.
func (r *Registry) DetectLanguage(filePath string) (string, bool) {
	return r.DetectLanguageContent(filePath, nil)
}

// DetectLanguageContent determines the programming language from both file path and content.
// When content is provided, ambiguous extensions can be further disambiguated. Detection priority:
//  1. Exact file name match (e.g. Makefile, CMakeLists.txt)
//  2. Compound extension (e.g. .blade.php, .html.erb)
//  3. Single file extension (e.g. .go); for ambiguous extensions like .h and .m, reads content
//     to distinguish C / C++ / Objective-C, etc.
//  4. When no extension is recognized, inspects the first-line #! interpreter directive and
//     matches the language by the script interpreter name.
//
// Passing nil content performs name-only detection, identical to DetectLanguage.
func (r *Registry) DetectLanguageContent(filePath string, content []byte) (string, bool) {
	if r == nil {
		return "", false
	}
	// Extract the bare file name.
	base := filepath.Base(filePath)
	lookupBase := strings.ToLower(base)
	// 1. Prioritize exact file name match.
	if lang, ok := r.nameMap[lookupBase]; ok {
		return lang, true
	}
	// 2. Match compound extension.
	if idx := strings.LastIndex(base, "."); idx > 0 {
		if prev := strings.LastIndex(base[:idx], "."); prev >= 0 {
			if lang, ok := r.extMap[strings.ToLower(base[prev:])]; ok {
				return lang, true
			}
		}
	}
	// 3. Match single extension.
	ext := strings.ToLower(filepath.Ext(filePath))
	if lang, ok := r.extMap[ext]; ok {
		// For ambiguous extensions, perform content-based disambiguation.
		// Ambiguous extensions (.h, .m) are content-probed; the refined language is used
		// only when an extractor is registered for it.
		if refined, refok := detect.DetectAmbiguousExt(ext, content); refok {
			if _, registered := r.extractors[refined]; registered {
				return refined, true
			}
		}
		return lang, true
	}
	// 4. Extension unrecognized; try parsing the #! interpreter line at the file head.
	if lang, ok := detect.DetectShebang(content); ok {
		if _, registered := r.extractors[lang]; registered {
			return lang, true
		}
	}
	return "", false
}

// SupportedLanguages returns the names of all currently registered programming languages.
func (r *Registry) SupportedLanguages() []string {
	if r == nil {
		return nil
	}
	langs := make([]string, 0, len(r.extractors))
	for lang := range r.extractors {
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	return langs
}

// RegisterAll registers all built-in language extractors into the current Registry.
// The registration scope is selected by build tag:
//   - default (slim): 12 semantic extractors
//   - full: 12 semantic extractors; the full tag currently does not add extractors
//
// Logically identical to the package-level RegisterAll function; provided as a Registry method
// for chaining convenience.
func (r *Registry) RegisterAll() {
	r.RegisterAllWithOptions(pipeline.DefaultExtractOptions())
}

// RegisterAllWithOptions 注册全部内置语言提取器，并将可选解析阶段配置传给支持该配置的提取器。
// options 为解析阶段配置；无返回值。
func (r *Registry) RegisterAllWithOptions(options pipeline.ExtractOptions) {
	if r == nil {
		return
	}
	r.options = &options
	defer func() { r.options = nil }()
	registerLanguages(r)
}
