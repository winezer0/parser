package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// buildPyShape walks the body node of a class_definition and extracts typed class attributes into a Shape.
// It returns nil when the class definition is invalid or has no typed attributes.
func buildPyShape(classNode *sitter.Node, src []byte) *basetypes.Shape {
	if classNode == nil {
		return nil
	}
	body := classNode.ChildByFieldName("body")
	if body == nil {
		return nil
	}

	var fields []basetypes.ShapeField
	for i := 0; i < int(body.NamedChildCount()); i++ {
		child := body.NamedChild(i)
		if child == nil {
			continue
		}
		// expression_statement: x: int = 10 or x: int
		// decorated_definition: decorated method, skip it.
		if child.Type() == "decorated_definition" {
			continue
		}
		// function_definition: def xxx(...), skip it.
		if child.Type() == "function_definition" {
			continue
		}
		// Only handle expression_statement or assignment.
		if child.Type() != "expression_statement" && child.Type() != "assignment" {
			continue
		}
		sf := extractPyTypedField(child, src)
		if sf.Name != "" {
			fields = append(fields, sf)
		}
	}

	if len(fields) == 0 {
		return nil
	}
	return &basetypes.Shape{Kind: basetypes.SubKindClass, Fields: fields}
}

// extractPyTypedField extracts field information from typed assignment or expression statements.
// Python class attribute forms: `name: type` or `name: type = default`.
// tree-sitter: expression_statement → assignment
//
//	assignment: left=identifier, type=type_annotation, right=...
func extractPyTypedField(node *sitter.Node, src []byte) basetypes.ShapeField {
	var sf basetypes.ShapeField

	// Find the assignment child node.
	var assign *sitter.Node
	if node.Type() == "assignment" {
		assign = node
	} else {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() == "assignment" {
				assign = c
				break
			}
		}
	}
	if assign == nil {
		return sf
	}

	// Extract the name.
	left := assign.ChildByFieldName("left")
	if left == nil || left.Type() != "identifier" {
		return sf
	}
	rawName := left.Content(src)
	if rawName == "" || strings.HasPrefix(rawName, "_") {
		return sf
	}
	sf.Name = rawName

	// Extract the type annotation.
	annot := assign.ChildByFieldName("type")
	if annot != nil {
		typeText := strings.TrimSpace(annot.Content(src))
		sf.Type = strings.TrimSpace(strings.TrimPrefix(typeText, ":"))
	}

	// Default value handling: a default means the field is not required.
	right := assign.ChildByFieldName("right")
	sf.Required = (right == nil)

	// Detect repeated fields: List[X] or Optional[List[X]].
	if strings.HasPrefix(sf.Type, "List[") || strings.HasPrefix(sf.Type, "list[") ||
		strings.HasPrefix(sf.Type, "Sequence[") || strings.HasPrefix(sf.Type, "Optional[List[") {
		sf.Repeated = true
		// Unwrap List[X] → X
		sf.Type = unwrapPyGenericArg(sf.Type)
	}

	// Detect Optional[X] -> X and mark the field optional.
	if strings.HasPrefix(sf.Type, "Optional[") {
		sf.Required = false
		sf.Type = unwrapPyGenericArg(sf.Type)
	}
	if strings.HasSuffix(sf.Type, "| None") {
		sf.Required = false
		sf.Type = strings.TrimSuffix(sf.Type, "| None")
	}

	return sf
}

// unwrapPyGenericArg removes generic wrappers: List[X] -> X, Optional[X] -> X.
func unwrapPyGenericArg(typ string) string {
	bracket := strings.IndexByte(typ, '[')
	if bracket < 0 {
		return typ
	}
	lastBracket := strings.LastIndexByte(typ, ']')
	if lastBracket < bracket {
		return typ
	}
	inner := strings.TrimSpace(typ[bracket+1 : lastBracket])
	// Handle Optional[List[X]] by recursively unwrapping the outer Optional.
	if strings.HasPrefix(inner, "List[") {
		return unwrapPyGenericArg(inner)
	}
	return inner
}
