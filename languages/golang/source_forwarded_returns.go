package golang

import "github.com/winezer0/parser/tsitter"

// goDeclaredReturnArity counts only result declarations on the nearest enclosing callable.
func goDeclaredReturnArity(node *tsitter.Node) int {
	if node == nil {
		return 0
	}
	owner := goNamedReturnOwner(node)
	if owner == nil {
		return 0
	}
	results := owner.ChildByFieldName(namedReturnResultField)
	if results == nil {
		return 0
	}
	if results.Type() != goReturnParameterList {
		return 1
	}
	count := 0
	for index := uint32(0); index < results.NamedChildCount(); index++ {
		declaration := results.NamedChild(int(index))
		if declaration.Type() != namedReturnParameter {
			continue
		}
		names := goNamedReturnNames(declaration)
		if len(names) == 0 {
			count++
		} else {
			count += len(names)
		}
	}
	return count
}

const goReturnParameterList = "parameter_list"
