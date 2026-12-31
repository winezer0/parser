package golang

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const goAccessValueName = "$access_value"

type goObjectBinding struct {
	id, aliasGroup string
	reference      bool
	candidate      bool
	callableID     string
	alternatives   []valueflow.ObjectReference
}

// location carries candidate selection with the binding, never on the target allocations.
func (object goObjectBinding) location(owner string) valueflow.Location {
	return valueflow.Location{ObjectID: object.id, OwnerID: owner, AliasGroup: object.aliasGroup,
		Candidate: object.candidate, Alternatives: object.alternatives}
}

// goReferenceBinding preserves every admitted target of a pointer-valued expression.
func goReferenceBinding(references []valueflow.ObjectReference) goObjectBinding {
	first := references[0]
	object := goObjectBinding{id: first.ObjectID, aliasGroup: first.AliasGroup, reference: true, candidate: first.Candidate}
	if len(references) > 1 {
		object.candidate = true
		object.alternatives = references
	}
	return object
}

// memoryState lazily owns bounded definitions for one callable and extraction pass.
func (w *goFlowWalker) memoryState() *valueflow.State {
	if w.memory == nil {
		w.locationValues = tsemitter.NewLocationValues(w.em, nil)
		w.memory = w.locationValues.State
		w.objects = map[string]goObjectBinding{}
	}
	return w.memory
}

// objectBinding resolves lexical aliases without joining independent allocation sites.
func (w *goFlowWalker) objectBinding(node *sitter.Node) (goObjectBinding, bool) {
	if node == nil {
		return goObjectBinding{}, false
	}
	w.memoryState()
	switch node.Type() {
	case "parenthesized_expression":
		return w.objectBinding(node.NamedChild(0))
	case "unary_expression", "slice_expression":
		operand := node.ChildByFieldName("operand")
		if node.Type() == "unary_expression" && strings.HasPrefix(node.Content(w.src), "&") && operand != nil && operand.Type() == "composite_literal" {
			return w.inlineCompositeBinding(operand)
		}
		object, ok := w.objectBinding(operand)
		if node.Type() == "slice_expression" || strings.HasPrefix(node.Content(w.src), "&") {
			object.reference = true
		}
		return object, ok
	case "identifier", basetypes.GoNilLiteral:
		ids := w.identifierValues(node)
		if len(ids) > 1 {
			return w.mergedObjectBinding(ids, node)
		}
		if len(ids) != 1 {
			return goObjectBinding{}, false
		}
		if object, ok := w.objects[ids[0]]; ok {
			return object, true
		}
		object := goObjectBinding{id: ids[0]}
		if w.em.Result.EndpointIdentity(ids[0]).NodeKind == basetypes.KindParam {
			typeName := w.paramsByFunc[w.ownerID][node.Content(w.src)]
			if w.em != nil && w.em.Result.FileFactIndex != nil {
				if parameter := w.em.Result.FileFactIndex.Node(ids[0]); parameter != nil {
					if declared, ok := parameter.Meta[basetypes.MetaDeclaredType].(string); ok {
						typeName = declared
					}
				}
			}
			object.reference = strings.HasPrefix(typeName, "*") || strings.HasPrefix(typeName, "[]") || strings.HasPrefix(typeName, "map[")
			if object.reference {
				object.aliasGroup = w.ownerID + "\x00" + typeName
			}
		}
		return object, true
	case "selector_expression", "index_expression":
		location, ok := w.accessLocation(node)
		if !ok {
			return goObjectBinding{}, false
		}
		references := w.memory.References(location)
		if len(references) == 0 {
			return goObjectBinding{}, false
		}
		return goReferenceBinding(references), true
	}
	return goObjectBinding{}, false
}

// inlineCompositeBinding gives an address-of literal one source-anchored allocation per callable site.
func (w *goFlowWalker) inlineCompositeBinding(literal *sitter.Node) (goObjectBinding, bool) {
	w.memoryState()
	key := w.ownerID + "\x00inline@" + strconv.Itoa(basetypes.SourceLineFromTreeSitterRow(literal.StartPoint().Row)) + ":" + strconv.Itoa(basetypes.SourceColumnFromTreeSitterColumn(literal.StartPoint().Column))
	if object, ok := w.objects[key]; ok {
		return object, true
	}
	w.locationValues.BindConditionalObject(key, "", w.ownerID, tsemitter.LocationAccess{Node: literal, Conditional: w.controlDepth > 0})
	object := goObjectBinding{id: w.locationValues.ObjectID(key), reference: true, candidate: w.controlDepth > 0}
	w.objects[key] = object
	w.initializeInlineZeroFields(object.id, literal)
	w.initializeObjectValues(object.id, literal)
	return object, true
}

// mergedObjectBinding retains actual storage alternatives with consistent reference semantics.
func (w *goFlowWalker) mergedObjectBinding(ids []string, node *sitter.Node) (goObjectBinding, bool) {
	first, exists := w.objects[ids[0]]
	if !exists {
		return goObjectBinding{}, false
	}
	for _, id := range ids {
		if object, ok := w.objects[id]; !ok || object.reference != first.reference {
			return goObjectBinding{}, false
		}
	}
	object := w.objects[ids[0]]
	if object.reference {
		var references []valueflow.ObjectReference
		for _, id := range ids {
			other := w.objects[id]
			if len(other.alternatives) > 0 {
				references = append(references, other.alternatives...)
			} else {
				references = append(references, valueflow.ObjectReference{ObjectID: other.id, AliasGroup: other.aliasGroup, Candidate: true})
			}
		}
		location := w.memory.LocationWithAlternatives(object.location(w.ownerID), references)
		w.reportMemoryBudget(node)
		binding := goReferenceBinding(location.Alternatives)
		binding.callableID = object.callableID
		for _, id := range ids[1:] {
			if w.objects[id].callableID != binding.callableID {
				binding.callableID = ""
			}
		}
		return binding, true
	}
	for _, id := range ids[1:] {
		other := w.objects[id]
		w.memory.JoinObjects(w.ownerID, object.id, other.id)
		if object.callableID != other.callableID {
			object.callableID = ""
		}
		if object.aliasGroup != other.aliasGroup {
			object.aliasGroup = ""
		}
	}
	w.reportMemoryBudget(node)
	return object, true
}

// bindMemoryObject distinguishes reference assignment from value-type copies.
func (w *goFlowWalker) bindMemoryObject(target string, object goObjectBinding, hasObject bool, rhs *sitter.Node, previous goObjectBinding) {
	w.memoryState()
	if hasObject {
		if !object.reference {
			w.memory.CopyObjectWithWeakUpdate(object.id, target, w.ownerID, w.controlDepth > 0)
			object.id = target
			object.aliasGroup = ""
		}
		w.storeMemoryObject(target, object, rhs, previous)
		return
	}
	object = goObjectBinding{id: target}
	if rhs == nil {
		w.objects[target] = object
		return
	}
	value := rhs
	if rhs.Type() == "func_literal" {
		object.callableID = w.literalCallableID(rhs)
		object.reference = true
	}
	if rhs.Type() == "unary_expression" && strings.HasPrefix(rhs.Content(w.src), "&") {
		object.reference = true
		value = rhs.ChildByFieldName("operand")
	}
	if value != nil && value.Type() == "composite_literal" {
		typeNode := value.ChildByFieldName("type")
		if typeNode != nil {
			object.reference = object.reference || typeNode.Type() == "slice_type" || typeNode.Type() == "map_type"
		}
		w.initializeObjectValues(target, value)
	}
	if rhs.Type() == "call_expression" {
		function := rhs.ChildByFieldName("function")
		arguments := rhs.ChildByFieldName("arguments")
		if function != nil && function.Content(w.src) == "make" && arguments != nil && arguments.NamedChildCount() > 0 {
			typeNode := arguments.NamedChild(0)
			object.reference = typeNode.Type() == "slice_type" || typeNode.Type() == "map_type" || typeNode.Type() == "channel_type"
		}
	}
	w.storeMemoryObject(target, object, rhs, previous)
}

// storeMemoryObject records reference evidence while lexical versions own branch alternatives.
func (w *goFlowWalker) storeMemoryObject(target string, object goObjectBinding, rhs *sitter.Node, previous goObjectBinding) {
	w.objects[target] = object
	if !object.reference && !previous.reference {
		return
	}
	// Lexical reaching versions retain conditional reference selections. The
	// allocations themselves remain independent, including saved aliases outside
	// a loop (TestGoRangeCandidateBindingsKeepSavedPointersIndependent).
	access := tsemitter.LocationAccess{Node: rhs, Location: object.location(w.ownerID)}
	if !object.reference {
		access.Conditional = w.controlDepth > 0 && previous.id != ""
		access.Location.ObjectID = previous.id
	}
	w.locationValues.BindConditionalObject(target, object.id, w.ownerID, access)
}

// accessLocation binds a real member or index operation to its receiver instance.
func (w *goFlowWalker) accessLocation(node *sitter.Node) (valueflow.Location, bool) {
	if node == nil || (node.Type() != "selector_expression" && node.Type() != "index_expression") {
		return valueflow.Location{}, false
	}
	operand := node.ChildByFieldName("operand")
	if operand != nil && operand.Type() == "identifier" && w.importPathFor(operand) != "" {
		return valueflow.Location{}, false
	}
	location, ok := w.accessReceiverLocation(operand)
	if !ok {
		return valueflow.Location{}, false
	}
	if node.Type() == "selector_expression" {
		field := node.ChildByFieldName("field")
		if field == nil {
			return valueflow.Location{}, false
		}
		if location.Field != "" {
			location.Field += "."
		}
		location.Field += field.Content(w.src)
	} else {
		location.Key = goAccessKey(node.ChildByFieldName("index"), w.src)
	}
	return location, true
}

// accessReceiverLocation preserves nested field paths on one lexical allocation.
func (w *goFlowWalker) accessReceiverLocation(operand *sitter.Node) (valueflow.Location, bool) {
	if operand != nil && operand.Type() == operationSyntaxSelectorExpression {
		if object, ok := w.objectBinding(operand); ok && object.reference {
			return object.location(w.ownerID), true
		}
		location, ok := w.accessLocation(operand)
		if ok && location.Key.Kind == "" {
			return location, true
		}
		return valueflow.Location{}, false
	}
	object, ok := w.objectBinding(operand)
	if !ok {
		return valueflow.Location{}, false
	}
	return object.location(w.ownerID), true
}

// goAccessKey keeps literal types and empty keys distinct from dynamic expressions.
func goAccessKey(node *sitter.Node, src []byte) basetypes.ValueKey {
	if node == nil {
		return basetypes.ValueKey{}
	}
	switch node.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		value, err := strconv.Unquote(node.Content(src))
		if err == nil {
			return basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: value}
		}
	case "int_literal":
		value, err := strconv.ParseInt(strings.ReplaceAll(node.Content(src), "_", ""), 0, 64)
		if err == nil {
			return basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.FormatInt(value, 10)}
		}
	}
	return basetypes.ValueKey{}
}

// accessValueNode gives an actual read/write expression value a source-anchored local identity.
func (w *goFlowWalker) accessValueNode(node *sitter.Node, access string, locations ...valueflow.Location) string {
	location, _ := w.accessLocation(node)
	if len(locations) > 0 {
		location = locations[0]
	}
	w.memoryState()
	return w.locationValues.ValueNode(w.locationAccess(node, location), access)
}

// locationAccess supplies the common emitter with Go-owned lexical and control-flow evidence.
func (w *goFlowWalker) locationAccess(node *sitter.Node, location valueflow.Location) tsemitter.LocationAccess {
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: w.ownerID, Conditional: w.controlDepth > 0}
}

// emitAccessValue preserves operation-level value evidence through both extraction modes.
func (w *goFlowWalker) emitAccessValue(from, to string, node *sitter.Node, binding basetypes.ValueBinding) {
	w.memoryState()
	w.locationValues.Emit(from, to, w.locationAccess(node, valueflow.Location{}), binding)
}

// readAccess returns the actual read result, never the shared field declaration or whole container.
func (w *goFlowWalker) readAccess(node *sitter.Node) ([]string, bool) {
	location, ok := w.accessLocation(node)
	if !ok {
		return nil, false
	}
	w.memoryState()
	access := w.locationAccess(node, location)
	if w.opaqueContentReaches(location) {
		access.Assumption = basetypes.ValueAssumptionOpaqueOutput
	}
	result := w.locationValues.Read(access)
	w.emitOpaqueContentToRead(node, location, result)
	return []string{result}, true
}

// unboundIndexedAccess marks only element operations that lack exact location evidence.
func (w *goFlowWalker) unboundIndexedAccess(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	if node.Type() == "index_expression" {
		location, ok := w.accessLocation(node)
		return !ok || location.Key.Identity() == ""
	}
	if node.Type() == "slice_expression" {
		_, ok := w.objectBinding(node)
		return !ok
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if w.unboundIndexedAccess(node.NamedChild(i)) {
			return true
		}
	}
	return false
}

// writeAccess records the reaching write value, including a strong constant overwrite with no input sources.
func (w *goFlowWalker) writeAccess(lhs *sitter.Node, sources []string) bool {
	location, ok := w.accessLocation(lhs)
	if !ok {
		return false
	}
	w.writeLocation(location, lhs, sources)
	return true
}

// bindWrittenReference follows a pointer-like value stored in a field or indexed element.
func (w *goFlowWalker) bindWrittenReference(lhs *sitter.Node, object goObjectBinding, hasObject, weak bool) {
	location, ok := w.accessLocation(lhs)
	if !ok {
		return
	}
	target := valueflow.Location{}
	if hasObject && object.reference {
		target = object.location(w.ownerID)
		weak = weak || object.candidate
	}
	w.memory.BindReference(location, target, weak)
}

// reportMemoryBudget keeps rejected local work visible in extraction completeness.
func (w *goFlowWalker) reportMemoryBudget(node *sitter.Node) {
	w.memoryState()
	w.locationValues.ReportBudget(w.locationAccess(node, valueflow.Location{}))
}

// reportValueBudget records bounded value work that could not be retained.
func (w *goFlowWalker) reportValueBudget(node *sitter.Node) {
	if w.memoryBudgetReported {
		return
	}
	w.memoryBudgetReported = true
	w.em.Result.Quality.Truncated = true
	w.em.Result.Quality.SetOverallStatus(basetypes.StageStatusPartial)
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueBindingBudget, FilePath: w.filePath, Symbol: w.ownerID, Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Count: 1})
}
