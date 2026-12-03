package golang

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
)

// initializeObjectValues binds composite values to real fields or typed literal positions.
func (w *goFlowWalker) initializeObjectValues(object string, literal *sitter.Node) {
	body := literal.ChildByFieldName("body")
	typeNode := literal.ChildByFieldName("type")
	if body == nil || typeNode == nil {
		return
	}
	container := typeNode.Type() == "map_type" || typeNode.Type() == "slice_type" || typeNode.Type() == "array_type"
	if !container && body.NamedChildCount() == 0 {
		w.markZeroInitialization(object)
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		element := body.NamedChild(i)
		value := goLiteralElement(element)
		location := valueflow.Location{ObjectID: object, OwnerID: w.ownerID}
		if container {
			location.Key = basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.Itoa(i)}
		}
		if element.Type() == "keyed_element" {
			key := goLiteralElement(element.ChildByFieldName("key"))
			value = goLiteralElement(element.ChildByFieldName("value"))
			if container {
				location.Key = goAccessKey(key, w.src)
			} else if key != nil {
				location.Field = key.Content(w.src)
			}
		}
		if !container && location.Field == "" {
			continue
		}
		w.writeLocation(location, element, w.exprSources(value))
		if object, ok := w.objectBinding(value); ok && object.reference {
			target := valueflow.Location{ObjectID: object.id, OwnerID: w.ownerID, AliasGroup: object.aliasGroup}
			w.memory.BindReference(location, target, w.controlDepth > 0 || object.candidate)
		} else if container && value != nil && value.Type() == "composite_literal" && goStructCompositeLiteral(value) {
			w.initializeContainerValueFields(location, value)
		}
	}
}

// initializeContainerValueFields stores keyed struct literal fields at their actual element locations.
func (w *goFlowWalker) initializeContainerValueFields(element valueflow.Location, literal *sitter.Node) {
	if !goStructCompositeLiteral(literal) {
		return
	}
	body := literal.ChildByFieldName("body")
	if body == nil {
		return
	}
	for index := 0; index < int(body.NamedChildCount()); index++ {
		entry := body.NamedChild(index)
		if entry.Type() != "keyed_element" {
			continue
		}
		key := goLiteralElement(entry.ChildByFieldName("key"))
		value := goLiteralElement(entry.ChildByFieldName("value"))
		if key == nil || key.Type() != "identifier" || value == nil {
			continue
		}
		location := element
		location.Field = key.Content(w.src)
		w.writeLocation(location, entry, w.exprSources(value))
		if object, ok := w.objectBinding(value); ok && object.reference {
			target := valueflow.Location{ObjectID: object.id, OwnerID: w.ownerID, AliasGroup: object.aliasGroup}
			w.memory.BindReference(location, target, w.controlDepth > 0 || object.candidate)
		} else if value.Type() == "composite_literal" {
			w.initializeContainerValueFields(location, value)
		}
	}
}

func goStructCompositeLiteral(literal *sitter.Node) bool {
	if literal == nil || literal.Type() != "composite_literal" {
		return false
	}
	typeNode := literal.ChildByFieldName("type")
	if typeNode == nil {
		return false
	}
	switch typeNode.Type() {
	case "map_type", "slice_type", "array_type", "channel_type":
		return false
	default:
		return true
	}
}

// initializeInlineZeroFields seeds omitted fields only when local type and keyed literal evidence are exact.
func (w *goFlowWalker) initializeInlineZeroFields(object string, literal *sitter.Node) {
	if literal == nil {
		return
	}
	typeNode := literal.ChildByFieldName("type")
	structure := w.localStructType(typeNode)
	body := literal.ChildByFieldName("body")
	if structure == nil || body == nil {
		return
	}
	explicitFields := make(map[string]bool, body.NamedChildCount())
	for i := 0; i < int(body.NamedChildCount()); i++ {
		element := body.NamedChild(i)
		if element.Type() != "keyed_element" {
			return
		}
		if key := goLiteralElement(element.ChildByFieldName("key")); key != nil {
			explicitFields[key.Content(w.src)] = true
		}
	}
	w.initializeZeroFieldsExcept(object, structure, literal, explicitFields)
}

// markZeroInitialization records only an actual empty struct literal, independently of library semantics.
func (w *goFlowWalker) markZeroInitialization(object string) {
	for _, node := range w.em.Result.Nodes {
		if node.ID != object {
			continue
		}
		if node.Meta == nil {
			node.Meta = map[string]any{}
		}
		node.Meta[basetypes.MetaValueZeroInitialized] = true
		return
	}
}

// goLiteralElement unwraps syntax-only composite literal wrappers.
func goLiteralElement(node *sitter.Node) *sitter.Node {
	for node != nil && node.Type() == "literal_element" && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	return node
}

// writeLocation binds one real write operation independently of its surface syntax.
func (w *goFlowWalker) writeLocation(location valueflow.Location, node *sitter.Node, sources []string) {
	w.memoryState()
	w.locationValues.Write(w.locationAccess(node, location), sources, w.controlDepth > 0)
}
