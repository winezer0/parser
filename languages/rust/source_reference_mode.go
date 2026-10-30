package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

const (
	sourceReferenceTypeField   = "type"
	sourceReferenceType        = "reference_type"
	sourceReferencePointerType = "pointer_type"
	sourceReferenceMutable     = "mutable_specifier"
	sourceReferenceBorrow      = "&"
)

// sourceReferenceMode retains borrow permissions without equating borrowed storage with a copied value.
func sourceReferenceMode(node *tsitter.Node, _ []byte) string {
	if node == nil {
		return ""
	}
	if value := node.ChildByFieldName(sourceReferenceTypeField); value != nil {
		node = value
	}
	if node.Type() == sourceReferencePointerType {
		return basetypes.ReferencePointer
	}
	borrowed, mutable := node.Type() == rustReferenceKind || node.Type() == sourceReferenceType, false
	for index := uint32(0); index < node.ChildCount(); index++ {
		child := node.Child(int(index))
		borrowed = borrowed || child.Type() == sourceReferenceBorrow
		mutable = mutable || child.Type() == sourceReferenceMutable
	}
	if !borrowed {
		return ""
	}
	if mutable {
		return basetypes.ReferenceReadWrite
	}
	return basetypes.ReferenceReadOnly
}
