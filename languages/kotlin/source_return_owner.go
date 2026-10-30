package kotlin

import "github.com/winezer0/parser/tsitter"

// ktDirectCallableReturn excludes nonlocal lambda returns whose destination needs inline/label resolution.
func ktDirectCallableReturn(node *tsitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case operationCallableKind0, operationCallableKind3:
			return true
		case operationCallableKind2:
			return false
		}
	}
	return false
}
