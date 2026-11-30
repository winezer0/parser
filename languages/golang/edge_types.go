package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- Deferred processing buffer types ---

// goDeferredTypeRef is a deferred type reference
type goDeferredTypeRef struct {
	typeName string
	pkg      string
	line     int
	kind     basetypes.EdgeKind
	node     *sitter.Node
}

// goDeferredValueSel is a deferred selector value reference
type goDeferredValueSel struct {
	field    string
	receiver string
	line     int
	col      int
	kind     basetypes.EdgeKind
	node     *sitter.Node
}

// goDeferredValueIdent is a deferred identifier value reference
type goDeferredValueIdent struct {
	name string
	line int
	node *sitter.Node
}

// goDeferredCall is a deferred function call
type goDeferredCall struct {
	callName     string
	method       string
	receiver     string
	receiverType string
	line         int
	isSelector   bool
	spawn        bool
	returnUsage  string
	callNode     *sitter.Node
	// gRPC fields
	grpcRegService string
	grpcRegArgNode *sitter.Node
	// Temporal fields
	tempKind           string
	tempName           string
	tempLocal          bool
	tempEnvDefault     bool
	tempVarTrace       bool
	tempDefaultConst   string
	tempEnvSource      string
	tempHandlerKind    string
	tempRegisteredName string
	tempRegisterPlural bool
	tempStartName      string
	tempOutKind        string
}
