package php

import (
	"math"
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	phpLocationString             = "string"
	phpLocationInterpolatedString = "encapsed_string"
	phpLocationInteger            = "integer"
)

// phpLocationKey applies PHP's canonical decimal string-to-integer array key coercion.
func phpLocationKey(node *sitter.Node, source []byte) basetypes.ValueKey {
	if node == nil {
		return basetypes.ValueKey{}
	}
	raw := node.Content(source)
	if node.Type() == phpLocationInteger {
		if value, err := strconv.ParseInt(strings.ReplaceAll(raw, "_", ""), 0, 64); err == nil {
			return basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.FormatInt(value, 10)}
		}
	}
	if (node.Type() != phpLocationString && node.Type() != phpLocationInterpolatedString) || len(raw) < 2 {
		return basetypes.ValueKey{}
	}
	value := raw[1 : len(raw)-1]
	if strings.ContainsAny(value, "\\$\r\n") {
		return basetypes.ValueKey{}
	}
	if integer, err := strconv.ParseInt(value, 10, 64); err == nil && strconv.FormatInt(integer, 10) == value {
		return basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: value}
	}
	return basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: value}
}

// initializeArrayLocations preserves explicit keys and implicit integer positions without sharing array copies.
func (w *phpFlowWalker) initializeArrayLocations(target string, expression *sitter.Node) {
	if expression.Type() != operationArrayCreation {
		return
	}
	object := w.locationValues().ObjectID(target)
	w.arrayObjects[object] = true
	next, unknown := int64(0), false
	for index := 0; index < int(expression.NamedChildCount()); index++ {
		entry := expression.NamedChild(index)
		if entry.Type() != operationArrayElement || entry.NamedChildCount() == 0 {
			continue
		}
		key, value := phpArrayEntry(entry, w.src, next)
		unknown = unknown || key.Identity() == ""
		if unknown {
			key = basetypes.ValueKey{}
		}
		var overflow bool
		next, overflow = phpArrayNext(key, next)
		unknown = unknown || overflow
		access := tsemitter.LocationAccess{Node: entry, OwnerID: w.ownerID, Conditional: w.controlDepth > 0,
			Location: valueflow.Location{ObjectID: object, OwnerID: w.ownerID, Key: key}}
		w.writeLocationValue(access, value)
	}
}

// phpArrayNext bounds implicit integer indexes without wrapping at the machine integer limit.
func phpArrayNext(key basetypes.ValueKey, next int64) (int64, bool) {
	integer, err := strconv.ParseInt(key.Value, 10, 64)
	if key.Kind != basetypes.ValueKeyInteger || err != nil || integer < next {
		return next, false
	}
	if integer == math.MaxInt64 {
		return next, true
	}
	return integer + 1, false
}

// phpArrayEntry separates an explicit key from the actual array element value.
func phpArrayEntry(entry *sitter.Node, source []byte, next int64) (basetypes.ValueKey, *sitter.Node) {
	key := basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: strconv.FormatInt(next, 10)}
	value := entry.NamedChild(0)
	if entry.NamedChildCount() > 1 {
		key = phpLocationKey(value, source)
		value = entry.NamedChild(int(entry.NamedChildCount()) - 1)
	}
	if value.Type() == operationUnpacking || value.Type() == sourceProjectionByRef {
		key = basetypes.ValueKey{}
	}
	return key, value
}

// writeLocationValue keeps stored call results attached to their actual invocation.
func (w *phpFlowWalker) writeLocationValue(access tsemitter.LocationAccess, value *sitter.Node) {
	if phpUnderlyingCall(value) != nil {
		target := w.locationValues().ValueNode(access, basetypes.ValueAccessWrite)
		if w.mode == phpFlowBase {
			w.recordPhpCallResult(value, target)
		} else {
			w.handlePhpReturnsToExpr(value, target)
		}
		w.locationValues().Write(access, nil, access.Conditional)
		return
	}
	w.locationValues().Write(access, w.exprSources(value), access.Conditional || access.Location.Field == "" && access.Location.Key.Identity() == "")
}
