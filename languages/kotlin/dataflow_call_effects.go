package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// kotlinPossiblyArrayType selects array-shaped declarations without claiming library identity.
func kotlinPossiblyArrayType(typeName string) bool {
	typeName = strings.TrimSuffix(strings.TrimSpace(typeName), "?")
	if i := strings.IndexByte(typeName, '<'); i >= 0 {
		typeName = typeName[:i]
	}
	return typeName == "Array" || strings.HasSuffix(typeName, "Array")
}

// kotlinArrayLikeDeclaration selects candidate storage from explicit types or constructor-shaped syntax.
func (w *ktFlowWalker) kotlinArrayLikeDeclaration(declaration, initializer *sitter.Node) bool {
	if kotlinPossiblyArrayType(kotlinParameterTypeName(declaration, w.src)) {
		return true
	}
	call := ktUnderlyingCallExpression(initializer)
	return call != nil && kotlinPossiblyArrayType(w.kotlinCallTarget(call).Name)
}

func (w *ktFlowWalker) kotlinRecordArrayObject(target string) {
	if w.arrayObjects == nil {
		w.arrayObjects = map[string]bool{}
	}
	w.arrayObjects[w.locationValues().ObjectID(target)] = true
}

// recordKotlinCallEffects preserves possible mutation without treating a guessed type as proof.
func (w *ktFlowWalker) recordKotlinCallEffects(call *sitter.Node, target basetypes.ToNode, args *sitter.Node) {
	if w.mode != ktFlowFull || call == nil || args == nil {
		return
	}
	if w.opaqueCalls == nil {
		w.opaqueCalls = map[uintptr]bool{}
	}
	if w.opaqueCalls[call.Id()] {
		return
	}
	w.opaqueCalls[call.Id()] = true
	var outputs []tsemitter.MutableCallArgument
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil || arg.Type() != "value_argument" {
			continue
		}
		value := w.kotlinValueArgumentExpr(arg)
		for value != nil && value.Type() == "parenthesized_expression" && value.NamedChildCount() == 1 {
			value = value.NamedChild(0)
		}
		object := w.locationObject(value)
		if object == "" || !w.arrayObjects[object] {
			continue
		}
		outputs = append(outputs, tsemitter.MutableCallArgument{Position: basetypes.ParameterIndexFromZeroBased(i),
			Access: tsemitter.LocationAccess{Node: value, OwnerID: w.ownerID, Conditional: w.controlDepth > 0, Location: w.kotlinOpaqueArrayLocation(object)}})
	}
	if len(outputs) == 0 {
		return
	}
	var inputs []string
	if call.NamedChildCount() > 0 && call.NamedChild(0).Type() == "navigation_expression" {
		inputs = append(inputs, w.exprSources(kotlinNavigationReceiver(call.NamedChild(0)))...)
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg != nil && arg.Type() == "value_argument" {
			inputs = append(inputs, w.exprSources(w.kotlinValueArgumentExpr(arg))...)
		}
	}
	w.locationValues().OpaqueCallEffects(basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row), CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}, outputs, inputs)
}

func (w *ktFlowWalker) kotlinOpaqueContentReads(node *sitter.Node) []string {
	for node != nil && node.Type() == "parenthesized_expression" && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	if w.mode != ktFlowFull || node == nil || node.Type() != "simple_identifier" {
		return nil
	}
	object := w.locationObject(node)
	if object == "" || !w.arrayObjects[object] {
		return nil
	}
	access := tsemitter.LocationAccess{Node: node, OwnerID: w.ownerID, Location: w.kotlinOpaqueArrayLocation(object)}
	if len(w.locationValues().State.Read(access.Location)) == 0 {
		return nil
	}
	return []string{w.locationValues().Read(access)}
}

func (w *ktFlowWalker) kotlinOpaqueArrayLocation(object string) valueflow.Location {
	location := valueflow.Location{OwnerID: w.ownerID, ObjectID: object, Field: basetypes.ContentStorageField}
	if w.em.Result.EndpointIdentity(object).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return location
}
