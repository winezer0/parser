package builtin

import (
	"github.com/winezer0/parser/basetypes"
)

// Callable retains exact built-in signature, availability and behavior metadata.
type Callable struct {
	ReturnTypes  []string
	ContentModel *basetypes.ContentModel
	Availability basetypes.CallableAvailability
}

// LookupCallable reads exact metadata; wildcard names cannot prove behavior contracts.
func LookupCallable(language, name string, kind basetypes.NodeKind) (Callable, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	registered := registry[language]
	if registered == nil {
		return Callable{}, false
	}
	value, ok := registered.Callables[name][kind]
	value.ReturnTypes = append([]string(nil), value.ReturnTypes...)
	value.Availability.Platforms = append([]string(nil), value.Availability.Platforms...)
	return value, ok
}
