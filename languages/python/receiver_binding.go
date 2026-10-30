package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	pyBuiltinModule       = "builtins"
	pyBuiltinClassmethod  = "classmethod"
	pyBuiltinStaticmethod = "staticmethod"
)

// classifyPyParameter distinguishes declaration parameters from separators and annotated splats.
func classifyPyParameter(param *sitter.Node, src []byte) arity.ParameterKind {
	name := extractPyParamName(param, src)
	if name == "" {
		return arity.ParameterIgnored
	}
	if strings.HasPrefix(name, "*") {
		return arity.ParameterVariadic
	}
	if param.Type() == "default_parameter" || param.Type() == "typed_default_parameter" {
		return arity.ParameterOptional
	}
	return arity.ParameterRequired
}

func pyDirectClassParent(defNode *sitter.Node, src []byte) (string, int) {
	if defNode == nil {
		return "", 0
	}
	parent := defNode.Parent()
	if parent == nil {
		return "", 0
	}
	pt := parent.Type()
	if pt == "block" {
		grandparent := parent.Parent()
		if grandparent != nil && grandparent.Type() == "class_definition" {
			return pyClassName(grandparent, src), int(grandparent.StartPoint().Row) + 1
		}
	}
	if pt == "decorated_definition" {
		decoratedParent := parent.Parent()
		if decoratedParent != nil && decoratedParent.Type() == "block" {
			gp := decoratedParent.Parent()
			if gp != nil && gp.Type() == "class_definition" {
				return pyClassName(gp, src), int(gp.StartPoint().Row) + 1
			}
		}
	}
	return "", 0
}

func pyClassName(classNode *sitter.Node, src []byte) string {
	nameNode := classNode.ChildByFieldName("name")
	if nameNode != nil {
		return nameNode.Content(src)
	}
	return ""
}

// countPyMethodArgs counts method parameters while excluding self and cls.
// It follows the same filtering logic as emitPyParamNodes so ArgCount stays aligned with emitted Param nodes.
func countPyMethodArgs(defNode *sitter.Node, src []byte) *basetypes.ArityRange {
	return arity.CountFieldParameters(defNode, "parameters", src, func(param *sitter.Node, src []byte) arity.ParameterKind {
		name := extractPyParamName(param, src)
		if name == "" || pyImplicitReceiver(defNode, param, src) {
			return arity.ParameterIgnored
		}
		return classifyPyParameter(param, src)
	})
}

// pyImplicitReceiver excludes only the leading bound-method receiver from explicit slots.
func pyImplicitReceiver(fn, param *sitter.Node, src []byte) bool {
	if fn == nil || param == nil {
		return false
	}
	className, _ := pyDirectClassParent(fn, src)
	if className == "" {
		return false
	}
	params := fn.ChildByFieldName("parameters")
	if params == nil || params.NamedChildCount() == 0 || params.NamedChild(0).StartByte() != param.StartByte() {
		return false
	}
	if strings.HasPrefix(extractPyParamName(param, src), "*") {
		return false
	}
	if parent := fn.Parent(); parent != nil && parent.Type() == "decorated_definition" {
		for i := 0; i < int(parent.NamedChildCount()); i++ {
			child := parent.NamedChild(i)
			if child.Type() == "decorator" {
				decorator := strings.TrimSpace(child.Content(src))
				if decorator == "@property" {
					continue
				}
				if strings.HasPrefix(decorator, "@") && pyModuleClassmethodAlias(fn, strings.TrimPrefix(decorator, "@"), src) {
					continue
				}
				return false
			}
		}
	}
	return true
}
