package php

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// stampPhpBooleanArguments records syntax only; it does not resolve constants or option semantics.
func stampPhpBooleanArguments(meta map[string]any, call *tsitter.Node, src []byte) {
	if call == nil || meta == nil {
		return
	}
	args, ok := phpPositionalArgumentValues(call)
	if !ok {
		return
	}
	var values []string
	for i, value := range args {
		if value.Type() != "boolean" {
			continue
		}
		literal := strings.ToLower(strings.TrimSpace(value.Content(src)))
		if literal == "true" || literal == "false" {
			values = append(values, strconv.Itoa(basetypes.ParameterIndexFromZeroBased(i))+":"+literal)
		}
	}
	if len(values) > 0 {
		meta[basetypes.MetaCallBooleanArguments] = values
	}
}
