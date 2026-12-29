package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/tsitter"
)

// memberReceiver checks the declared owner before bounded smart-pointer dereference.
// Containers and synchronization guards require explicit extraction operations.
func (context rustExpressionContext) memberReceiver(raw, member string, method bool, site *tsitter.Node) string {
	declared := resolveRustTypeForMembers(raw)
	for depth := 0; depth < 8 && raw != ""; depth++ {
		owner := resolveRustTypeForMembers(raw)
		if context.hasMember(owner, member, method) {
			return owner
		}
		if !context.standardDerefOwner(owner, site) {
			break
		}
		raw = context.typeReference(unwrapRustSingleTypeArg(raw), site)
	}
	return declared
}

// hasMember consults existing source and catalog declarations without name-only inference.
func (context rustExpressionContext) hasMember(owner, member string, method bool) bool {
	handler := &RustHandler{}
	if !method {
		return handler.findRustFieldNodeID(context.result, owner, member) != ""
	}
	if findRustMethodNodeID(context.methods, owner, member) != "" {
		return true
	}
	_, found := stdlib.LookupReceiverMethodByReceiver(basetypes.LanguageRust, owner, member)
	return found
}

// standardDerefOwner rejects source and dependency types that share smart-pointer names.
func (context rustExpressionContext) standardDerefOwner(owner string, site *tsitter.Node) bool {
	base, _ := splitRustGeneric(owner)
	if unwrapRustSingleTypeArg(base+"<T>") == "" {
		return false
	}
	head := strings.Split(base, "::")[0]
	selected := context.lookup(head, basetypes.LexicalNamespaceType, site)
	if selected.State == basetypes.LexicalAbsent {
		return base == "Box" || strings.HasPrefix(base, "std::") || strings.HasPrefix(base, "alloc::")
	}
	return selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalImport &&
		(stdlib.IsStdLib(basetypes.LanguageRust, selected.Binding.TypeName))
}
