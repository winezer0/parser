package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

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
	if node == nil {
		return ""
	}
	if kotlinIsCompanionObject(node, src) {
		if owner := findEnclosingKotlinTypeOwner(node); owner != nil {
			return kotlinContainerName(owner, src)
		}
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_identifier", "simple_identifier":
			return strings.TrimSpace(child.Content(src))
		}
	}
	return ""
}

func findEnclosingKotlinTypeOwner(node *tsitter.Node) *tsitter.Node {
	for current := node.Parent(); current != nil; current = current.Parent() {
		if current.Type() == "class_declaration" {
			return current
		}
	}
	return nil
}

func kotlinObjectName(node *tsitter.Node, src []byte) string {
	if node == nil || (node.Type() != "object_declaration" && node.Type() != "companion_object") {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	text = strings.TrimPrefix(text, "companion object")
	text = strings.TrimPrefix(text, "object")
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	for _, sep := range []string{"{", ":", "\n"} {
		if idx := strings.Index(text, sep); idx >= 0 {
			text = text[:idx]
		}
	}
	return strings.TrimSpace(text)
}

func kotlinIsCompanionObject(node *tsitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	if node.Type() == "companion_object" {
		return true
	}
	if node.Type() != "object_declaration" {
		return false
	}
	return strings.Contains(node.Content(src), "companion object")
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
	if node == nil {
		return nil
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child != nil && child.Type() == typ {
			return child
		}
	}
	return nil
}
