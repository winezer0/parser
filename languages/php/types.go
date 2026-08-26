package php

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// phpDeferredCall stores PHP call information for deferred processing.
type phpDeferredCall struct {
	name             string // Function name or method name.
	receiver         string // Receiver of the method call ($obj / ClassName).
	line             int
	isMember         bool // Whether this is a member/static call.
	isStatic         bool // Whether this is a static call.
	isNew            bool // Whether this is a new constructor call.
	isDynamic        bool
	dynamicKey       string
	dynamicKeyKind   basetypes.DynamicKeyKind
	dynamicMechanism basetypes.DynamicCallMechanism
	node             *sitter.Node
	argCount         *basetypes.ArityRange
}
