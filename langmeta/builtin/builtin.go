// Package builtin provides language built-in symbol detection and ToNode generation.
// All node IDs are generated uniformly at runtime via direct ToNode{...} construction — no
// hardcoded strings.
//
// This package maintains a global built-in symbol registry per language, auto-populated by each
// data_<lang>.go file's init(). All public APIs are concurrency-safe.
package builtin

import (
	"sync"

	"github.com/winezer0/parser/basetypes"
)

// BuiltinKind classifies a built-in symbol.
type BuiltinKind string

const (
	BuiltinFunc   BuiltinKind = "func"   // built-in function (e.g. append, len)
	BuiltinType   BuiltinKind = "type"   // built-in type (e.g. bool, int)
	BuiltinConst  BuiltinKind = "const"  // built-in constant (e.g. nil, true)
	BuiltinMethod BuiltinKind = "method" // built-in method (e.g. slice.append)
)

// langBuiltins is the complete built-in symbol table for a single language.
type langBuiltins struct {
	Language string
	Entries  map[string]BuiltinKind // name → kind
}

// registry is the global registry indexed by language name.
var (
	registry   = map[string]*langBuiltins{}
	registryMu sync.RWMutex
)

// Register registers a language's built-in symbol table (called from init()).
// Parameter entries maps symbol names to kinds; the table is immutable after registration.
func Register(lang string, entries map[string]BuiltinKind) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[lang] = &langBuiltins{
		Language: lang,
		Entries:  entries,
	}
}

// Lookup finds a built-in symbol and returns its kind and whether it was found.
// Parameter lang is the language name; name is the symbol name.
func Lookup(lang, name string) (BuiltinKind, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if lb, ok := registry[lang]; ok {
		kind, ok := lb.Entries[name]
		return kind, ok
	}
	return "", false
}

// IsBuiltin reports whether a symbol is a built-in of the given language.
// Parameter lang is the language name; name is the symbol name.
func IsBuiltin(lang, name string) bool {
	_, ok := Lookup(lang, name)
	return ok
}

// GetLanguageBuiltins returns a copy of the full built-in symbol table for a language.
// Parameter lang is the language name; returns nil if the language is not registered.
func GetLanguageBuiltins(lang string) map[string]BuiltinKind {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if lb, ok := registry[lang]; ok {
		out := make(map[string]BuiltinKind, len(lb.Entries))
		for k, v := range lb.Entries {
			out[k] = v
		}
		return out
	}
	return nil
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

// MakeToNode generates the corresponding ToNode for a built-in symbol.
// Delegates to basetypes.ToNode{...} for unified ID generation.
// Parameter lang is the language name; name is the symbol name.
func MakeToNode(lang, name string) basetypes.ToNode {
	return basetypes.ToNode{NodeKind: basetypes.KindBuiltin, Language: lang, Name: name, IsResolved: true}
}

// MakeToNodeID generates the canonical node ID string for a built-in symbol.
// Constructs via basetypes.ToNode{...} and calls ToNodeID().
// Parameter lang is the language name; name is the symbol name.
func MakeToNodeID(lang, name string) string {
	return MakeToNode(lang, name).ToNodeID()
}

// MakeToNodeIDWithContext generates a built-in symbol node ID with ParserContext.
func MakeToNodeIDWithContext(lang, name string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindBuiltin, Language: lang, Name: name, IsResolved: true},
		pc,
	)
}

// LookupAndMakeToNode finds a built-in symbol and generates its ToNode.
// Parameter lang is the language name; name is the symbol name.
// Returns the ToNode and whether it was found; when not found returns a zero-value ToNode and false.
func LookupAndMakeToNode(lang, name string) (basetypes.ToNode, bool) {
	if _, ok := Lookup(lang, name); ok {
		return MakeToNode(lang, name), true
	}
	return basetypes.ToNode{}, false
}
