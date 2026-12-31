package cpp

import (
	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
	"strconv"
	"strings"
)

const (
	cppLocationField       = "field_expression"
	cppLocationIdentifier  = "identifier"
	cppLocationIf          = "if_statement"
	cppLocationFor         = "for_statement"
	cppLocationRangeFor    = "for_range_loop"
	cppLocationWhile       = "while_statement"
	cppLocationDo          = "do_statement"
	cppLocationSwitch      = "switch_statement"
	cppLocationTry         = "try_statement"
	cppLocationFunction    = "function_definition"
	cppLocationLambda      = "lambda_expression"
	cppLocationArray       = "array_declarator"
	cppLocationPointer     = "pointer_declarator"
	cppLocationReference   = "reference_declarator"
	cppLocationIndices     = "indices"
	cppLocationInitializer = "initializer_list"
	cppLocationDesignated  = "initializer_pair"
)

type cppLocationKind uint8

const (
	cppLocationValue cppLocationKind = iota
	cppLocationPointerValue
	cppLocationReferenceValue
)

// locationValues shares operation emission while C++ retains declaration lookup ownership.
func (w *cppFlowWalker) locationValues() *tsemitter.LocationValues {
	if w.locations == nil {
		w.locations = tsemitter.NewLocationValues(w.em, nil)
	}
	return w.locations
}

// bindUninitializedArray records storage identity without inventing an initial value.
func (w *cppFlowWalker) bindUninitializedArray(declarator *sitter.Node) {
	name := cpplexical.DeclaratorIdentifier(declarator)
	if name == nil {
		return
	}
	position := cpplexical.Position(name)
	id := w.ensureLocalNode(name.Content(w.src), position.Line, position.Column)
	w.scope.bindings[position] = []string{id}
	if w.arrayObjects == nil {
		w.arrayObjects = map[string]bool{}
	}
	w.arrayObjects[w.locationValues().ObjectID(id)] = true
}

// memberLocation binds actual members to lexical receiver declarations, including uninitialized structs.
func (w *cppFlowWalker) memberLocation(node *sitter.Node) (tsemitter.LocationAccess, bool) {
	if node == nil || (node.Type() != cppLocationField && node.Type() != operationSyntaxSubscriptExpression) {
		return tsemitter.LocationAccess{}, false
	}
	receiver := cppFieldExpressionReceiverNode(node)
	if node.Type() == operationSyntaxSubscriptExpression {
		receiver = node.ChildByFieldName(sourceAccessArgument)
	}
	object := w.locationObject(receiver)
	if object == "" {
		return tsemitter.LocationAccess{}, false
	}
	location := valueflow.Location{ObjectID: object, OwnerID: w.ownerID}
	assumption := ""
	if node.Type() == operationSyntaxSubscriptExpression {
		location.Key = cppLocationIndex(node, w.src)
		if !w.arrayObjects[object] {
			location.AliasGroup = w.ownerID
			location.Key = basetypes.ValueKey{}
			assumption = basetypes.ValueAssumptionContainerProtocol
		}
	} else {
		location.Field = cppFieldExpressionFieldName(node, w.src)
		if location.Field == "" {
			return tsemitter.LocationAccess{}, false
		}
	}
	if w.em.Result.EndpointIdentity(object).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: w.ownerID, Conditional: cppConditionalLocation(node), Assumption: assumption}, true
}

// locationObject follows authoritative declarations and source-proven reference bindings.
func (w *cppFlowWalker) locationObject(receiver *sitter.Node) string {
	if receiver != nil && receiver.Type() == sourceAccessPointerExpression {
		return w.locationObject(receiver.ChildByFieldName(sourceAccessArgument))
	}
	if receiver == nil || receiver.Type() != cppLocationIdentifier {
		return ""
	}
	selected := w.declarations.lookup(receiver, receiver.Content(w.src), "")
	if !basetypes.HasLexicalStorageBinding(selected) {
		return ""
	}
	position := selected.Binding.Declaration
	ids := w.scope.bindings[position]
	if len(ids) == 0 {
		ids = []string{w.ensureLocalNode(receiver.Content(w.src), position.Line, position.Column)}
		w.scope.bindings[position] = ids
	}
	if len(ids) != 1 {
		return ""
	}
	return w.locationValues().ObjectID(ids[0])
}

// cppLocationIndex interprets the grammar's single native index and preserves unknown overload syntax.
func cppLocationIndex(node *sitter.Node, source []byte) basetypes.ValueKey {
	indices := node.ChildByFieldName(cppLocationIndices)
	if indices == nil || indices.NamedChildCount() != 1 {
		return basetypes.ValueKey{}
	}
	index := indices.NamedChild(0)
	if index.Type() != sourceAccessNumberLiteral {
		return basetypes.ValueKey{}
	}
	return valueflow.IntegerIndex(strings.ReplaceAll(index.Content(source), "'", ""), 0)
}

// bindLocationDeclaration records native array, pointer and reference categories before initialization.
func (w *cppFlowWalker) bindLocationDeclaration(target string, declarator, expression *sitter.Node) {
	if expression == nil {
		return
	}
	if w.locationKinds == nil {
		w.locationKinds = map[string]cppLocationKind{}
	}
	if w.arrayObjects == nil {
		w.arrayObjects = map[string]bool{}
	}
	kind := cppLocationValue
	isArray := sitter.ContainsNamedType(declarator, cppLocationArray)
	if !isArray && sitter.ContainsNamedType(declarator, cppLocationPointer) {
		kind = cppLocationPointerValue
	}
	if sitter.ContainsNamedType(declarator, cppLocationReference) {
		kind = cppLocationReferenceValue
	}
	w.locationKinds[target] = kind
	source := w.locationObject(expression)
	if kind != cppLocationValue {
		w.locationValues().BindObject(target, source, w.ownerID, expression)
		return
	}
	w.copyLocationObject(target, source, expression)
	if isArray {
		w.arrayObjects[w.locationValues().ObjectID(target)] = true
		w.initializeArrayLocations(target, expression)
	}
}

// copyLocationObject snapshots value storage using the shared bounded state authority.
func (w *cppFlowWalker) copyLocationObject(target, source string, expression *sitter.Node) {
	w.locationValues().BindCopyObject(target, source, w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: cppConditionalLocation(expression)})
}

// assignLocationObject rebinds pointers while retaining the storage designated by references.
func (w *cppFlowWalker) assignLocationObject(target string, expression *sitter.Node) {
	source := w.locationObject(expression)
	switch w.locationKinds[target] {
	case cppLocationPointerValue:
		w.locationValues().BindConditionalObject(target, source, w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: cppConditionalLocation(expression)})
	case cppLocationReferenceValue:
		if source != "" {
			w.locationValues().State.CopyObject(source, w.locationValues().ObjectID(target), w.ownerID)
		}
	default:
		w.copyLocationObject(target, source, expression)
	}
}

// initializeArrayLocations records positional elements and weakens designated initializer tails.
func (w *cppFlowWalker) initializeArrayLocations(target string, expression *sitter.Node) {
	if expression.Type() != cppLocationInitializer {
		return
	}
	unknown := false
	for i := 0; i < int(expression.NamedChildCount()); i++ {
		entry := expression.NamedChild(i)
		unknown = unknown || entry.Type() == cppLocationDesignated
		key := valueflow.DecimalIndex(strconv.Itoa(i))
		if unknown {
			key = basetypes.ValueKey{}
		}
		access := tsemitter.LocationAccess{Node: entry, OwnerID: w.ownerID, Conditional: cppConditionalLocation(expression),
			Location: valueflow.Location{ObjectID: w.locationValues().ObjectID(target), OwnerID: w.ownerID, Key: key}}
		w.writeLocationValue(access, entry)
	}
}

// writeLocationValue links actual call results to the element write operation.
func (w *cppFlowWalker) writeLocationValue(access tsemitter.LocationAccess, expression *sitter.Node) {
	if cppUnderlyingCallExpression(expression) != nil {
		target := w.locationValues().Write(access, nil, access.Conditional)
		w.recordCppCallResult(expression, target, basetypes.SourceLineFromTreeSitterRow(expression.StartPoint().Row))
		return
	}
	w.locationValues().Write(access, w.exprSources(expression), access.Conditional)
}

// cppConditionalLocation preserves enclosing control uncertainty for query-based traversal.
func cppConditionalLocation(node *sitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case cppLocationFunction, cppLocationLambda:
			return false
		case cppLocationIf, cppLocationFor, cppLocationRangeFor, cppLocationWhile, cppLocationDo, cppLocationSwitch, cppLocationTry:
			return true
		}
	}
	return false
}
