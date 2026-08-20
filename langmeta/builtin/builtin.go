// Package builtin provides language built-in symbol detection and ToNode generation.
// All node IDs are generated uniformly at runtime via direct ToNode{...} construction — no
// hardcoded strings.
//
// This package maintains a global built-in symbol registry per language, auto-populated by each
// data_<lang>.go file's init(). All public APIs are concurrency-safe.
package builtin

import (
	"strings"
	"sync"

	"github.com/winezer0/parser/basetypes"
)

// langBuiltins is the complete built-in symbol table for a single language.
type langBuiltins struct {
	Language string
	Entries  map[string]basetypes.NodeKind // name → node kind
}

// registry is the global registry indexed by language name.
var (
	registry   = map[string]*langBuiltins{}
	registryMu sync.RWMutex
)

// Register registers a language's built-in symbol table (called from init()).
// Parameter entries maps symbol names to kinds; the table is immutable after registration.
func Register(lang string, entries map[string]basetypes.NodeKind) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[lang] = &langBuiltins{
		Language: lang,
		Entries:  entries,
	}
}

// Lookup finds a built-in symbol and returns its kind and whether it was found.
// Parameter lang is the language name; name is the symbol name.
func Lookup(lang, name string) (basetypes.NodeKind, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if lb, ok := registry[lang]; ok {
		if kind, ok := lb.Entries[name]; ok {
			return kind, true
		}
		if method := wildcardMethodName(name); method != "" {
			kind, ok := lb.Entries["*."+method]
			return kind, ok
		}
	}
	return basetypes.NodeKind(""), false
}

// IsBuiltin reports whether a symbol is a built-in of the given language.
// Parameter lang is the language name; name is the symbol name.
func IsBuiltin(lang, name string) bool {
	_, ok := Lookup(lang, name)
	return ok
}

// GetLanguageBuiltins returns a copy of the full built-in symbol table for a language.
// Parameter lang is the language name; returns nil if the language is not registered.
func GetLanguageBuiltins(lang string) map[string]basetypes.NodeKind {
	registryMu.RLock()
	defer registryMu.RUnlock()
	if lb, ok := registry[lang]; ok {
		out := make(map[string]basetypes.NodeKind, len(lb.Entries))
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
	kind, ok := Lookup(lang, name)
	if !ok {
		// Callers may use MakeToNode for a callable that is known to be
		// builtin even when it is not present in the registry.
		kind = basetypes.KindFunction
	}
	tn := basetypes.ToNode{NodeKind: kind, Language: lang, Name: name, IsResolved: true}
	if kind == basetypes.KindMethod {
		if dot := strings.LastIndexByte(name, '.'); dot > 0 && dot+1 < len(name) && name[dot-1] != '*' {
			tn.TypeName = name[:dot]
			tn.Method = name[dot+1:]
			tn.Name = tn.Method
		}
	}
	return tn
}

// MakeToNodeID generates the canonical node ID string for a built-in symbol.
// Constructs via basetypes.ToNode{...} and calls ToNodeID().
// Parameter lang is the language name; name is the symbol name.
func MakeToNodeID(lang, name string) string {
	return MakeToNode(lang, name).ToNodeID()
}

// MakeToNodeIDWithContext generates a built-in symbol node ID with ParserContext.
func MakeToNodeIDWithContext(lang, name string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(MakeToNode(lang, name), pc)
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

func wildcardMethodName(name string) string {
	if dot := strings.LastIndexByte(name, '.'); dot >= 0 && dot+1 < len(name) {
		return name[dot+1:]
	}
	return ""
}
