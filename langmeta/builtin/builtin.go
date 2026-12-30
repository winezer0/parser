// Package builtin provides language built-in symbol detection and ToNode generation.
// All node IDs are generated uniformly at runtime via direct ToNode{...} construction — no
// hardcoded strings.
//
// This package maintains a global built-in symbol registry per language, auto-populated by each
// data_<lang>.yaml file's loader. All public APIs are concurrency-safe.
package builtin

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/winezer0/parser/basetypes"

	"github.com/winezer0/parser/contenthash"
)

// CatalogVersion identifies the built-in symbol catalog used by analysis.
const CatalogVersion = 7

// langBuiltins is the complete built-in symbol table for a single language.
type langBuiltins struct {
	Language       string
	Entries        map[string]map[basetypes.NodeKind]*basetypes.ArityRange
	AsyncArguments map[string]map[basetypes.NodeKind]int
	Callables      map[string]map[basetypes.NodeKind]Callable
}

// registry is the global registry indexed by language name.
var (
	registry        = map[string]*langBuiltins{}
	registryMu      sync.RWMutex
	fingerprintOnce sync.Once
	fingerprint     string
)

// Register registers a language's built-in symbol table (called from init()).
// Parameter entries maps symbol names to kinds; the table is immutable after registration.
func Register(lang string, entries map[string]basetypes.NodeKind) {
	symbols := make(map[string]map[basetypes.NodeKind]*basetypes.ArityRange, len(entries))
	for name, kind := range entries {
		symbols[name] = map[basetypes.NodeKind]*basetypes.ArityRange{kind: nil}
	}
	registerSymbols(lang, symbols, nil, nil)
}

// registerSymbols registers the complete multi-kind catalog for one language.
func registerSymbols(lang string, entries map[string]map[basetypes.NodeKind]*basetypes.ArityRange, asyncArguments map[string]map[basetypes.NodeKind]int, callables map[string]map[basetypes.NodeKind]Callable) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[lang] = &langBuiltins{
		Language:       lang,
		Entries:        entries,
		AsyncArguments: asyncArguments,
		Callables:      callables,
	}
}

// LookupAsyncPayloadArgument returns an exact built-in task payload contract without wildcard inference.
func LookupAsyncPayloadArgument(lang, name string, kind basetypes.NodeKind) int {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if language := registry[lang]; language != nil {
		return language.AsyncArguments[name][kind]
	}
	return 0
}

// LookupKind reports whether a built-in name has the requested node kind.
func LookupKind(lang, name string, kind basetypes.NodeKind) bool {
	registryMu.RLock()
	defer registryMu.RUnlock()
	_, ok := lookupArity(lang, name, kind)
	return ok
}

// AcceptsCall rejects known argument ranges that conflict with builtin metadata.
func AcceptsCall(lang, name string, kind basetypes.NodeKind, actual *basetypes.ArityRange) bool {
	registryMu.RLock()
	defer registryMu.RUnlock()
	expected, ok := lookupArity(lang, name, kind)
	return ok && (expected == nil || actual == nil || expected.Intersects(*actual))
}

// LookupArity returns an independent copy of a builtin's declared argument range.
func LookupArity(lang, name string, kind basetypes.NodeKind) (*basetypes.ArityRange, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	value, ok := lookupArity(lang, name, kind)
	if value == nil {
		return nil, ok
	}
	copyValue := *value
	if value.Max != nil {
		max := *value.Max
		copyValue.Max = &max
	}
	return &copyValue, ok
}

// lookupArity reads one exact or wildcard entry while the registry lock is held.
func lookupArity(lang, name string, kind basetypes.NodeKind) (*basetypes.ArityRange, bool) {
	lb, ok := registry[lang]
	if !ok {
		return nil, false
	}
	if kinds, exists := lb.Entries[name]; exists {
		arity, ok := kinds[kind]
		return arity, ok
	}
	if method := wildcardMethodName(name); method != "" {
		arity, ok := lb.Entries["*."+method][kind]
		return arity, ok
	}
	return nil, false
}

// CatalogFingerprint changes whenever effective built-in symbol metadata changes.
func CatalogFingerprint() string {
	fingerprintOnce.Do(func() {
		registryMu.RLock()
		defer registryMu.RUnlock()
		languages := make([]string, 0, len(registry))
		for language := range registry {
			languages = append(languages, language)
		}
		sort.Strings(languages)
		entries := make([]string, 0)
		for _, language := range languages {
			names := make([]string, 0, len(registry[language].Entries))
			for name := range registry[language].Entries {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				kinds := make([]string, 0, len(registry[language].Entries[name]))
				for kind := range registry[language].Entries[name] {
					kinds = append(kinds, string(kind))
				}
				sort.Strings(kinds)
				for _, kind := range kinds {
					arity := catalogArityString(registry[language].Entries[name][basetypes.NodeKind(kind)])
					argument := registry[language].AsyncArguments[name][basetypes.NodeKind(kind)]
					entries = append(entries, language+"\x00"+name+"\x00"+kind+"\x00"+arity+"\x00"+strconv.Itoa(argument))
				}
			}
		}
		payload, err := json.Marshal(struct {
			Entries  []string
			Registry map[string]*langBuiltins
		}{entries, registry})
		if err != nil {
			fingerprint = "unavailable"
			return
		}
		fingerprint = contenthash.FullHex(payload)
	})
	return fingerprint
}

// catalogArityString preserves unknown arity in the catalog fingerprint.
func catalogArityString(arity *basetypes.ArityRange) string {
	if arity == nil {
		return ""
	}
	return arity.String()
}

// LookupUnique returns the kind only when a built-in name has one meaning.
func LookupUnique(lang, name string) (basetypes.NodeKind, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if lb, ok := registry[lang]; ok {
		if kinds, ok := lb.Entries[name]; ok {
			return uniqueKind(kinds)
		}
		if method := wildcardMethodName(name); method != "" {
			return uniqueKind(lb.Entries["*."+method])
		}
	}
	return "", false
}

func uniqueKind(kinds map[basetypes.NodeKind]*basetypes.ArityRange) (basetypes.NodeKind, bool) {
	if len(kinds) != 1 {
		return "", false
	}
	for kind := range kinds {
		return kind, true
	}
	return "", false
}

// IsBuiltin reports whether a symbol is a built-in of the given language.
// Parameter lang is the language name; name is the symbol name.
func IsBuiltin(lang, name string) bool {
	registryMu.RLock()
	defer registryMu.RUnlock()
	lb, ok := registry[lang]
	if !ok {
		return false
	}
	if len(lb.Entries[name]) != 0 {
		return true
	}
	method := wildcardMethodName(name)
	return method != "" && len(lb.Entries["*."+method]) != 0
}

// GetLanguageBuiltins returns a copy of the full built-in symbol table for a language.
// Parameter lang is the language name; returns nil if the language is not registered.
func GetLanguageBuiltins(lang string) map[string][]basetypes.NodeKind {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if lb, ok := registry[lang]; ok {
		out := make(map[string][]basetypes.NodeKind, len(lb.Entries))
		for name, kinds := range lb.Entries {
			values := make([]basetypes.NodeKind, 0, len(kinds))
			for kind := range kinds {
				values = append(values, kind)
			}
			sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
			out[name] = values
		}
		return out
	}
	return nil
}

// MakeToNodeWithKind generates a built-in target with an explicit kind.
func MakeToNodeWithKind(lang, name string, kind basetypes.NodeKind) basetypes.ToNode {
	tn := basetypes.ToNode{NodeKind: kind, Language: lang, Name: name, SystemLayer: basetypes.SystemLayerBuiltin, IsResolved: true}
	if kind == basetypes.KindMethod {
		if dot := strings.LastIndexByte(name, '.'); dot > 0 && dot+1 < len(name) && name[dot-1] != '*' {
			tn.TypeName = name[:dot]
			tn.Method = name[dot+1:]
			tn.Name = tn.Method
		}
	}
	return tn
}

// GetRegisteredLanguages returns the list of registered languages.
func GetRegisteredLanguages() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()
	langs := make([]string, 0, len(registry))
	for lang := range registry {
		langs = append(langs, lang)
	}
	return langs
}

func wildcardMethodName(name string) string {
	if dot := strings.LastIndexByte(name, '.'); dot >= 0 && dot+1 < len(name) {
		return name[dot+1:]
	}
	return ""
}
