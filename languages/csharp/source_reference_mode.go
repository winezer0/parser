package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// sourceReferenceMode retains declaration and argument direction without claiming an alias effect.
func sourceReferenceMode(node *tsitter.Node, source []byte) string {
	ref, readonly := false, false
	for index := uint32(0); node != nil && index < node.ChildCount(); index++ {
		switch node.Child(int(index)).Content(source) {
		case operationOut:
			return basetypes.ReferenceWriteOnly
		case operationIn:
			return basetypes.ReferenceReadOnly
		case operationRef:
			ref = true
		case operationReadonly:
			readonly = true
		}
	}
	if ref && readonly {
		return basetypes.ReferenceReadOnly
	}
	if ref {
		return basetypes.ReferenceReadWrite
	}
	return ""
}
