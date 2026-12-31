package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
	"strconv"
	"strings"
)

// locationValues shares operation emission and bounded updates with other language adapters.
func (w *pyFlowWalker) locationValues() *tsemitter.LocationValues {
	if w.locations == nil {
		w.locations = tsemitter.NewLocationValues(w.em, nil)
	}
	return w.locations
}

// objectIdentity follows lexical Python references without merging fresh allocation sites.
func (w *pyFlowWalker) objectIdentity(node *sitter.Node) string {
	if node == nil || node.Type() != "identifier" || w.scope == nil {
		return ""
	}
	w.locationValues()
	ids := w.scope.bindings[node.Content(w.src)]
	if len(ids) != 1 {
		return ""
	}
	return w.locationValues().ObjectID(ids[0])
}

// bindLocationObject distinguishes aliases from a newly evaluated allocation expression.
func (w *pyFlowWalker) bindLocationObject(target string, right *sitter.Node) {
	w.locationValues().BindConditionalObject(target, w.objectIdentity(right), w.ownerID, tsemitter.LocationAccess{Node: right, Conditional: w.controlDepth > 0})
	w.initializeLocations(target, right)
}

// attributeLocation binds a real member operation to its lexical receiver object.
func (w *pyFlowWalker) attributeLocation(node *sitter.Node) (tsemitter.LocationAccess, bool) {
	if node == nil {
		return tsemitter.LocationAccess{}, false
	}
	location := valueflow.Location{OwnerID: w.ownerID}
	switch node.Type() {
	case operationSyntaxAttribute:
		location.ObjectID = w.objectIdentity(node.ChildByFieldName(pyObjectField))
		if field := node.ChildByFieldName(operationSyntaxAttribute); field != nil {
			location.Field = field.Content(w.src)
		}
	case operationSyntaxSubscript:
		location.ObjectID = w.objectIdentity(node.ChildByFieldName(operationArgumentValueField))
		location.Key = w.locationKey(node.ChildByFieldName(operationSyntaxSubscript))
	default:
		return tsemitter.LocationAccess{}, false
	}
	if location.ObjectID == "" {
		return tsemitter.LocationAccess{}, false
	}
	if w.em.Result.EndpointIdentity(location.ObjectID).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: w.ownerID, Conditional: w.controlDepth > 0}, true
}

// locationKey preserves Python string/integer identity and leaves expressions uncertain.
func (w *pyFlowWalker) locationKey(node *sitter.Node) basetypes.ValueKey {
	if node == nil {
		return basetypes.ValueKey{}
	}
	raw := node.Content(w.src)
	if node.Type() == sourceAccessInteger {
		integer := strings.ReplaceAll(raw, "_", "")
		if value, err := strconv.ParseInt(integer, 0, 64); err == nil {
			return basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.FormatInt(value, 10)}
		}
	}
	if node.Type() == pyLocationString && len(raw) >= 2 && (raw[0] == '\'' || raw[0] == '"') && raw[len(raw)-1] == raw[0] && !strings.ContainsAny(raw[1:len(raw)-1], "\\\r\n") {
		return basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: raw[1 : len(raw)-1]}
	}
	return basetypes.ValueKey{}
}

const pyLocationString = "string"

// initializeLocations records actual dictionary and sequence literal element writes.
func (w *pyFlowWalker) initializeLocations(target string, literal *sitter.Node) {
	if literal == nil {
		return
	}
	switch literal.Type() {
	case operationMapping, operationList, operationTuple:
	default:
		return
	}
	unknown := false
	for index := 0; index < int(literal.NamedChildCount()); index++ {
		entry := literal.NamedChild(index)
		key := basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.Itoa(index)}
		value := entry
		if literal.Type() == operationMapping {
			key = w.locationKey(entry.ChildByFieldName(operationMappingKeyField))
			value = entry.ChildByFieldName(operationArgumentValueField)
		}
		unknown = unknown || entry.Type() == operationListSplat || entry.Type() == operationDictionarySplat
		if unknown {
			key = basetypes.ValueKey{}
			value = entry
		}
		access := tsemitter.LocationAccess{Node: entry, OwnerID: w.ownerID, Conditional: w.controlDepth > 0, Location: valueflow.Location{ObjectID: w.locationValues().ObjectID(target), OwnerID: w.ownerID, Key: key}}
		w.writeLocationValue(access, value)
	}
}

// writeLocationValue preserves call-site return binding for values stored in a location.
func (w *pyFlowWalker) writeLocationValue(access tsemitter.LocationAccess, value *sitter.Node) {
	if pyUnderlyingCallExpression(value) != nil {
		target := w.locationValues().ValueNode(access, basetypes.ValueAccessWrite)
		w.recordPyCallResult(value, target, basetypes.SourceLineFromTreeSitterRow(value.StartPoint().Row))
		w.locationValues().Write(access, nil, access.Conditional)
		return
	}
	w.locationValues().Write(access, w.exprSources(value), access.Conditional || access.Location.Key.Identity() == "" && access.Location.Field == "")
}
