package arity

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ParameterKind classifies a declared parameter for range construction.
type ParameterKind int

const (
	ParameterRequired ParameterKind = iota
	ParameterOptional
	ParameterVariadic
	ParameterIgnored
)

// ParameterClassifier supplies language-specific parameter classification.
type ParameterClassifier func(node *sitter.Node, src []byte) ParameterKind

func IntPtr(v int) *int {
	return &v
}

func CountNamedChildren(node *sitter.Node) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	n := int(node.NamedChildCount())
	return basetypes.ArityPtr(basetypes.ExactArity(n))
}

func CountFieldNamedChildren(node *sitter.Node, field string) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	return CountNamedChildren(node.ChildByFieldName(field))
}

// CountParameterRange counts required, optional, and variadic parameter children.
func CountParameterRange(node *sitter.Node, src []byte) *basetypes.ArityRange {
	return CountParameters(node, src, defaultParameterClassifier)
}

// CountGoParameters counts names in grouped declarations without inspecting nested types.
func CountGoParameters(node *sitter.Node) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	required := 0
	variadic := false
	for i := 0; i < int(node.NamedChildCount()); i++ {
		decl := node.NamedChild(i)
		if decl.Type() == "variadic_parameter_declaration" {
			variadic = true
			continue
		}
		if decl.Type() != "parameter_declaration" {
			continue
		}
		names := 0
		for j := 0; j < int(decl.ChildCount()); j++ {
			if decl.FieldNameForChild(j) == "name" {
				names++
			}
		}
		if names == 0 {
			names = 1
		}
		required += names
	}
	if variadic {
		return basetypes.ArityPtr(mustArityRange(required, nil))
	}
	return basetypes.ArityPtr(basetypes.ExactArity(required))
}

// CountParameters counts parameters using a caller-provided classifier.
func CountParameters(node *sitter.Node, src []byte, classify ParameterClassifier) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	if classify == nil {
		classify = defaultParameterClassifier
	}
	total := 0
	required := 0
	variadic := false
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		classification := classify(child, src)
		if classification == ParameterIgnored {
			continue
		}
		total++
		if classification == ParameterVariadic {
			variadic = true
			continue
		}
		if classification == ParameterRequired {
			required++
		}
		if classification == ParameterOptional {
			continue
		}
	}
	if variadic {
		return basetypes.ArityPtr(mustArityRange(required, nil))
	}
	return basetypes.ArityPtr(mustArityRange(required, IntPtr(total)))
}

// CountFieldParameters counts parameters under a named field using a classifier.
func CountFieldParameters(node *sitter.Node, field string, src []byte, classify ParameterClassifier) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	return CountParameters(node.ChildByFieldName(field), src, classify)
}

// CountFieldParameterRange counts parameters under a named field.
func CountFieldParameterRange(node *sitter.Node, field string, src []byte) *basetypes.ArityRange {
	return CountFieldParameters(node, field, src, defaultParameterClassifier)
}

// CountArguments counts actual arguments, returning nil when an expansion prevents exact counting.
func CountArguments(node *sitter.Node) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	count := 0
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Inner().IsExtra() {
			continue
		}
		count++
		kind := strings.ToLower(child.Type())
		if kind == "parameter_pack_expansion" || strings.Contains(kind, "spread") || strings.Contains(kind, "splat") || strings.Contains(kind, "variadic") || strings.Contains(kind, "unpack") {
			return nil
		}
	}
	return basetypes.ArityPtr(basetypes.ExactArity(count))
}

// CountFieldArguments counts actual arguments under a named field.
func CountFieldArguments(node *sitter.Node, field string) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	return CountArguments(node.ChildByFieldName(field))
}

func defaultParameterClassifier(node *sitter.Node, src []byte) ParameterKind {
	if node == nil {
		return ParameterIgnored
	}
	kind := strings.ToLower(node.Type())
	text := ""
	if src != nil {
		text = node.Content(src)
	}
	if isVariadicParameter(kind) || strings.Contains(text, "...") || strings.Contains(text, "vararg") {
		return ParameterVariadic
	}
	if isOptionalParameter(kind) || strings.Contains(text, "=") {
		return ParameterOptional
	}
	return ParameterRequired
}

func isVariadicParameter(kind string) bool {
	return strings.Contains(kind, "variadic") || strings.Contains(kind, "rest") || strings.Contains(kind, "splat") || strings.Contains(kind, "spread")
}

func isOptionalParameter(kind string) bool {
	return strings.Contains(kind, "optional") || strings.Contains(kind, "default")
}

func mustArityRange(min int, max *int) basetypes.ArityRange {
	rangeValue, err := basetypes.NewArityRange(min, max)
	if err != nil {
		return basetypes.ArityRange{}
	}
	return rangeValue
}
