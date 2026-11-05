package php

import "github.com/winezer0/parser/tsitter"

const phpCallArgumentEvidenceLimit = 1024

// phpPositionalArgumentValues rejects ambiguous slots before recording any evidence.
func phpPositionalArgumentValues(call *tsitter.Node) ([]*tsitter.Node, bool) {
	if call == nil {
		return nil, false
	}
	args := call.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() > phpCallArgumentEvidenceLimit {
		return nil, false
	}
	values := make([]*tsitter.Node, 0, args.NamedChildCount())
	for i := 0; i < int(args.NamedChildCount()); i++ {
		argument := args.NamedChild(i)
		if argument == nil || argument.Type() != "argument" || argument.NamedChildCount() != 1 {
			return nil, false
		}
		value := argument.NamedChild(0)
		if value == nil {
			return nil, false
		}
		if value.Type() == "variadic_unpacking" {
			return nil, false
		}
		for value.Type() == "parenthesized_expression" && value.NamedChildCount() == 1 {
			value = value.NamedChild(0)
			if value == nil {
				return nil, false
			}
		}
		values = append(values, value)
	}
	return values, true
}
