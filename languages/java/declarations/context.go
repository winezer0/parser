// Package declarations emits Java declaration nodes and their structural edges.
package declarations

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// Context owns mutable declaration state for exactly one file extraction.
// Callers initialize the maps and retain the source and AST for the emission lifetime.
type Context struct {
	Source           []byte
	Emitter          *tsemitter.NodeEmitter
	AnnotationSeen   map[string]bool
	InterfaceMethods map[string][]string
	ImportsByName    map[string]string
	containers       map[uint32]*basetypes.Node
	// OnClass lets the composition root attach framework facts after class emission.
	OnClass func(node *sitter.Node, id, name string)
}

// rememberContainer retains the node published for the exact enclosing syntax.
func (ctx *Context) rememberContainer(syntax *sitter.Node, node *basetypes.Node) {
	if ctx.containers == nil {
		ctx.containers = make(map[uint32]*basetypes.Node)
	}
	ctx.containers[syntax.StartByte()] = node
}

func (ctx *Context) memberOf(id string, syntax *sitter.Node, line int) {
	if syntax == nil {
		return
	}
	if owner := ctx.containers[syntax.StartByte()]; owner != nil {
		em := ctx.Emitter
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: owner.IdentityTarget(), Kind: basetypes.EdgeMemberOf, Line: line}))
	}
}

// EmitDefinition emits the declaration captured by match and reports whether it handled it.
func (ctx *Context) EmitDefinition(m prequery.QueryResult) bool {
	switch {
	case m.Captures["class.def"] != nil:
		ctx.emitClass(m)
	case m.Captures["iface.def"] != nil:
		ctx.emitInterface(m)
	case m.Captures["enum.def"] != nil:
		ctx.emitEnum(m)
	case m.Captures["anon.def"] != nil:
		ctx.emitAnonymousClass(m)
	case m.Captures["method.def"] != nil:
		ctx.emitMethod(m)
	case m.Captures["ctor.def"] != nil:
		ctx.emitConstructor(m)
	case m.Captures["enum_member.def"] != nil:
		ctx.emitEnumMember(m)
	default:
		return false
	}
	return true
}
