package jsts

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	locationIdentifier = "identifier"
	locationString     = "string"
	locationIf         = "if_statement"
	locationFor        = "for_statement"
	locationForIn      = "for_in_statement"
	locationWhile      = "while_statement"
	locationDo         = "do_statement"
	locationSwitch     = "switch_statement"
	locationTry        = "try_statement"
)

// IsConditionalValueFlow identifies grammar scopes whose writes require weak updates.
func IsConditionalValueFlow(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case locationIf, locationFor, locationForIn, locationWhile, locationDo, locationSwitch, locationTry:
		return true
	}
	return false
}

// LocationFlow maintains lexical object references for the shared JS/TS grammar.
type LocationFlow struct {
	owner    string
	source   []byte
	resolve  func(string) []string
	sources  func(*sitter.Node) []string
	bindCall func(*sitter.Node, string) bool
	values   *tsemitter.LocationValues
	result   *basetypes.ExtractionResult
}

// LocationFlowConfig supplies grammar-independent lexical and invocation adapters.
type LocationFlowConfig struct {
	Emitter  *tsemitter.NodeEmitter
	Owner    string
	Source   []byte
	Resolve  func(string) []string
	Sources  func(*sitter.Node) []string
	BindCall func(*sitter.Node, string) bool
}

// NewLocationFlow creates a grammar adapter; abstract updates remain in valueflow.State.
func NewLocationFlow(config LocationFlowConfig) *LocationFlow {
	flow := &LocationFlow{owner: config.Owner, source: config.Source, resolve: config.Resolve, sources: config.Sources, bindCall: config.BindCall, values: tsemitter.NewLocationValues(config.Emitter, nil)}
	if config.Emitter != nil {
		flow.result = config.Emitter.Result
	}
	return flow
}

// Bind distinguishes lexical aliases from independent allocation expressions.
func (flow *LocationFlow) Bind(target string, expression *sitter.Node, conditional bool) {
	if expression == nil {
		return
	}
	previous := target
	name := flow.result.EndpointIdentity(target).Name
	if name == "" {
		name = target
	}
	if bindings := flow.resolve(name); len(bindings) == 1 {
		previous = bindings[0]
	}
	flow.values.BindConditionalObject(target, flow.object(expression), flow.owner, tsemitter.LocationAccess{Node: expression, Conditional: conditional, Location: valueflow.Location{ObjectID: previous}})
	flow.initialize(target, expression, conditional)
}

// Read emits only an actual bound member or subscript result.
func (flow *LocationFlow) Read(node *sitter.Node, conditional bool) ([]string, bool) {
	access, ok := flow.access(node, conditional)
	if !ok {
		return nil, false
	}
	return []string{flow.values.Read(access)}, true
}

// Write preserves constant overwrites and weak conditional updates at actual locations.
func (flow *LocationFlow) Write(node *sitter.Node, sources []string, conditional bool) bool {
	access, ok := flow.access(node, conditional)
	if !ok {
		return false
	}
	flow.values.Write(access, sources, conditional)
	return true
}

// WriteExpression preserves invocation context before storing an expression result.
func (flow *LocationFlow) WriteExpression(node, value *sitter.Node, conditional bool) bool {
	access, ok := flow.access(node, conditional)
	if !ok {
		return false
	}
	flow.initializeValue(access, value)
	return true
}

// object resolves only lexical receiver identities, never matching property names globally.
func (flow *LocationFlow) object(node *sitter.Node) string {
	if node == nil || node.Type() != locationIdentifier {
		return ""
	}
	ids := flow.resolve(node.Content(flow.source))
	if len(ids) != 1 {
		return ""
	}
	return flow.values.ObjectID(ids[0])
}

// access uses JavaScript property-key coercion for literal numeric and string properties.
func (flow *LocationFlow) access(node *sitter.Node, conditional bool) (tsemitter.LocationAccess, bool) {
	if node == nil || (node.Type() != bindingMember && node.Type() != sourceAccessSubscriptExpression) {
		return tsemitter.LocationAccess{}, false
	}
	object := flow.object(node.ChildByFieldName(bindingObject))
	if object == "" {
		return tsemitter.LocationAccess{}, false
	}
	location := valueflow.Location{ObjectID: object, OwnerID: flow.owner}
	if node.Type() == bindingMember {
		property := node.ChildByFieldName(sourceAccessProperty)
		if property == nil {
			return tsemitter.LocationAccess{}, false
		}
		location.Key = basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: property.Content(flow.source)}
	} else {
		location.Key = jsLocationKey(node.ChildByFieldName(sourceAccessIndex), flow.source)
	}
	if flow.result.EndpointIdentity(object).NodeKind == basetypes.KindParam {
		location.AliasGroup = flow.owner
	}
	return tsemitter.LocationAccess{Node: node, Location: location, OwnerID: flow.owner, Conditional: conditional}, true
}

// jsLocationKey retains unhandled escapes and computed expressions as unknown keys.
func jsLocationKey(node *sitter.Node, source []byte) basetypes.ValueKey {
	if node == nil {
		return basetypes.ValueKey{}
	}
	text := node.Content(source)
	if node.Type() == locationString && len(text) >= 2 && !strings.Contains(text, "\\") {
		return basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: text[1 : len(text)-1]}
	}
	if node.Type() == sourceAccessNumber {
		if value, err := strconv.ParseInt(text, 0, 64); err == nil {
			return basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: strconv.FormatInt(value, 10)}
		}
	}
	return basetypes.ValueKey{}
}
