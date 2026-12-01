// Package graphcopy provides independent copies of parser graph models.
package graphcopy

import (
	"reflect"

	"github.com/winezer0/parser/basetypes"
)

// CloneEdge returns an independently mutable copy of an edge.
func CloneEdge(edge *basetypes.Edge) *basetypes.Edge {
	if edge == nil {
		return nil
	}
	cloned := *edge
	if edge.ArgCount != nil {
		argCount := *edge.ArgCount
		if edge.ArgCount.Max != nil {
			max := *edge.ArgCount.Max
			argCount.Max = &max
		}
		cloned.ArgCount = &argCount
	}
	cloned.Vias = append([]string(nil), edge.Vias...)
	cloned.Meta = CloneMeta(edge.Meta)
	return &cloned
}

// CloneMeta detaches JSON-compatible metadata containers while preserving their Go types.
// Structs are copied by value and their exported fields are recursively detached.
// Unexported fields (including nested references), map keys and non-JSON values such as
// channels and functions retain their values, outside the independently mutable metadata contract.
func CloneMeta(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	cloner := metadataCloner{
		references: make(map[reflect.Value]reflect.Value),
		slices:     make(map[metadataSlice]reflect.Value),
	}
	return cloner.cloneValue(reflect.ValueOf(value)).Interface().(map[string]any)
}

type metadataCloner struct {
	references map[reflect.Value]reflect.Value
	slices     map[metadataSlice]reflect.Value
}

type metadataSlice struct {
	typeOf   reflect.Type
	pointer  uintptr
	length   int
	capacity int
}

// cloneValue recursively copies exported data and memoizes containers before following children.
func (cloner metadataCloner) cloneValue(value reflect.Value) reflect.Value {
	switch value.Kind() {
	case reflect.Interface:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		cloned := reflect.New(value.Type()).Elem()
		cloned.Set(cloner.cloneValue(value.Elem()))
		return cloned
	case reflect.Pointer, reflect.Map:
		return cloner.cloneReference(value)
	case reflect.Slice:
		return cloner.cloneSlice(value)
	case reflect.Array:
		cloned := reflect.New(value.Type()).Elem()
		for index := 0; index < value.Len(); index++ {
			cloned.Index(index).Set(cloner.cloneValue(value.Index(index)))
		}
		return cloned
	case reflect.Struct:
		cloned := reflect.New(value.Type()).Elem()
		cloned.Set(value)
		for index := 0; index < value.NumField(); index++ {
			if value.Type().Field(index).IsExported() {
				cloned.Field(index).Set(cloner.cloneValue(value.Field(index)))
			}
		}
		return cloned
	default:
		return value
	}
}

// cloneReference uses comparable reflection handles without converting references to unsafe pointers.
func (cloner metadataCloner) cloneReference(value reflect.Value) reflect.Value {
	if value.IsNil() {
		return reflect.Zero(value.Type())
	}
	identity := reflect.ValueOf(value.Interface())
	if cloned, ok := cloner.references[identity]; ok {
		return cloned
	}
	if value.Kind() == reflect.Pointer {
		cloned := reflect.New(value.Type().Elem()).Convert(value.Type())
		cloner.references[identity] = cloned
		cloned.Elem().Set(cloner.cloneValue(value.Elem()))
		return cloned
	}
	cloned := reflect.MakeMapWithSize(value.Type(), value.Len())
	cloner.references[identity] = cloned
	iterator := value.MapRange()
	for iterator.Next() {
		cloned.SetMapIndex(iterator.Key(), cloner.cloneValue(iterator.Value()))
	}
	return cloned
}

// cloneSlice keeps distinct views separate while retaining cycles through identical slice headers.
func (cloner metadataCloner) cloneSlice(value reflect.Value) reflect.Value {
	if value.IsNil() {
		return reflect.Zero(value.Type())
	}
	identity := metadataSlice{typeOf: value.Type(), pointer: value.Pointer(), length: value.Len(), capacity: value.Cap()}
	if cloned, ok := cloner.slices[identity]; ok {
		return cloned
	}
	cloned := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
	cloner.slices[identity] = cloned
	for index := 0; index < value.Len(); index++ {
		cloned.Index(index).Set(cloner.cloneValue(value.Index(index)))
	}
	return cloned
}
