package golang

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// bindCallMemoryObject retains catalog-declared reference identity for the actual return slot.
func (w *goFlowWalker) bindCallMemoryObject(target string, position int, call *sitter.Node, previous goObjectBinding) {
	w.bindMemoryObject(target, goObjectBinding{}, false, call, previous)
	declared := catalogCallReturnTypeAtPosition(call, w.src, w.tenv, w.imports, position)
	if !strings.HasPrefix(declared, "*") && !strings.HasPrefix(declared, "[]") && !strings.HasPrefix(declared, "map[") {
		return
	}
	object := w.objects[target]
	object.reference = true
	w.storeMemoryObject(target, object, call, previous)
}
