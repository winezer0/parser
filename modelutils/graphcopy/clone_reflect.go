package graphcopy

import "reflect"

type metadataIdentity struct {
	reference reflect.Value
	sliceType reflect.Type
	pointer   uintptr
	length    int
	capacity  int
}

type metadataAncestor struct {
	identity metadataIdentity
	cloned   reflect.Value
	parent   *metadataAncestor
}

// findMetadataAncestor resolves only cycles on the current recursion path.
func findMetadataAncestor(parent *metadataAncestor, identity metadataIdentity) (reflect.Value, bool) {
	for current := parent; current != nil; current = current.parent {
		if current.identity == identity {
			return current.cloned, true
		}
	}
	return reflect.Value{}, false
}

// metadataSliceIdentity distinguishes types and overlapping slice views without unsafe references.
func metadataSliceIdentity(value reflect.Value) metadataIdentity {
	return metadataIdentity{sliceType: value.Type(), pointer: value.Pointer(), length: value.Len(), capacity: value.Cap()}
}

// cloneMetadataReflect detaches named and composite metadata without changing concrete types.
func cloneMetadataReflect(value reflect.Value, parent *metadataAncestor) reflect.Value {
	switch value.Kind() {
	case reflect.Interface:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		cloned := reflect.New(value.Type()).Elem()
		cloned.Set(cloneMetadataReflect(value.Elem(), parent))
		return cloned
	case reflect.Pointer, reflect.Map:
		return cloneMetadataReference(value, parent)
	case reflect.Slice:
		return cloneMetadataSlice(value, parent)
	case reflect.Array:
		if metadataPlanFor(value.Type()).valueOnly {
			return value
		}
		cloned := reflect.New(value.Type()).Elem()
		for index := 0; index < value.Len(); index++ {
			cloned.Index(index).Set(cloneMetadataReflect(value.Index(index), parent))
		}
		return cloned
	case reflect.Struct:
		plan := metadataPlanFor(value.Type())
		if plan.valueOnly {
			return value
		}
		cloned := reflect.New(value.Type()).Elem()
		cloned.Set(value)
		for _, index := range plan.fields {
			cloned.Field(index).Set(cloneMetadataReflect(value.Field(index), parent))
		}
		return cloned
	default:
		return value
	}
}

// cloneMetadataReference closes active pointer/map cycles and independently copies sibling paths.
func cloneMetadataReference(value reflect.Value, parent *metadataAncestor) reflect.Value {
	if value.IsNil() {
		return reflect.Zero(value.Type())
	}
	identity := metadataIdentity{reference: reflect.ValueOf(value.Interface())}
	if cloned, ok := findMetadataAncestor(parent, identity); ok {
		return cloned
	}
	var cloned reflect.Value
	if value.Kind() == reflect.Pointer {
		cloned = reflect.New(value.Type().Elem()).Convert(value.Type())
	} else {
		cloned = reflect.MakeMapWithSize(value.Type(), value.Len())
	}
	ancestor := metadataAncestor{identity: identity, cloned: cloned, parent: parent}
	if value.Kind() == reflect.Pointer {
		cloned.Elem().Set(cloneMetadataReflect(value.Elem(), &ancestor))
		return cloned
	}
	iterator := value.MapRange()
	for iterator.Next() {
		cloned.SetMapIndex(iterator.Key(), cloneMetadataReflect(iterator.Value(), &ancestor))
	}
	return cloned
}

// cloneMetadataSlice preserves typed nil/empty slices and closes only active slice cycles.
func cloneMetadataSlice(value reflect.Value, parent *metadataAncestor) reflect.Value {
	if value.IsNil() {
		return reflect.Zero(value.Type())
	}
	if metadataPlanFor(value.Type().Elem()).valueOnly {
		cloned := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		reflect.Copy(cloned, value)
		return cloned
	}
	identity := metadataSliceIdentity(value)
	if cloned, ok := findMetadataAncestor(parent, identity); ok {
		return cloned
	}
	cloned := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
	ancestor := metadataAncestor{identity: identity, cloned: cloned, parent: parent}
	for index := 0; index < value.Len(); index++ {
		cloned.Index(index).Set(cloneMetadataReflect(value.Index(index), &ancestor))
	}
	return cloned
}
