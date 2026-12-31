package rust

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	rsLocationIf         = "if_expression"
	rsLocationMatch      = "match_expression"
	rsLocationFor        = "for_expression"
	rsLocationWhile      = "while_expression"
	rsLocationLoop       = "loop_expression"
	rsLocationIdentifier = "identifier"
	rsLocationArray      = "array_expression"
	rsLocationReference  = "reference_expression"
	rsLocationLength     = "length"
)

type rsLocationKind uint8

const (
	rsLocationArrayValue rsLocationKind = iota + 1
	rsLocationBorrow
	rsLocationMutableBorrow
)

// rsIsBorrow recognizes stored reference identities without widening array copies.
func rsIsBorrow(kind rsLocationKind) bool {
	return kind == rsLocationBorrow || kind == rsLocationMutableBorrow
}

// rustConditionalLocation identifies control scopes requiring weak updates.
func rustConditionalLocation(node *sitter.Node) bool {
	switch node.Type() {
	case rsLocationIf, rsLocationMatch, rsLocationFor, rsLocationWhile, rsLocationLoop:
		return true
	}
	return false
}

// locationValues initializes shared bounded updates for one Rust callable.
func (w *rsFlowWalker) locationValues() *tsemitter.LocationValues {
	if w.locations == nil {
		w.locations = tsemitter.NewLocationValues(w.em, nil)
	}
	return w.locations
}

// memberLocation binds actual field and index operations to lexical receiver identities.
func (w *rsFlowWalker) memberLocation(node *sitter.Node) (tsemitter.LocationAccess, bool) {
	if node == nil {
		return tsemitter.LocationAccess{}, false
	}
	var receiver *sitter.Node
	location := valueflow.Location{OwnerID: w.ownerID}
	switch node.Type() {
	case operationSyntaxFieldExpression:
		receiver = node.ChildByFieldName(operationValueField)
		if field := node.ChildByFieldName(sourceAccessField); field != nil {
			location.Field = field.Content(w.src)
		}
	case operationSyntaxIndexExpression:
		if node.NamedChildCount() != 2 {
			return tsemitter.LocationAccess{}, false
		}
		receiver = node.NamedChild(0)
		key := node.NamedChild(1)
		if key.Type() == sourceAccessIntegerLiteral {
			location.Key = valueflow.DecimalIndex(strings.ReplaceAll(key.Content(w.src), "_", ""))
		}
	default:
		return tsemitter.LocationAccess{}, false
	}
	location.ObjectID = w.locationObject(receiver)
	if location.ObjectID == "" {
		return tsemitter.LocationAccess{}, false
	}
	if w.em.Result.EndpointIdentity(location.ObjectID).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: w.ownerID, Conditional: w.controlDepth > 0}, true
}

// locationBinding selects only one actual identifier binding in the current lexical environment.
func (w *rsFlowWalker) locationBinding(node *sitter.Node) string {
	if node == nil || node.Type() != rsLocationIdentifier {
		return ""
	}
	ids := w.exprSourcesIdentifier(node)
	if len(ids) == 0 && w.em != nil && w.em.Result.LexicalIndex != nil {
		lookup := w.expressions.lookup(node.Content(w.src), "", node)
		if basetypes.HasLexicalStorageBinding(lookup) {
			return w.expressions.graphDeclaration(lookup.Binding)
		}
	}
	if len(ids) != 1 {
		return ""
	}
	return ids[0]
}

// uncertainStorageArgument retains an occupied declaration when branch values are unknown.
func (w *rsFlowWalker) uncertainStorageArgument(node *sitter.Node) string {
	if node == nil || node.Type() != rsLocationIdentifier || w.em == nil || w.em.Result.LexicalIndex == nil {
		return ""
	}
	lookup := w.expressions.lookup(node.Content(w.src), "", node)
	if lookup.State != basetypes.LexicalUnknown || !basetypes.HasLexicalStorageBinding(lookup) {
		return ""
	}
	return w.expressions.graphDeclaration(lookup.Binding)
}

// callHasUncertainStorage prevents BaseValueFlow from suppressing branch-sensitive arguments.
func (w *rsFlowWalker) callHasUncertainStorage(call *sitter.Node) bool {
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return false
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		if w.uncertainStorageArgument(args.NamedChild(i)) != "" {
			return true
		}
	}
	return false
}

// locationObject follows explicit reference bindings while retaining ordinary declaration identities.
func (w *rsFlowWalker) locationObject(node *sitter.Node) string {
	return w.locationValues().ObjectID(w.locationBinding(node))
}

// bindLocationObject distinguishes explicit borrows from array value snapshots and new arrays.
func (w *rsFlowWalker) bindLocationObject(target string, expression *sitter.Node, declaration bool) {
	if target == "" || expression == nil {
		return
	}
	if w.locationKinds == nil {
		w.locationKinds = make(map[string]rsLocationKind)
	}
	source := w.locationBinding(expression)
	contentRoot := w.locationContentRoots[source]
	previousRoot := w.locationContentRoots[target]
	if previousRoot == "" && rsIsBorrow(w.locationKinds[target]) {
		previousRoot = w.locationValues().ObjectID(target)
	}
	delete(w.locationContentRoots, target)
	if expression.Type() == rsLocationReference {
		w.bindRsReference(target, expression, previousRoot, declaration)
		return
	}
	if rsIsBorrow(w.locationKinds[source]) {
		w.locationValues().BindConditionalObject(target, w.locationValues().ObjectID(source), w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: w.controlDepth > 0})
		w.locationKinds[target] = w.locationKinds[source]
		if contentRoot != "" {
			w.rsTrackAssignedContentRoot(target, previousRoot, contentRoot, expression, declaration)
		}
		return
	}
	if expression.Type() == rsLocationArray || w.locationKinds[source] == rsLocationArrayValue {
		w.locationValues().BindCopyObject(target, source, w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: w.controlDepth > 0})
		w.locationKinds[target] = rsLocationArrayValue
		w.initializeArrayLocations(target, expression)
		return
	}
	w.locationValues().BindObject(target, "", w.ownerID, expression)
	delete(w.locationKinds, target)
}

// initializeArrayLocations records explicit elements without treating repeat counts as values.
func (w *rsFlowWalker) initializeArrayLocations(target string, expression *sitter.Node) {
	if expression.Type() != rsLocationArray {
		return
	}
	if expression.ChildByFieldName(rsLocationLength) != nil && expression.NamedChildCount() > 0 {
		value := expression.NamedChild(0)
		access := tsemitter.LocationAccess{Node: value, OwnerID: w.ownerID, Conditional: true,
			Location: valueflow.Location{ObjectID: w.locationValues().ObjectID(target), OwnerID: w.ownerID}}
		w.writeLocationValue(access, value)
		return
	}
	for index := 0; index < int(expression.NamedChildCount()); index++ {
		value := expression.NamedChild(index)
		access := tsemitter.LocationAccess{Node: value, OwnerID: w.ownerID, Conditional: w.controlDepth > 0,
			Location: valueflow.Location{ObjectID: w.locationValues().ObjectID(target), OwnerID: w.ownerID,
				Key: basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.Itoa(index)}}}
		w.writeLocationValue(access, value)
	}
}

// writeLocationValue binds native invocation results to actual stored values.
func (w *rsFlowWalker) writeLocationValue(access tsemitter.LocationAccess, value *sitter.Node) {
	if rsUnderlyingCallExpression(value) != nil {
		target := w.locationValues().Write(access, nil, access.Conditional)
		w.recordRsCallResult(value, target, basetypes.SourceLineFromTreeSitterRow(value.StartPoint().Row))
		return
	}
	w.locationValues().Write(access, w.exprSources(value), access.Conditional)
}
