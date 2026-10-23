package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/kotlin/syntax"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/tsitter"
)

// kotlinCallArity reads actual arguments, including a lambda outside parentheses.
func kotlinCallArity(node *tsitter.Node) *basetypes.ArityRange {
	if node == nil || node.Type() != "call_expression" {
		return nil
	}
	suffix := kotlinFindChild(node, "call_suffix")
	if suffix == nil {
		return nil
	}
	count := 0
	args := kotlinFindValueArguments(node)
	if args != nil {
		actual := arity.CountArguments(args)
		if actual == nil {
			return nil
		}
		for i := 0; i < int(args.NamedChildCount()); i++ {
			if kotlinNodeHasChildType(args.NamedChild(i), "spread_expression") {
				return nil
			}
		}
		count = actual.Min
	}
	if kotlinFindChild(suffix, "annotated_lambda") != nil {
		count++
	} else if args == nil {
		return nil
	}
	return basetypes.ArityPtr(basetypes.ExactArity(count))
}

// kotlinArgCountByName reads a declaration signature for reflective targets.
func kotlinArgCountByName(result *basetypes.ExtractionResult, callerID string, name string) *basetypes.ArityRange {
	if result == nil {
		return nil
	}
	nodes := result.Nodes
	if result.FileFactIndex != nil {
		nodes = result.FileFactIndex.FunctionsNamed(name)
	}
	for _, node := range nodes {
		if node == nil || node.Name != name {
			continue
		}
		if node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod {
			continue
		}
		return node.ArgCount
	}
	return nil
}

// buildFuncRanges builds the shared function range index.
func buildFuncRanges(result *basetypes.ExtractionResult) *funcRange {
	return basetypes.BuildFuncRangeIndex(result)
}

// findEnclosingFunc finds the function containing the given line number.
func findEnclosingFunc(ranges *funcRange, line int) string {
	if ranges == nil {
		return ""
	}
	return ranges.FindEnclosingFunc(line)
}

// kotlinFieldOwnerAt selects the innermost emitted lambda or the named callable.
func kotlinFieldOwnerAt(site *tsitter.Node, result *basetypes.ExtractionResult, fallback string) string {
	if site == nil || result == nil {
		return fallback
	}
	for parent := site; parent != nil; parent = parent.Parent() {
		if parent.Type() != "lambda_literal" && parent.Type() != "anonymous_function" && parent.Type() != "function_declaration" {
			continue
		}
		line := int(parent.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(parent.StartPoint().Column)
		for _, node := range result.Nodes {
			if node != nil && (node.Kind == basetypes.KindClosure || node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) && node.StartLine == line && node.StartCol == col {
				return node.ID
			}
		}
	}
	return fallback
}

// funcRange is the shared read-only function range index.
type funcRange = basetypes.FuncRangeIndex

// findEnclosingKotlinContainer finds the class, object, or companion object container.
func findEnclosingKotlinContainer(node *tsitter.Node) *tsitter.Node {
	for current := node; current != nil; current = current.Parent() {
		switch current.Type() {
		case "class_declaration", "object_declaration", "companion_object":
			return current
		}
	}
	return nil
}

// kotlinContainerName reads the class or object container name.
func kotlinContainerName(node *tsitter.Node, src []byte) string {
	return syntax.ContainerName(node, src)
}

// kotlinThisReceiverType resolves this only in a directly enclosed class method.
func kotlinThisReceiverType(site *tsitter.Node, src []byte) string {
	for parent := site; parent != nil; parent = parent.Parent() {
		if parent.Type() == "lambda_literal" {
			return ""
		}
		if parent.Type() == "class_declaration" || parent.Type() == "object_declaration" || parent.Type() == "companion_object" {
			return kotlinContainerName(parent, src)
		}
	}
	return ""
}

// kotlinLocalShadowsField checks declarations visible at an unqualified write.
func kotlinLocalShadowsField(site *tsitter.Node, name string, query basetypes.LexicalQuery) bool {
	if site == nil {
		return false
	}
	if query == nil {
		return true
	}
	selected := query.Lookup(name, kotlinSourcePosition(site))
	if selected.State == basetypes.LexicalAbsent {
		return false
	}
	return selected.Binding.Kind != basetypes.LexicalField
}

func findEnclosingKotlinTypeOwner(node *tsitter.Node) *tsitter.Node {
	return syntax.EnclosingType(node)
}

func kotlinObjectName(node *tsitter.Node, src []byte) string {
	return syntax.ObjectName(node, src)
}

func kotlinIsCompanionObject(node *tsitter.Node, src []byte) bool {
	return syntax.IsCompanionObject(node, src)
}

// kotlinNodeHasChildType determines whether the node contains a direct child type.
func kotlinNodeHasChildType(node *tsitter.Node, typ string) bool {
	if node == nil {
		return false
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child != nil && child.Type() == typ {
			return true
		}
	}
	return false
}

// kotlinFindChild finds the first direct child of a matching type.
func kotlinFindChild(node *tsitter.Node, typ string) *tsitter.Node {
	return syntax.Child(node, typ)
}
