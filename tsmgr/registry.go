package tsmgr

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"

	"github.com/winezer0/parser/basetypes"
	detect "github.com/winezer0/parser/langmeta/detect"
	"github.com/winezer0/parser/pipeline"
)

// Registry is a registration manager that maintains mappings between programming languages,
// file extensions, exact file names, and code extractors.
type Registry struct {
	mu         sync.RWMutex
	extractors map[string]basetypes.Extractor // language name -> corresponding extractor
	extMap     map[string]string              // file extension (with leading dot) -> language name
	nameMap    map[string]string              // exact file name (e.g. Makefile, Dockerfile) -> language name
	closed     bool
}

// NewRegistry creates an empty Registry instance.
func NewRegistry() *Registry {
	return &Registry{
		extractors: make(map[string]basetypes.Extractor),
		extMap:     make(map[string]string),
		nameMap:    make(map[string]string),
	}
}

// Register adds an extractor and rejects duplicate languages or matching rules.
func (r *Registry) Register(e basetypes.Extractor) error {
	return r.registerWithOptions(e, nil, false)
}

// Replace explicitly replaces the extractor for an already registered language.
func (r *Registry) Replace(e basetypes.Extractor) error {
	return r.registerWithOptions(e, nil, true)
}

func (r *Registry) registerWithOptions(e basetypes.Extractor, options *pipeline.ExtractOptions, replace bool) error {
	if r == nil {
		return errors.New("registry is nil")
	}
	if isNilExtractor(e) {
		return errors.New("extractor is nil")
	}
	if options != nil {
		e = pipeline.ApplyExtractOptions(e, *options)
	}
	lang := strings.ToLower(strings.TrimSpace(e.Language()))
	if lang == "" {
		return errors.New("extractor language is empty")
	}
	exts, names := extractorMappings(e)

	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return errors.New("registry is closed")
	}
	previous, exists := r.extractors[lang]
	if exists && !replace {
		r.mu.Unlock()
		return fmt.Errorf("language %q is already registered", lang)
	}
	if replace && !exists {
		r.mu.Unlock()
		return fmt.Errorf("language %q is not registered", lang)
	}
	if err := validateMappings(r.extMap, exts, lang, "extension"); err != nil {
		r.mu.Unlock()
		return err
	}
	if err := validateMappings(r.nameMap, names, lang, "file name"); err != nil {
		r.mu.Unlock()
		return err
	}
	if exists {
		removeMappings(r.extMap, lang)
		removeMappings(r.nameMap, lang)
	}
	r.extractors[lang] = e
	for ext := range exts {
		r.extMap[ext] = lang
	}
	for name := range names {
		r.nameMap[name] = lang
	}
	r.mu.Unlock()

	if exists && !sameExtractor(previous, e) {
		return closeExtractor(lang, previous)
	}
	return nil
}

func extractorMappings(e basetypes.Extractor) (map[string]struct{}, map[string]struct{}) {
	exts := make(map[string]struct{})
	names := make(map[string]struct{})
	for _, raw := range e.Extensions() {
		value := strings.ToLower(strings.TrimSpace(raw))
		if value == "" {
			continue
		}
		if strings.HasPrefix(value, ".") {
			exts[value] = struct{}{}
			continue
		}
		names[value] = struct{}{}
	}
	return exts, names
}

func isNilExtractor(e basetypes.Extractor) bool {
	if e == nil {
		return true
	}
	value := reflect.ValueOf(e)
	switch value.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Map, reflect.Func, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func validateMappings(current map[string]string, mappings map[string]struct{}, lang, kind string) error {
	for value := range mappings {
		if owner, exists := current[value]; exists && owner != lang {
			return fmt.Errorf("%s %q is already mapped to language %q", kind, value, owner)
		}
	}
	return nil
}

func removeMappings(current map[string]string, lang string) {
	for value, owner := range current {
		if owner == lang {
			delete(current, value)
		}
	}
}

func closeExtractor(lang string, extractor basetypes.Extractor) error {
	closer, ok := extractor.(io.Closer)
	if !ok {
		return nil
	}
	if err := closer.Close(); err != nil {
		return fmt.Errorf("close extractor %q: %w", lang, err)
	}
	return nil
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

// Close releases resources owned by all registered extractors. Repeated calls are safe.
// Call Close only after all extraction using this registry has completed; lookups return borrowed extractors.
func (r *Registry) Close() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil
	}
	r.closed = true
	extractors := r.extractors
	r.extractors = make(map[string]basetypes.Extractor)
	r.extMap = make(map[string]string)
	r.nameMap = make(map[string]string)
	r.mu.Unlock()

	langs := make([]string, 0, len(extractors))
	for lang := range extractors {
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	var firstErr error
	for _, lang := range langs {
		if err := closeExtractor(lang, extractors[lang]); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// GetByLanguage looks up the extractor for a given language name.
func (r *Registry) GetByLanguage(lang string) (basetypes.Extractor, bool) {
	if r == nil {
		return nil, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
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
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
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
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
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
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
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
func (r *Registry) RegisterAll() error {
	return r.RegisterAllWithOptions(pipeline.DefaultExtractOptions())
}

// RegisterAllWithOptions registers built-in extractors with the supplied options.
func (r *Registry) RegisterAllWithOptions(options pipeline.ExtractOptions) error {
	if r == nil {
		return errors.New("registry is nil")
	}
	return registerLanguages(r, &options)
}
