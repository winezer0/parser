package graphcopy

import (
	"reflect"
	"sync"
)

// metadataTypePlans retains immutable Go type descriptions, never metadata objects or graph state.
var metadataTypePlans sync.Map

type metadataTypePlan struct {
	valueOnly bool
	fields    []int
}

// metadataPlanFor classifies exported mutable fields once per immutable Go type.
func metadataPlanFor(typ reflect.Type) *metadataTypePlan {
	if cached, ok := metadataTypePlans.Load(typ); ok {
		return cached.(*metadataTypePlan)
	}
	plan := &metadataTypePlan{valueOnly: true}
	switch typ.Kind() {
	case reflect.Interface, reflect.Pointer, reflect.Map, reflect.Slice:
		plan.valueOnly = false
	case reflect.Array:
		plan.valueOnly = metadataPlanFor(typ.Elem()).valueOnly
	case reflect.Struct:
		for index := 0; index < typ.NumField(); index++ {
			field := typ.Field(index)
			if field.IsExported() && !metadataPlanFor(field.Type).valueOnly {
				plan.valueOnly = false
				plan.fields = append(plan.fields, index)
			}
		}
	}
	stored, _ := metadataTypePlans.LoadOrStore(typ, plan)
	return stored.(*metadataTypePlan)
}
