package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

const phpCurlTimeoutOption = "CURLOPT_TIMEOUT"

// phpCurlArrayReturnTransferValue accepts only literal content-mode options with a known sink.
func (w *phpFlowWalker) phpCurlArrayReturnTransferValue(expression *sitter.Node) (*sitter.Node, *sitter.Node, bool) {
	for expression != nil && (expression.Type() == "argument" || expression.Type() == "parenthesized_expression") {
		if expression.NamedChildCount() != 1 {
			return nil, nil, false
		}
		expression = expression.NamedChild(0)
	}
	if expression == nil || expression.Type() != "array_creation_expression" {
		return nil, nil, false
	}

	var option, value *sitter.Node
	for i := 0; i < int(expression.NamedChildCount()); i++ {
		entry := expression.NamedChild(i)
		if entry == nil || entry.Type() != "array_element_initializer" || entry.NamedChildCount() != 2 {
			return nil, nil, false
		}
		key, entryValue := entry.NamedChild(0), entry.NamedChild(1)
		name, ok := w.phpCurlArrayOptionName(key)
		if !ok {
			return nil, nil, false
		}
		switch name {
		case phpCurlReturnTransferOption:
			if option != nil || !phpCurlBooleanOptionValue(entryValue, w.src) {
				return nil, nil, false
			}
			option, value = key, entryValue
		case phpCurlTimeoutOption:
			if entryValue == nil || entryValue.Type() != "integer" {
				return nil, nil, false
			}
		default:
			return nil, nil, false
		}
	}
	return option, value, true
}

// phpCurlArrayOptionName resolves only unshadowed global option constants supported by this model.
func (w *phpFlowWalker) phpCurlArrayOptionName(option *sitter.Node) (string, bool) {
	if option == nil || option.Type() != "name" || w.expressions == nil {
		return "", false
	}
	name := strings.TrimSpace(option.Content(w.src))
	if name != phpCurlReturnTransferOption && name != phpCurlTimeoutOption {
		return "", false
	}
	if w.expressions.namespaceAt(option) != "" || w.expressions.lookup(name, basetypes.LexicalNamespaceConstant, option).State != basetypes.LexicalAbsent {
		return "", false
	}
	return name, true
}

// phpCurlBooleanOptionValue accepts an explicit true or false literal.
func phpCurlBooleanOptionValue(value *sitter.Node, source []byte) bool {
	if value == nil || value.Type() != "boolean" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(value.Content(source))) {
	case "true", "false":
		return true
	default:
		return false
	}
}
